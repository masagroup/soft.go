package ecore

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestResourceURI(t *testing.T) {
	u, err := ParseURI("https://example.com/foo%2fbar")
	assert.Nil(t, err)
	r := NewEResourceImpl()
	r.SetURI(u)
	assert.Equal(t, u, r.GetURI())
}

func TestResourceURINotifications(t *testing.T) {
	r := NewEResourceImpl()
	mockEAdapter := NewMockEAdapter(t)
	mockEAdapter.EXPECT().SetTarget(r).Once()
	r.EAdapters().Add(mockEAdapter)
	mock.AssertExpectationsForObjects(t, mockEAdapter)

	u, err := ParseURI("https://example.com/foo%2fbar")
	assert.Nil(t, err)

	mockEAdapter.EXPECT().NotifyChanged(mock.Anything).Once()
	r.SetURI(u)
	assert.Equal(t, u, r.GetURI())
	mock.AssertExpectationsForObjects(t, mockEAdapter)
}

func TestResourceContents(t *testing.T) {
	r := NewEResourceImpl()

	mockEObjectInternal := NewMockEObjectInternal(t)
	mockEObjectInternal.EXPECT().ESetResource(r, mock.Anything).Return(nil)
	r.GetContents().Add(mockEObjectInternal)

	mockEObjectInternal.EXPECT().ESetResource(nil, mock.Anything).Return(nil)
	r.GetContents().Remove(mockEObjectInternal)
}

func TestResourceLoadNoCodec(t *testing.T) {
	// no codec is registered for xml in the core: the error names the package registering it
	r := NewEResourceImpl()
	r.SetURI(NewURI("model.xml"))
	r.LoadWithReader(strings.NewReader(""), nil)
	// loaded with the error, as a failed reader: the load is not attempted again (audit D05)
	assert.True(t, r.IsLoaded())
	require.Equal(t, 1, r.GetErrors().Size())
	assert.Equal(t, "Unable to find codec for 'model.xml': import \"github.com/masagroup/soft.go/codec/xml\"", diagnosticError(r.GetErrors()))

	r = NewEResourceImpl()
	r.SetURI(NewURI("model.unknown"))
	r.SaveWithWriter(&strings.Builder{}, nil)
	assert.Equal(t, "Unable to find codec for 'model.unknown'", diagnosticError(r.GetErrors()))
}

// a decoder panicking on its input leaves an error in a loaded resource, which is not loading anymore
func TestResourceLoadDecoderPanic(t *testing.T) {
	codecs := GetCodecRegistry()
	codec := NewMockECodec(t)
	decoder := NewMockEDecoder(t)
	RegisterCodec("panicking", codec)
	t.Cleanup(func() { delete(codecs.GetExtensionToCodecMap(), "panicking") })

	r := NewEResourceImpl()
	r.SetURI(NewURI("model.panicking"))
	reader := strings.NewReader("")
	codec.EXPECT().NewDecoder(r, reader, mock.Anything).Return(decoder).Once()
	decoder.EXPECT().DecodeResource().Run(func() { panic("index out of range") }).Once()
	require.NotPanics(t, func() { r.LoadWithReader(reader, nil) })
	assert.True(t, r.IsLoaded())
	assert.False(t, r.IsLoading())
	require.Equal(t, 1, r.GetErrors().Size())
	assert.Equal(t, "Unable to load 'model.panicking': index out of range", diagnosticError(r.GetErrors()))
}

// closeRecorder is a writer that records its Close.
type closeRecorder struct {
	strings.Builder
	closed bool
}

func (w *closeRecorder) Close() error {
	w.closed = true
	return nil
}

// an encoder panicking on save closes a writer that cannot abort (a file writer is aborted, see
// TestAtomicFileWriter_PanicKeepsFile), and the panic goes on (audit D13)
func TestResourceSaveEncoderPanicClosesWriter(t *testing.T) {
	codec := NewMockECodec(t)
	encoder := NewMockEEncoder(t)
	registry := NewECodecRegistryImpl()
	registry.GetExtensionToCodecMap()["panicking"] = codec
	uri := NewURI("custom:/model.panicking")
	w := &closeRecorder{}
	uriConverter := NewMockEURIConverter(t)
	uriConverter.EXPECT().Normalize(uri).Return(uri).Maybe()
	uriConverter.EXPECT().CreateWriter(uri).Return(w, nil).Once()
	rs := NewEResourceSetImpl()
	rs.SetCodecRegistry(registry)
	rs.SetURIConverter(uriConverter)
	r := NewEResourceImpl()
	r.SetURI(uri)
	rs.GetResources().Add(r)
	codec.EXPECT().NewEncoder(r, w, mock.Anything).Return(encoder).Once()
	encoder.EXPECT().EncodeResource().Run(func() { panic("index out of range") }).Once()
	require.PanicsWithValue(t, "index out of range", func() { r.Save() })
	assert.True(t, w.closed)
}

func TestResourceGetURIFragment(t *testing.T) {

	// id attribute
	{
		r := NewEResourceImpl()
		mockObject := NewMockEObject(t)
		mockClass := NewMockEClass(t)
		mockAttribute := NewMockEAttribute(t)
		mockDataType := NewMockEDataType(t)
		mockPackage := NewMockEPackage(t)
		mockFactory := NewMockEFactory(t)
		mockIDValue := 0

		mockObject.EXPECT().EClass().Return(mockClass).Once()
		mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute).Once()
		mockObject.EXPECT().EIsSet(mockAttribute).Return(true).Once()
		mockObject.EXPECT().EGet(mockAttribute).Return(mockIDValue).Once()
		mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
		mockDataType.EXPECT().GetEPackage().Return(mockPackage).Once()
		mockPackage.EXPECT().GetEFactoryInstance().Return(mockFactory).Once()
		mockFactory.EXPECT().ConvertToString(mockDataType, mockIDValue).Return("id1").Once()
		assert.Equal(t, "id1", r.GetURIFragment(mockObject))
		mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockAttribute, mockDataType, mockPackage, mockFactory)
	}
	// root
	{
		r := NewEResourceImpl()
		mockObject := NewMockEObjectInternal(t)
		mockObject.EXPECT().ESetResource(r, nil).Return(nil).Once()
		r.GetContents().Add(mockObject)
		mock.AssertExpectationsForObjects(t, mockObject)

		mockClass := NewMockEClass(t)
		mockObject.EXPECT().EClass().Return(mockClass).Twice()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Twice()
		mockObject.EXPECT().EInternalResource().Return(r).Once()

		assert.Equal(t, "/", r.GetURIFragment(mockObject))
		mock.AssertExpectationsForObjects(t, mockObject, mockClass)
	}
	// two roots
	{
		r := NewEResourceImpl()
		mockObject1 := NewMockEObjectInternal(t)
		mockObject2 := NewMockEObjectInternal(t)
		mockObject1.EXPECT().ESetResource(r, mock.Anything).Return(nil).Once()
		mockObject2.EXPECT().ESetResource(r, mock.Anything).Return(nil).Once()
		r.GetContents().AddAll(NewImmutableEList([]any{mockObject1, mockObject2}))
		mock.AssertExpectationsForObjects(t, mockObject1, mockObject2)

		mockClass := NewMockEClass(t)
		mockObject1.EXPECT().EClass().Return(mockClass).Twice()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Twice()
		mockObject1.EXPECT().EInternalResource().Return(r).Once()

		assert.Equal(t, "/0", r.GetURIFragment(mockObject1))
		mock.AssertExpectationsForObjects(t, mockObject1, mockObject2, mockClass)
	}
	// element - no id
	{
		r := NewEResourceImpl()
		mockRoot := NewMockEObjectInternal(t)
		mockObject := NewMockEObjectInternal(t)

		mockClass := NewMockEClass(t)
		mockFeature := NewMockEStructuralFeature(t)
		mockObject.EXPECT().EClass().Return(mockClass).Twice()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Twice()
		mockObject.EXPECT().EInternalResource().Return(nil).Once()
		mockObject.EXPECT().EInternalContainer().Return(mockRoot).Once()
		mockObject.EXPECT().EContainingFeature().Return(mockFeature).Once()
		mockRoot.EXPECT().EURIFragmentSegment(mockFeature, mockObject).Return("@fragment").Once()
		mockRoot.EXPECT().EInternalResource().Return(r).Once()
		assert.Equal(t, "//@fragment", r.GetURIFragment(mockObject))
		mock.AssertExpectationsForObjects(t, mockObject, mockRoot, mockClass, mockFeature)
	}
	// element - no id attribute - id manager
	{
		r := NewEResourceImpl()
		mockIDManager := &MockEObjectIDManager{}
		r.SetObjectIDManager(mockIDManager)

		mockRoot := NewMockEObjectInternal(t)
		mockObject := NewMockEObjectInternal(t)
		mockClass := NewMockEClass(t)
		mockObject.EXPECT().EClass().Return(mockClass).Once()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Once()
		mockObject.EXPECT().EInternalResource().Return(nil).Once()
		mockObject.EXPECT().EInternalContainer().Return(mockRoot).Once()
		mockIDManager.EXPECT().GetID(mockObject).Return("objectID").Once()
		mockRoot.EXPECT().EInternalResource().Return(r).Once()
		assert.Equal(t, "objectID", r.GetURIFragment(mockObject))
	}
}

func TestResourceGetEObject(t *testing.T) {
	{
		r := NewEResourceImpl()
		assert.Nil(t, r.GetEObject("Test"))
	}
}

func TestResourceIDManager(t *testing.T) {
	// load libray simple ecore	package
	ePackage := newLibrarySimplePackage()
	assert.NotNil(t, ePackage)

	// create a resource with an id manager
	mockIDManager := &MockEObjectIDManager{}
	eResource := NewEResourceImpl()
	eResource.SetObjectIDManager(mockIDManager)

	// create a library and add it to resource
	eFactory := ePackage.GetEFactoryInstance()
	eLibraryClass := ePackage.GetEClassifier("Library").(EClass)
	eLibrary := eFactory.Create(eLibraryClass)
	mockIDManager.EXPECT().Register(eLibrary).Once()
	eResource.GetContents().Add(eLibrary)
	mock.AssertExpectationsForObjects(t, mockIDManager)

	// create 2 books and add them to library
	eBookClass := ePackage.GetEClassifier("Book").(EClass)
	eLibraryBooksReference := eLibraryClass.GetEStructuralFeatureFromName("books").(EReference)
	eBookList := eLibrary.EGet(eLibraryBooksReference).(EList)
	eBook1 := eFactory.Create(eBookClass)
	eBook2 := eFactory.Create(eBookClass)
	mockIDManager.EXPECT().Register(eBook1).Once()
	mockIDManager.EXPECT().Register(eBook2).Once()
	eBookList.AddAll(NewImmutableEList([]any{eBook1, eBook2}))
	mock.AssertExpectationsForObjects(t, mockIDManager)
}

func TestResourceListeners(t *testing.T) {
	mockListener := NewMockEResourceListener(t)
	mockObject := newMockEContentsObject(t)
	eResource := NewEResourceImpl()
	eResource.GetResourceListeners().Add(mockListener)

	mockListener.EXPECT().Attached(mockObject).Once()
	eResource.Attached(mockObject)

	mockListener.EXPECT().Detached(mockObject).Once()
	eResource.Detached(mockObject)
}

// The errors and the warnings of a resource are lists of diagnostics, not sets: one added is not
// searched among those before it.
func TestResourceDiagnosticsAreNotUnique(t *testing.T) {
	r := NewEResourceImpl()
	diagnostic := NewEDiagnosticImpl("Unresolved reference 'a'", "location", 1, 2)
	for _, list := range []EList{r.GetErrors(), r.GetWarnings()} {
		assert.True(t, list.Add(diagnostic))
		assert.True(t, list.Add(diagnostic))
		assert.Equal(t, 2, list.Size())
	}
}

// unloadTestListener counts the objects detached from a resource.
type unloadTestListener struct {
	detached []EObject
}

func (l *unloadTestListener) Attached(EObject) {}

func (l *unloadTestListener) Detached(object EObject) { l.detached = append(l.detached, object) }

// Unload detaches the contents of the resource and makes them proxies, as EMF's doUnload: the
// contents were dropped without telling the objects, which kept answering the resource, and the
// listeners, which kept indexing them (audit D06).
func TestResourceUnloadDetachesContents(t *testing.T) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	children := GetFactory().CreateEReference()
	children.SetName("children")
	children.SetEType(node)
	children.SetUpperBound(-1)
	children.SetContainment(true)
	node.GetEStructuralFeatures().Add(children)

	r := NewEResourceImpl()
	r.SetURI(NewURI("file:///a.xml"))
	listener := &unloadTestListener{}
	r.GetResourceListeners().Add(listener)
	root := NewDynamicEObjectImpl()
	root.SetEClass(node)
	child := NewDynamicEObjectImpl()
	child.SetEClass(node)
	root.EGet(children).(EList).Add(child)
	adapter := NewMockEAdapter(t)
	adapter.EXPECT().SetTarget(child).Once()
	child.EAdapters().Add(adapter)
	r.GetContents().Add(root)
	require.True(t, r.IsLoaded())

	adapter.EXPECT().NotifyChanged(mock.Anything).Maybe()
	// EAdapters().Clear() unsets the targets (audit A09)
	adapter.EXPECT().UnSetTarget(child).Once()
	r.Unload()
	assert.False(t, r.IsLoaded())
	assert.Equal(t, 0, r.GetContents().Size())
	assert.Nil(t, root.EResource())
	assert.Nil(t, child.EResource())
	assert.ElementsMatch(t, []EObject{root, child}, listener.detached)
	assert.Equal(t, "file:///a.xml#/", root.EProxyURI().String())
	assert.Equal(t, "file:///a.xml#//@children.0", child.EProxyURI().String())
	assert.True(t, child.EAdapters().Empty(), "the adapters are removed")

	r.GetContents().Add(root)
	assert.Equal(t, 1, r.GetContents().Size(), "an old root added back")
	assert.Same(t, r, root.EResource())
}

// attachTestListener records the objects attached to and detached from a resource.
type attachTestListener struct {
	attached []EObject
	detached []EObject
}

func (l *attachTestListener) Attached(object EObject) { l.attached = append(l.attached, object) }

func (l *attachTestListener) Detached(object EObject) { l.detached = append(l.detached, object) }

// A resource attaches and detaches the proper contents of an object only, as EMF's attached and
// detached which walk getAllProperContents: an object directly in another resource, through a
// cross-resource containment, and its contents were attached to the resource of its container
// (audit A07).
func TestResourceAttachedSkipsObjectsOfOtherResources(t *testing.T) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	kids := GetFactory().CreateEReference()
	kids.SetName("kids")
	kids.SetEType(node)
	kids.SetUpperBound(-1)
	kids.SetContainment(true)
	kids.SetResolveProxies(true)
	node.GetEStructuralFeatures().Add(kids)
	newNode := func() EObject {
		o := NewDynamicEObjectImpl()
		o.SetEClass(node)
		return o
	}

	rs := NewEResourceSetImpl()
	r1 := rs.CreateResource(NewURI("r1.xml"))
	r2 := rs.CreateResource(NewURI("r2.xml"))
	listener := &attachTestListener{}
	r2.GetResourceListeners().Add(listener)

	container := newNode()
	child := newNode()
	grand := newNode()
	sibling := newNode()
	container.EGet(kids).(EList).Add(child)
	container.EGet(kids).(EList).Add(sibling)
	child.EGet(kids).(EList).Add(grand)
	r1.GetContents().Add(child)
	require.Same(t, r1, child.EResource())

	r2.GetContents().Add(container)
	assert.True(t, slices.Equal([]EObject{container, sibling}, listener.attached), "attached %d objects, want container and sibling", len(listener.attached))

	r2.GetContents().Remove(container)
	assert.True(t, slices.Equal([]EObject{container, sibling}, listener.detached), "detached %d objects, want container and sibling", len(listener.detached))
}

// failingURIHandler fails to create a reader, and counts the attempts.
type failingURIHandler struct {
	readers int
}

func (h *failingURIHandler) CanHandle(*URI) bool { return true }

func (h *failingURIHandler) CreateReader(*URI) (io.ReadCloser, error) {
	h.readers++
	return nil, errors.New("no such file")
}

func (h *failingURIHandler) CreateWriter(*URI) (io.WriteCloser, error) {
	return nil, errors.New("read only")
}

// A resource whose reader cannot be created is loaded, with the error, as EMF's ResourceImpl.load
// which sets it loaded before rethrowing: it stayed not loaded, and each proxy resolution opened
// the file again (audit D05).
func TestResourceLoadReaderErrorIsLoaded(t *testing.T) {
	handler := &failingURIHandler{}
	converter := NewEURIConverterImpl()
	converter.uriHandlers = NewImmutableEList([]any{handler})
	rs := NewEResourceSetImpl()
	rs.SetURIConverter(converter)

	for range 10 {
		assert.Nil(t, rs.GetEObject(NewURI("missing.xml#//@a.0"), true))
	}
	assert.Equal(t, 1, handler.readers, "the reader is created once")
	require.Equal(t, 1, rs.GetResources().Size())
	r := rs.GetResources().Get(0).(EResource)
	assert.True(t, r.IsLoaded())
	assert.False(t, r.IsLoading())
	require.Equal(t, 1, r.GetErrors().Size())
	assert.Equal(t, "Unable to create reader for 'missing.xml' :no such file", diagnosticError(r.GetErrors()))

	// a caller retries with Unload then Load
	r.Unload()
	r.Load()
	assert.Equal(t, 2, handler.readers)
}

func TestEResourceImpl_AttachedDetached_Contents(t *testing.T) {
	p := newEAllContentsBenchPackage()
	root, count := p.newTree(2, 3, 1)
	resource := NewEResourceImpl()
	idManager := NewIncrementalIDManager()
	resource.SetObjectIDManager(idManager)
	resource.GetContents().Add(root)
	for o := range AllContents(root) {
		assert.NotEmpty(t, idManager.GetID(o), "%v", o)
	}
	assert.Equal(t, count+1, len(slices.Collect(AllContents(resource))))
	resource.GetContents().Remove(root)
	for o := range AllContents(root) {
		assert.Nil(t, idManager.GetID(o))
	}
}

func TestEResourceImpl_GetAllContents_Prune(t *testing.T) {
	p := newEAllContentsBenchPackage()
	resource, _ := newAllContentsResource(p, 3, 3, 2)
	// prune the nodes of the many containment, then the roots
	for _, pruned := range []func(EObject) bool{
		func(o EObject) bool { return o.EContainingFeature() == p.children },
		func(o EObject) bool { return o.EContainer() == nil },
	} {
		expected := []EObject{}
		for it := newTreeResourceAllContentsIterator(resource).(*treeIterator); it.HasNext(); {
			o := it.Next().(EObject)
			expected = append(expected, o)
			if pruned(o) {
				it.Prune()
			}
		}
		objects := []EObject{}
		for it := resource.GetAllContents().(*eAllContentsIterator); it.HasNext(); {
			o := it.Next().(EObject)
			objects = append(objects, o)
			if pruned(o) {
				it.Prune()
			}
		}
		assert.Equal(t, expected, objects)
	}
	// each root pruned, only the roots are iterated
	roots := []any{}
	for it := resource.GetAllContents().(*eAllContentsIterator); it.HasNext(); {
		roots = append(roots, it.Next())
		it.Prune()
	}
	assert.Equal(t, resource.GetContents().ToArray(), roots)
}

// Lookups follow ids that change, and objects attached or detached after the first lookup.
func TestEResourceGetObjectByIDFollowsTheModel(t *testing.T) {
	m := newIDModel(3)
	first := m.resource.GetContents().Get(0).(EObject)
	require.Same(t, first, m.resource.GetEObject("id0"))

	first.ESet(m.id, "renamed")
	assert.Same(t, first, m.resource.GetEObject("renamed"))
	assert.Nil(t, m.resource.GetEObject("id0"))

	added := m.add("added")
	assert.Same(t, added, m.resource.GetEObject("added"))
	m.resource.GetContents().Remove(added)
	assert.Nil(t, m.resource.GetEObject("added"))
	assert.Nil(t, m.resource.GetEObject("unknown"))
}

// Concurrent first lookups build one index.
func TestEResourceGetObjectByIDConcurrent(t *testing.T) {
	m := newIDModel(100)
	var group sync.WaitGroup
	for i := range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			id := fmt.Sprintf("id%d", i*10)
			assert.Equal(t, id, m.resource.GetEObject(id).EGet(m.id))
		}()
	}
	group.Wait()
}

// A tree whose classes declare no id attribute is scanned once: a document referring by name
// misses on every lookup, and rescanning for each made resolving it quadratic. An object with an
// id attached later is still found, and so is its new id after a rename.
func TestEResourceGetObjectByIDScansAnIDlessTreeOnce(t *testing.T) {
	m := newIDModel(0)
	f := GetFactory()
	named := f.CreateEClass()
	named.SetName("Named")
	name := f.CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	named.GetEStructuralFeatures().Add(name)
	m.pkg.GetEClassifiers().Add(named)
	for i := range 3 {
		o := m.pkg.GetEFactoryInstance().Create(named)
		o.ESet(name, fmt.Sprintf("n%d", i))
		m.resource.GetContents().Add(o)
	}
	resource := m.resource.(*EResourceImpl)

	assert.Nil(t, m.resource.GetEObject("n1"))
	assert.True(t, resource.idless, "a scan meeting no id attribute marks the tree")
	scanned := reflect.ValueOf(resource.idIndex).Pointer()
	assert.Nil(t, m.resource.GetEObject("n2"))
	assert.Equal(t, scanned, reflect.ValueOf(resource.idIndex).Pointer(), "a miss did not rescan")

	late := m.add("late")
	assert.False(t, resource.idless, "attaching an object with an id attribute clears the mark")
	assert.Same(t, late, m.resource.GetEObject("late"))
	late.ESet(m.id, "renamed")
	assert.Same(t, late, m.resource.GetEObject("renamed"))
}

// While loading, an object attached before its id is set is found by its id: the index, filled
// as the objects are attached, missed it until the end of the load, and a decoder attaching an
// object before setting its id attribute left the references to it unresolved (audit D07). Once
// rescanned, a miss does not rescan again until an object without id is attached.
func TestEResourceGetObjectByIDWhileLoadingIDSetAfterAttach(t *testing.T) {
	m := newIDModel(1)
	resource := m.resource.(*EResourceImpl)
	resource.SetLoading(true)
	require.NotNil(t, m.resource.GetEObject("id0"), "the first lookup builds the index")

	late := m.pkg.GetEFactoryInstance().Create(m.item)
	m.resource.GetContents().Add(late)
	late.ESet(m.id, "late")
	assert.Same(t, late, m.resource.GetEObject("late"))

	scanned := reflect.ValueOf(resource.idIndex).Pointer()
	assert.Nil(t, m.resource.GetEObject("forward"))
	assert.Equal(t, scanned, reflect.ValueOf(resource.idIndex).Pointer(), "a miss did not rescan")
	m.add("indexed")
	assert.Nil(t, m.resource.GetEObject("forward"))
	assert.Equal(t, scanned, reflect.ValueOf(resource.idIndex).Pointer(), "an object attached with its id is indexed")
	resource.SetLoading(false)
}

func TestEResourceImpl_GetEObject_Fragments(t *testing.T) {
	r := NewEResourceImpl()
	r.SetURI(NewURI("file:///a.xml"))
	ePackage := GetFactory().CreateEPackage()
	r.GetContents().Add(ePackage)
	assert.NotPanics(t, func() { assert.Nil(t, r.GetEObject("?")) })
	assert.Equal(t, ePackage, r.GetEObject("/"))
	assert.Equal(t, ePackage, r.GetEObject("/0"))
	// a root segment which is not an index designates no object
	assert.Nil(t, r.GetEObject("/abc"))
}

func TestEResourceImpl_NoURI(t *testing.T) {
	r := NewEResourceImpl()
	require.NotPanics(t, func() { r.LoadWithReader(strings.NewReader("x"), nil) })
	assert.Equal(t, 1, r.GetErrors().Size())
	var w strings.Builder
	require.NotPanics(t, func() { r.SaveWithWriter(&w, nil) })
	assert.Equal(t, 1, r.GetErrors().Size())
}

// the fragments of annotations and of named elements with escaped characters designate them back
func TestFragmentSegments_RoundTrip(t *testing.T) {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	eClass := f.CreateEClass()
	eClass.SetName("my class")
	ePackage.GetEClassifiers().Add(eClass)
	eAnnotation := f.CreateEAnnotation()
	eAnnotation.SetSource("http://x")
	ePackage.GetEAnnotations().Add(eAnnotation)
	eSecondAnnotation := f.CreateEAnnotation()
	eSecondAnnotation.SetSource("http://x")
	ePackage.GetEAnnotations().Add(eSecondAnnotation)
	eResource := NewEResourceImpl()
	eResource.SetURI(NewURI("file:///p.ecore"))
	eResource.GetContents().Add(ePackage)

	for _, eObject := range []EObject{eClass, eAnnotation, eSecondAnnotation} {
		fragment := eResource.GetURIFragment(eObject)
		require.NotPanics(t, func() {
			assert.Equal(t, eObject, eResource.GetEObject(fragment), fragment)
		})
	}
}

// newLibrarySimplePackage is the package of testdata/library.simple.ecore in
// soft.go/codec/xml.
func newLibrarySimplePackage() EPackage {
	ePackage := newTestPackage("library", "http:///org/eclipse/emf/examples/library/library.simple.ecore/1.0.0", "lib")
	eLibrary := newTestClass(ePackage, "Library")
	eBook := newTestClass(ePackage, "Book")
	newTestAttribute(eLibrary, "owner", GetPackage().GetEString())
	newTestAttribute(eLibrary, "location", GetPackage().GetEString())
	newTestReference(eLibrary, "books", eBook, true, true, true)
	newTestAttribute(eBook, "name", GetPackage().GetEString())
	newTestAttribute(eBook, "isbn", GetPackage().GetEInt())
	return ePackage
}
