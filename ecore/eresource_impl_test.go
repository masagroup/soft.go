package ecore

import (
	"errors"
	"io"
	"slices"
	"strings"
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

func BenchmarkResourceErrorsAdd(b *testing.B) {
	const diagnostics = 50_000
	for b.Loop() {
		errors := NewEResourceImpl().GetErrors()
		for i := range diagnostics {
			errors.Add(NewEDiagnosticImpl("Unresolved reference", "location", i, 0))
		}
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
