package xml

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func encodeResource(t *testing.T, eResource ecore.EResource, options map[string]any) string {
	t.Helper()
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, options).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	return buffer.String()
}

func decodeResource(t *testing.T, eResource ecore.EResource, document string, options map[string]any) ecore.EObject {
	t.Helper()
	NewDecoder(eResource, strings.NewReader(document), options).DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.Equal(t, 1, eResource.GetContents().Size())
	return eResource.GetContents().Get(0).(ecore.EObject)
}

// a library whose references are in its resource: containments are elements, references are
// IDREF attributes, an object of a sub class of the containment type has its xsi:type
func newSameResourceLibrary(m *libraryModel) (library, b1, b2, w1 ecore.EObject) {
	library = m.create(m.library, "l")
	b1 = m.create(m.book, "b1")
	b1.ESet(m.pages, 10)
	b2 = m.create(m.novel, "b2")
	w1 = m.create(m.writer, "w1")
	library.EGet(m.books).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{b1, b2}))
	library.EGet(m.writers).(ecore.EList).Add(w1)
	library.ESet(m.main, m.create(m.writer, "m"))
	library.EGet(m.tags).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{"t1", "t2"}))
	library.ESet(m.best, b2)
	library.EGet(m.favorites).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{b1, b2}))
	library.ESet(m.any, w1)
	w1.EGet(m.written).(ecore.EList).Add(b1)
	return
}

func TestXMLEncoder_SameResourceReferences(t *testing.T) {
	m := newLibraryModel()
	library, b1, _, w1 := newSameResourceLibrary(m)
	rs := m.newResourceSet()
	eResource := rs.CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	document := encodeResource(t, eResource, nil)
	assert.True(t, strings.HasPrefix(document, `<?xml version="1.0" encoding="UTF-8"?>`))
	assert.Contains(t, document, `<lib:Library xmlns:lib="http://lib"`)
	assert.Contains(t, document, `xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"`)
	assert.Contains(t, document, `best="#//@books.1"`)
	assert.Contains(t, document, `favorites="#//@books.0 #//@books.1"`)
	assert.Contains(t, document, `any="#//@writers.0"`)
	assert.Contains(t, document, `<books name="b1" pages="10" author="#//@writers.0"/>`)
	assert.Contains(t, document, `<books xsi:type="lib:Novel" name="b2"/>`)
	assert.Contains(t, document, `<writers name="w1" books="#//@books.0"/>`)
	assert.Contains(t, document, `<main name="m"/>`)
	assert.Contains(t, document, `<tags>t1</tags>`)
	assert.Contains(t, document, `<tags>t2</tags>`)

	eDecoded := decodeResource(t, m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml")), document, nil)
	assert.True(t, ecore.Equals(library, eDecoded))
	books := eDecoded.EGet(m.books).(ecore.EList)
	writers := eDecoded.EGet(m.writers).(ecore.EList)
	assert.Equal(t, m.novel, books.Get(1).(ecore.EObject).EClass())
	assert.Same(t, books.Get(1), eDecoded.EGet(m.best))
	assert.Same(t, writers.Get(0), books.Get(0).(ecore.EObject).EGet(m.author))
	assert.Equal(t, b1.EGet(m.pages), books.Get(0).(ecore.EObject).EGet(m.pages))
	assert.Equal(t, w1.EGet(m.name), writers.Get(0).(ecore.EObject).EGet(m.name))
}

// the references to objects of another resource are href elements, with the xsi:type of an
// object of a type other than the abstract reference type
func TestXMLEncoder_CrossResourceReferences(t *testing.T) {
	m := newLibraryModel()
	rs := m.newResourceSet()
	other := m.create(m.library, "other")
	x := m.create(m.novel, "x")
	other.EGet(m.books).(ecore.EList).Add(x)
	eOther := rs.CreateResource(ecore.NewURI("file:///other.xml"))
	eOther.GetContents().Add(other)

	library := m.create(m.library, "l")
	library.ESet(m.best, x)
	library.ESet(m.any, x)
	library.EGet(m.favorites).(ecore.EList).Add(x)
	proxy := m.ePackage.GetEFactoryInstance().Create(m.book).(ecore.EObjectInternal)
	proxy.ESetProxyURI(ecore.NewURI("file:///missing.xml#//@books.0"))
	library.EGet(m.books).(ecore.EList).Add(proxy)
	eResource := rs.CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	document := encodeResource(t, eResource, nil)
	assert.Contains(t, document, `<books href="missing.xml#//@books.0"/>`)
	assert.Contains(t, document, `<best href="other.xml#//@books.0"/>`)
	assert.Contains(t, document, `<favorites href="other.xml#//@books.0"/>`)
	assert.Contains(t, document, `<any xsi:type="lib:Novel" href="other.xml#//@books.0"/>`)

	// decoded as proxies, resolved in a resource set holding the other resource
	drs := m.newResourceSet()
	decodeResource(t, drs.CreateResource(ecore.NewURI("file:///other.xml")), encodeResource(t, eOther, nil), nil)
	eDecoded := decodeResource(t, drs.CreateResource(ecore.NewURI("file:///library.xml")), document, nil)
	assert.Equal(t, m.novel, eDecoded.EGetResolve(m.any, false).(ecore.EObject).EClass())
	assert.Equal(t, m.book, eDecoded.EGetResolve(m.best, false).(ecore.EObject).EClass())
	eBookProxy := eDecoded.EGetResolve(m.books, false).(ecore.EList).Get(0).(ecore.EObjectInternal)
	assert.Equal(t, "file:///missing.xml#//@books.0", eBookProxy.EProxyURI().String())
	for _, feature := range []ecore.EStructuralFeature{m.best, m.any} {
		eProxy := eDecoded.EGetResolve(feature, false).(ecore.EObjectInternal)
		require.True(t, eProxy.EIsProxy(), feature.GetName())
		assert.Equal(t, "file:///other.xml#//@books.0", eProxy.EProxyURI().String())
		resolved := eDecoded.EGet(feature).(ecore.EObject)
		assert.False(t, resolved.EIsProxy())
		assert.Equal(t, "x", resolved.EGet(m.name))
	}
	favorite := eDecoded.EGet(m.favorites).(ecore.EList).Get(0).(ecore.EObject)
	assert.Equal(t, "x", favorite.EGet(m.name))
}

// a resource without uri writes the uri of an object of another resource as it is, not relative
// to its own (audit F13)
func TestXMLEncoder_CrossResourceReferencesWithoutResourceURI(t *testing.T) {
	m := newLibraryModel()
	rs := m.newResourceSet()
	other := m.create(m.library, "other")
	x := m.create(m.book, "x")
	other.EGet(m.books).(ecore.EList).Add(x)
	rs.CreateResource(ecore.NewURI("file:///other.xml")).GetContents().Add(other)

	library := m.create(m.library, "l")
	library.ESet(m.best, x)
	library.EGet(m.favorites).(ecore.EList).Add(x)
	eResource := ecore.NewEResourceImpl()
	rs.GetResources().Add(eResource)
	eResource.GetContents().Add(library)

	var document string
	require.NotPanics(t, func() { document = encodeResource(t, eResource, nil) })
	assert.Contains(t, document, `<best href="file:///other.xml#//@books.0"/>`)
	assert.Contains(t, document, `<favorites href="file:///other.xml#//@books.0"/>`)
}

// an object referenced in a list of cross references and contained by no resource is reported
func TestXMLEncoder_DanglingReference(t *testing.T) {
	m := newLibraryModel()
	rs := m.newResourceSet()
	other := m.create(m.library, "other")
	x := m.create(m.book, "x")
	other.EGet(m.books).(ecore.EList).Add(x)
	rs.CreateResource(ecore.NewURI("other.xml")).GetContents().Add(other)

	library := m.create(m.library, "l")
	library.EGet(m.favorites).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{x, m.create(m.book, "dangling")}))
	eResource := rs.CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.Equal(t, 1, eResource.GetErrors().Size())
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "is not contained in a resource")
	assert.Contains(t, buffer.String(), `<favorites href="other.xml#//@books.0"/>`)
}

// the unsettable features set to nil are xsi:nil elements, an unsettable list set empty an empty
// attribute
func TestXMLEncoder_Nil(t *testing.T) {
	m := newLibraryModel()
	library := &nilSetEObject{EObject: m.create(m.library, "l"), nils: []ecore.EStructuralFeature{m.nick, m.optional, m.maybe}}
	others := library.EGet(m.others).(ecore.EList)
	book := m.create(m.book, "b")
	others.Add(book)
	others.Remove(book)
	library.EGet(m.tags).(ecore.EList).Add(nil)
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))

	var buffer bytes.Buffer
	require.NoError(t, NewEncoder(eResource, &buffer, nil).EncodeObject(library))
	document := buffer.String()
	assert.Contains(t, document, `<nick xsi:nil="true"/>`)
	assert.Contains(t, document, `<optional xsi:nil="true"/>`)
	assert.Contains(t, document, `<maybe xsi:nil="true"/>`)
	assert.Contains(t, document, `<tags xsi:nil="true"/>`)
	assert.Contains(t, document, `others=""`)
	assert.Contains(t, document, `xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"`)
}

// nilSetEObject is an object whose nils features are set to nil: a dynamic object does not keep an
// unsettable feature set to nil set, and reads the default value of an attribute
type nilSetEObject struct {
	ecore.EObject
	nils []ecore.EStructuralFeature
}

func (o *nilSetEObject) EIsSet(feature ecore.EStructuralFeature) bool {
	return slices.Contains(o.nils, feature) || o.EObject.EIsSet(feature)
}

func (o *nilSetEObject) EGetResolve(feature ecore.EStructuralFeature, resolve bool) any {
	if slices.Contains(o.nils, feature) {
		return nil
	}
	return o.EObject.EGetResolve(feature, resolve)
}

// the values of the unsettable features: an attribute, a containment and references
func TestXMLEncoder_UnsettableValues(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "l")
	book := m.create(m.book, "b")
	library.EGet(m.books).(ecore.EList).Add(book)
	library.ESet(m.nick, "n")
	library.ESet(m.optional, m.create(m.writer, "o"))
	library.ESet(m.maybe, book)
	library.EGet(m.others).(ecore.EList).Add(book)
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	document := encodeResource(t, eResource, nil)
	assert.Contains(t, document, `nick="n"`)
	assert.Contains(t, document, `maybe="#//@books.0"`)
	assert.Contains(t, document, `others="#//@books.0"`)
	assert.Contains(t, document, `<optional name="o"/>`)

	eDecoded := decodeResource(t, m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml")), document, nil)
	assert.True(t, ecore.Equals(library, eDecoded))
}

// the references to objects of the resource of another resource
func TestXMLEncoder_UnsettableCrossReferences(t *testing.T) {
	m := newLibraryModel()
	rs := m.newResourceSet()
	other := m.create(m.library, "other")
	x := m.create(m.book, "x")
	other.EGet(m.books).(ecore.EList).Add(x)
	rs.CreateResource(ecore.NewURI("other.xml")).GetContents().Add(other)

	library := m.create(m.library, "l")
	library.ESet(m.maybe, x)
	library.EGet(m.others).(ecore.EList).Add(x)
	eResource := rs.CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	document := encodeResource(t, eResource, nil)
	assert.Contains(t, document, `<maybe href="other.xml#//@books.0"/>`)
	assert.Contains(t, document, `<others href="other.xml#//@books.0"/>`)
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestXMLEncoder_EncodeObject(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "l")
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))

	var buffer bytes.Buffer
	encoder := NewEncoder(eResource, &buffer, nil)
	encoder.SetXMLVersion("1.1")
	encoder.SetEncoding("ISO-8859-1")
	require.NoError(t, encoder.EncodeObject(library))
	assert.Equal(t, "<?xml version=\"1.1\" encoding=\"ISO-8859-1\"?>\n<lib:Library xmlns:lib=\"http://lib\" name=\"l\"/>\n", buffer.String())

	// the error of the writer is returned
	err := NewEncoder(eResource, failingWriter{}, nil).EncodeObject(library)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "write failed")
	assert.True(t, eResource.GetErrors().Empty())

	// and reported in the resource by EncodeResource
	eResource.GetContents().Add(library)
	NewEncoder(eResource, failingWriter{}, nil).EncodeResource()
	assert.Equal(t, "write failed", diagnosticError(eResource.GetErrors()))
}

func TestXMLEncoder_EmptyResource(t *testing.T) {
	eResource := ecore.NewEResourceImpl()
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	assert.Empty(t, buffer.String())
}

func TestXMLEncoder_RootObjects(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(m.create(m.library, "first"))
	second := m.create(m.library, "second")
	document := encodeResource(t, eResource, map[string]any{OPTION_ROOT_OBJECTS: ecore.NewImmutableEList([]any{second})})
	assert.Contains(t, document, `name="second"`)
	assert.NotContains(t, document, `name="first"`)
}

// the ids of the objects are written in the id attribute, and the references by id
func TestXMLEncoder_IDs(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "l")
	book := m.create(m.book, "b")
	library.EGet(m.books).(ecore.EList).Add(book)
	library.ESet(m.best, book)
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.SetObjectIDManager(newStringIDManager())
	eResource.GetContents().Add(library)
	require.NoError(t, eResource.GetObjectIDManager().SetID(library, "L"))
	require.NoError(t, eResource.GetObjectIDManager().SetID(book, "B<1>"))
	options := map[string]any{OPTION_ID_ATTRIBUTE_NAME: "id"}

	document := encodeResource(t, eResource, options)
	assert.Contains(t, document, `id="L"`)
	assert.Contains(t, document, `<books id="B&lt;1&gt;" name="b"/>`)
	assert.Contains(t, document, `best="#B&lt;1&gt;"`)

	eDecodedResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eDecodedResource.SetObjectIDManager(newStringIDManager())
	eDecoded := decodeResource(t, eDecodedResource, document, options)
	eBook := eDecoded.EGet(m.books).(ecore.EList).Get(0).(ecore.EObject)
	assert.Equal(t, "L", eDecodedResource.GetObjectIDManager().GetID(eDecoded))
	assert.Equal(t, "B<1>", eDecodedResource.GetObjectIDManager().GetID(eBook))
	assert.Same(t, eBook, eDecoded.EGet(m.best))
}

// with the encoded attribute style, the references to objects of another resource are attributes,
// prefixed with the class of an object of a type other than the abstract reference type
func TestXMLEncoder_EncodedAttributeStyle(t *testing.T) {
	m := newLibraryModel()
	rs := m.newResourceSet()
	other := m.create(m.library, "other")
	x := m.create(m.novel, "x")
	y := m.create(m.book, "y")
	other.EGet(m.books).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{x, y}))
	eOther := rs.CreateResource(ecore.NewURI("file:///other.xml"))
	eOther.GetContents().Add(other)

	library := m.create(m.library, "l")
	library.ESet(m.best, x)
	library.ESet(m.any, x)
	library.ESet(m.maybe, y)
	library.EGet(m.favorites).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{x, y}))
	library.EGet(m.others).(ecore.EList).Add(y)
	proxy := m.ePackage.GetEFactoryInstance().Create(m.book).(ecore.EObjectInternal)
	proxy.ESetProxyURI(ecore.NewURI("file:///missing.xml#//@books.0"))
	library.EGet(m.books).(ecore.EList).Add(proxy)
	eResource := rs.CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	document := encodeResource(t, eResource, map[string]any{OPTION_USE_ENCODED_ATTRIBUTE_STYLE: true})
	assert.Contains(t, document, `best="other.xml#//@books.0"`)
	assert.Contains(t, document, `any="lib:Novel other.xml#//@books.0"`)
	assert.Contains(t, document, `maybe="other.xml#//@books.1"`)
	assert.Contains(t, document, `favorites="other.xml#//@books.0 other.xml#//@books.1"`)
	assert.Contains(t, document, `others="other.xml#//@books.1"`)
	// a containment is still an element
	assert.Contains(t, document, `<books href="missing.xml#//@books.0"/>`)

	// decoded as proxies, resolved in a resource set holding the other resource
	drs := m.newResourceSet()
	decodeResource(t, drs.CreateResource(ecore.NewURI("file:///other.xml")), encodeResource(t, eOther, nil), nil)
	eDecoded := decodeResource(t, drs.CreateResource(ecore.NewURI("file:///library.xml")), document, nil)
	assert.Equal(t, m.novel, eDecoded.EGetResolve(m.any, false).(ecore.EObject).EClass())
	for _, feature := range []ecore.EStructuralFeature{m.best, m.any, m.maybe} {
		eProxy := eDecoded.EGetResolve(feature, false).(ecore.EObjectInternal)
		require.True(t, eProxy.EIsProxy(), feature.GetName())
		assert.False(t, eDecoded.EGet(feature).(ecore.EObject).EIsProxy(), feature.GetName())
	}
	favorites := eDecoded.EGet(m.favorites).(ecore.EList)
	require.Equal(t, 2, favorites.Size())
	assert.Equal(t, "x", favorites.Get(0).(ecore.EObject).EGet(m.name))
	assert.Equal(t, "y", favorites.Get(1).(ecore.EObject).EGet(m.name))
}

// an object referenced by an IDREF and contained by no resource is reported, and not written as
// "#/-1", which could not be read back (audit F10)
func TestXMLEncoder_DanglingIDRef(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "l")
	dangling := m.create(m.book, "dangling")
	library.ESet(m.best, dangling)
	library.EGet(m.favorites).(ecore.EList).Add(dangling)
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.Equal(t, 2, eResource.GetErrors().Size(), "best and favorites")
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "is not contained in a resource")
	assert.NotContains(t, buffer.String(), "/-1")
	assert.NotContains(t, buffer.String(), "best=")
	assert.NotContains(t, buffer.String(), "favorites=")

	// EncodeObject fails
	buffer.Reset()
	assert.Error(t, NewEncoder(eResource, &buffer, nil).EncodeObject(library))
}

// newStringIDManager is an object id manager of string ids
func newStringIDManager() ecore.EObjectIDManager {
	return ecore.NewUniqueIDManager(
		func() string { return "" },
		func(id string) bool { return id != "" },
		func(id any) (string, error) { s, _ := id.(string); return s, nil },
		func(string) {})
}

// The encoder declares the xsi prefix of the xsi:nil elements it writes: it wrote xsi:nil without
// declaring xsi, a document no conforming parser reads, and the decoder reported "Feature nil not
// found" for each (audit F08).
func TestXMLEncoder_NilDeclaresXSI(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "l")
	library.ESet(m.optional, nil)
	library.ESet(m.maybe, nil)
	r := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	r.GetContents().Add(library)
	var w strings.Builder
	NewEncoder(r, &w, nil).EncodeResource()
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	assert.Contains(t, w.String(), `xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"`)

	decoded := decodeWithErrors(t, m, w.String(), nil)
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	loaded := decoded.GetContents().Get(0).(ecore.EObject)
	assert.True(t, loaded.EIsSet(m.optional))
	assert.Nil(t, loaded.EGet(m.optional))
	assert.True(t, loaded.EIsSet(m.maybe))
	assert.Nil(t, loaded.EGet(m.maybe))
}

// the root element of an object whose class is in a cycle of first super types, an invalid model,
// is searched in each class once
func TestXMLEncoder_RootFeatureSuperTypesCycle(t *testing.T) {
	m := newKindsModel()
	m.root.GetESuperTypes().Add(m.target)
	m.target.GetESuperTypes().Add(m.root)
	processor := NewProcessor(ProcessorPackages([]ecore.EPackage{m.pkg}))
	resource := processor.GetResourceSet().CreateResource(ecore.NewURI("root.xml"))
	resource.GetContents().Add(m.pkg.GetEFactoryInstance().Create(m.root))
	encoded := processor.SaveToString(resource, map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()})
	assert.Contains(t, encoded, "<kinds:Root")
}

// an unset feature with a default value is saved only with the keep defaults option
func TestXMLEncoder_KeepDefaults(t *testing.T) {
	m := newLibraryModel()
	m.pages.SetDefaultValueLiteral("100")
	library := m.create(m.library, "l")
	library.EGet(m.books).(ecore.EList).Add(m.create(m.book, "b"))
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	assert.NotContains(t, encodeResource(t, eResource, nil), `pages=`)
	assert.NotContains(t, encodeResource(t, eResource, map[string]any{OPTION_KEEP_DEFAULTS: false}), `pages=`)
	assert.Contains(t, encodeResource(t, eResource, map[string]any{OPTION_KEEP_DEFAULTS: true}), `pages="100"`)
	// a feature without a default value is still not saved
	assert.NotContains(t, encodeResource(t, eResource, map[string]any{OPTION_KEEP_DEFAULTS: true}), `nick=`)
}

// the values with XML special characters and whitespaces are escaped as XML requires, as EMF does:
// an apostrophe stays an apostrophe, and so does a double quote in a text. The document is read back
// with the same values
func TestXMLEncoder_Escape(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	ePackage.SetNsURI("http://p")
	ePackage.SetNsPrefix("p")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("C")
	ePackage.GetEClassifiers().Add(eClass)
	single := f.CreateEAttribute()
	single.SetName("single")
	single.SetEType(ecore.GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(single)
	many := f.CreateEAttribute()
	many.SetName("many")
	many.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	many.SetEType(ecore.GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(many)

	eObject := ePackage.GetEFactoryInstance().Create(eClass)
	eObject.ESet(single, "a\nb\tc\r<&>\"'")
	eObject.EGet(many).(ecore.EList).Add("x<y&z \"'")

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := eResourceSet.CreateResource(ecore.NewURI("file:///escape.xml"))
	eResource.GetContents().Add(eObject)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.True(t, eResource.GetErrors().Empty())
	assert.Contains(t, buffer.String(), `single="a&#xA;b&#x9;c&#13;&lt;&amp;&gt;&quot;'"`)
	assert.Contains(t, buffer.String(), `<many>x&lt;y&amp;z "'</many>`)

	eDecoded := eResourceSet.CreateResource(ecore.NewURI("file:///escape-decoded.xml"))
	NewDecoder(eDecoded, bytes.NewReader(buffer.Bytes()), nil).DecodeResource()
	require.True(t, eDecoded.GetErrors().Empty())
	require.Equal(t, 1, eDecoded.GetContents().Size())
	eDecodedObject := eDecoded.GetContents().Get(0).(ecore.EObject)
	assert.Equal(t, "a\nb\tc\r<&>\"'", eDecodedObject.EGet(single))
	assert.Equal(t, []any{"x<y&z \"'"}, eDecodedObject.EGet(many).(ecore.EList).ToArray())
}

// The infinite and NaN floats, single or many, double or float, are written in the XSD lexical
// space (INF, -INF, NaN) and read back.
func TestXMLEncoder_SpecialFloats(t *testing.T) {
	m := newFloatModel()
	sample := m.ePackage.GetEFactoryInstance().Create(m.sample)
	sample.ESet(m.d1, math.Inf(1))
	sample.ESet(m.d2, math.Inf(-1))
	sample.ESet(m.d3, math.NaN())
	sample.ESet(m.f1, float32(math.Inf(1)))
	sample.ESet(m.finite, 1.5)
	sample.ESet(m.label, "+Inf")
	sample.EGet(m.ds).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{math.Inf(1), math.Inf(-1), math.NaN(), 2.5}))
	eResource := m.newResource()
	eResource.GetContents().Add(sample)

	document := encodeResource(t, eResource, nil)
	assert.Contains(t, document, `d1="INF"`)
	assert.Contains(t, document, `d2="-INF"`)
	assert.Contains(t, document, `d3="NaN"`)
	assert.Contains(t, document, `f1="INF"`)
	assert.Contains(t, document, `finite="1.5"`)
	assert.Contains(t, document, `label="+Inf"`, "a string is not a float")
	assert.Contains(t, document, "<ds>INF</ds>")
	assert.Contains(t, document, "<ds>-INF</ds>")
	assert.Contains(t, document, "<ds>NaN</ds>")
	assert.Contains(t, document, "<ds>2.5</ds>")
	assert.NotContains(t, document, "Inf<")

	decoded := decodeResource(t, m.newResource(), document, nil)
	assert.True(t, math.IsInf(decoded.EGet(m.d1).(float64), 1))
	assert.True(t, math.IsInf(decoded.EGet(m.d2).(float64), -1))
	assert.True(t, math.IsNaN(decoded.EGet(m.d3).(float64)))
	assert.True(t, math.IsInf(float64(decoded.EGet(m.f1).(float32)), 1))
	assert.Equal(t, 1.5, decoded.EGet(m.finite))
	assert.Equal(t, "+Inf", decoded.EGet(m.label))
	ds := decoded.EGet(m.ds).(ecore.EList)
	require.Equal(t, 4, ds.Size())
	assert.True(t, math.IsInf(ds.Get(0).(float64), 1))
	assert.True(t, math.IsInf(ds.Get(1).(float64), -1))
	assert.True(t, math.IsNaN(ds.Get(2).(float64)))
	assert.Equal(t, 2.5, ds.Get(3))
}

// The largest double, as SWORD writes it, is read and written back as it was, not as the 309
// digits of its decimal form.
func TestXMLEncoder_LargeFloatsKeepTheExponentForm(t *testing.T) {
	m := newFloatModel()
	document := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<floats:Sample xmlns:floats="http://floats" d1="1.7976931348623157e+308" d2="1e-07" finite="0.5">` + "\n" +
		`  <ds>1.7976931348623157e+308</ds>` + "\n" +
		`</floats:Sample>` + "\n"
	decoded := decodeResource(t, m.newResource(), document, nil)
	assert.Equal(t, math.MaxFloat64, decoded.EGet(m.d1))
	eResource := m.newResource()
	eResource.GetContents().Add(decoded)
	assert.Equal(t, document, encodeResource(t, eResource, nil))
}

func TestConvertToString(t *testing.T) {
	eDouble := ecore.GetPackage().GetEDouble()
	eFloat := ecore.GetPackage().GetEFloat()
	eString := ecore.GetPackage().GetEString()
	for _, test := range []struct {
		name      string
		eDataType ecore.EDataType
		value     any
		expected  string
	}{
		{"double +inf", eDouble, math.Inf(1), "INF"},
		{"double -inf", eDouble, math.Inf(-1), "-INF"},
		{"double nan", eDouble, math.NaN(), "NaN"},
		{"double finite", eDouble, -0.25, "-0.25"},
		{"double zero", eDouble, 0.0, "0"},
		{"double max", eDouble, math.MaxFloat64, "1.7976931348623157e+308"},
		{"double -max", eDouble, -math.MaxFloat64, "-1.7976931348623157e+308"},
		{"double 1e21", eDouble, 1e21, "1e+21"},
		{"double under 1e21", eDouble, 1e20, "100000000000000000000"},
		{"double 1e-6", eDouble, 1e-6, "0.000001"},
		{"double under 1e-6", eDouble, 1e-7, "1e-07"},
		{"double smallest", eDouble, math.SmallestNonzeroFloat64, "5e-324"},
		{"float +inf", eFloat, float32(math.Inf(1)), "INF"},
		{"float -inf", eFloat, float32(math.Inf(-1)), "-INF"},
		{"float nan", eFloat, float32(math.NaN()), "NaN"},
		{"float finite", eFloat, float32(0.5), "0.5"},
		{"float max", eFloat, float32(math.MaxFloat32), "3.4028235e+38"},
		{"float smallest", eFloat, float32(math.SmallestNonzeroFloat32), "1e-45"},
		{"string", eString, "+Inf", "+Inf"},
	} {
		t.Run(test.name, func(t *testing.T) {
			eFactory := test.eDataType.GetEPackage().GetEFactoryInstance()
			assert.Equal(t, test.expected, convertToString(eFactory, test.eDataType, test.value))
		})
	}
}

// packages of the same prefix: the prefixes of the next ones are numbered
func TestXMLEncoder_PrefixCollisions(t *testing.T) {
	f := ecore.GetFactory()
	m := newLibraryModel()
	rs := m.newResourceSet()
	library := m.create(m.library, "l")
	for i := 1; i <= 3; i++ {
		ePackage := f.CreateEPackage()
		ePackage.SetName("lib")
		ePackage.SetNsURI(fmt.Sprintf("http://lib%d", i))
		ePackage.SetNsPrefix("lib")
		ePackage.SetEFactoryInstance(f.CreateEFactory())
		eClass := f.CreateEClass()
		eClass.SetName("Book")
		eClass.GetESuperTypes().Add(m.book)
		ePackage.GetEClassifiers().Add(eClass)
		rs.GetPackageRegistry().RegisterPackage(ePackage)
		library.EGet(m.books).(ecore.EList).Add(ePackage.GetEFactoryInstance().Create(eClass))
	}
	eResource := rs.CreateResource(ecore.NewURI("library.xml"))
	eResource.GetContents().Add(library)

	var document string
	done := make(chan struct{})
	go func() {
		defer close(done)
		document = encodeResource(t, eResource, nil)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.FailNow(t, "the encoder does not end")
	}
	assert.Contains(t, document, `xmlns:lib_1="http://lib1"`)
	assert.Contains(t, document, `xmlns:lib_2="http://lib2"`)
	assert.Contains(t, document, `xmlns:lib_3="http://lib3"`)
	assert.Contains(t, document, `<books xsi:type="lib_3:Book"/>`)

	eDecoded := decodeResource(t, rs.CreateResource(ecore.NewURI("decoded.xml")), document, nil)
	assert.True(t, ecore.Equals(library, eDecoded))
}

// the hooks of an encoder embedding Encoder are called instead of its own
type hookedEncoder struct {
	*Encoder
}

func (e *hookedEncoder) SaveNamespaces() {
	e.Encoder.SaveNamespaces()
	e.AddAttribute("version", "2")
}

func TestXMLEncoder_Interfaces(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("library.xml"))
	eResource.GetContents().Add(m.create(m.library, "l"))
	var buffer bytes.Buffer
	encoder := &hookedEncoder{Encoder: NewEncoder(eResource, &buffer, nil)}
	encoder.SetInterfaces(encoder)
	encoder.SetExtendedMetaData(nil)
	encoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty())
	assert.Contains(t, buffer.String(), `<lib:Library xmlns:lib="http://lib" version="2" name="l"/>`)
}

// a string holding a character no XML document can hold is a save error: it was written raw and
// the document did not load (audit F04)
func TestXMLEncoder_InvalidCharacters(t *testing.T) {
	m := newLibraryModel()
	for _, value := range []string{"a\x01b", "a\x00b", "a\xffb", "a￾b", "a￿b"} {
		for _, asElement := range []bool{false, true} {
			library := m.create(m.library, "l")
			if asElement {
				// a many-valued attribute is written as elements
				library.EGet(m.tags).(ecore.EList).Add(value)
			} else {
				library.ESet(m.name, value)
			}
			r := m.newResourceSet().CreateResource(ecore.NewURI("file:///invalid.xml"))
			r.GetContents().Add(library)
			var w bytes.Buffer
			NewEncoder(r, &w, nil).EncodeResource()
			require.Equal(t, 1, r.GetErrors().Size(), "%q element=%v", value, asElement)
			assert.Contains(t, r.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "was found", "%q", value)
		}
	}
}

// what XML can hold is written, and read back
func TestXMLEncoder_ValidCharacters(t *testing.T) {
	m := newLibraryModel()
	value := "tab\tline\ncr\r é € \U0001F600 �"
	library := m.create(m.library, "l")
	library.ESet(m.name, value)
	library.EGet(m.tags).(ecore.EList).Add(value)
	r := m.newResourceSet().CreateResource(ecore.NewURI("file:///valid.xml"))
	r.GetContents().Add(library)
	var w bytes.Buffer
	NewEncoder(r, &w, nil).EncodeResource()
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))

	decoded := decodeWithErrors(t, m, w.String(), nil)
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	loaded := decoded.GetContents().Get(0).(ecore.EObject)
	assert.Equal(t, value, loaded.EGet(m.name))
	assert.Equal(t, []any{value}, loaded.EGet(m.tags).(ecore.EList).ToArray())
}

func withKind(element ecore.ENamedElement, kind, name string) {
	annotation := ecore.GetFactory().CreateEAnnotation()
	annotation.SetSource("http:///org/eclipse/emf/ecore/util/ExtendedMetaData")
	annotation.GetDetails().Put("kind", kind)
	if name != "" {
		annotation.GetDetails().Put("name", name)
	}
	element.GetEAnnotations().Add(annotation)
}

func newKindsModel() *kindsModel {
	f := ecore.GetFactory()
	m := &kindsModel{pkg: f.CreateEPackage()}
	m.pkg.SetName("kinds")
	m.pkg.SetNsPrefix("kinds")
	m.pkg.SetNsURI("urn:kinds")
	newClass := func(name string) ecore.EClass {
		c := f.CreateEClass()
		c.SetName(name)
		m.pkg.GetEClassifiers().Add(c)
		return c
	}
	newAttribute := func(owner ecore.EClass, name string) ecore.EAttribute {
		a := f.CreateEAttribute()
		a.SetName(name)
		a.SetEType(ecore.GetPackage().GetEString())
		owner.GetEStructuralFeatures().Add(a)
		return a
	}
	newReference := func(owner ecore.EClass, name string, target ecore.EClass, containment, many bool) ecore.EReference {
		r := f.CreateEReference()
		r.SetName(name)
		r.SetEType(target)
		r.SetContainment(containment)
		if many {
			r.SetUpperBound(-1)
		}
		owner.GetEStructuralFeatures().Add(r)
		return r
	}
	m.root, m.target, m.note = newClass("Root"), newClass("Target"), newClass("Note")
	m.targetName = newAttribute(m.target, "name")
	m.noteText = newAttribute(m.note, "text")
	withKind(m.noteText, "simple", ":0")
	m.category = newAttribute(m.root, "category")
	withKind(m.category, "element", "")
	m.ref = newReference(m.root, "ref", m.target, false, false)
	withKind(m.ref, "attribute", "")
	m.refs = newReference(m.root, "refs", m.target, false, true)
	withKind(m.refs, "attribute", "")
	m.children = newReference(m.root, "children", m.target, true, true)
	m.notes = newReference(m.root, "notes", m.note, true, true)
	return m
}

// A reference declared kind="attribute" is written as an attribute and read back as one.
func TestXMLEncoderKindAttributeReferenceToAnotherResource(t *testing.T) {
	m := newKindsModel()
	proxy := func(uri string) ecore.EObject {
		o := m.pkg.GetEFactoryInstance().Create(m.target)
		o.(ecore.EObjectInternal).ESetProxyURI(ecore.NewURI(uri))
		return o
	}
	root := m.pkg.GetEFactoryInstance().Create(m.root)
	root.ESet(m.ref, proxy("other.xml#//first"))
	root.EGet(m.refs).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{proxy("other.xml#//first"), proxy("other.xml#//second")}))

	encoded, reloaded := m.roundTrip(t, root)
	assert.Contains(t, encoded, ` ref="other.xml#//first"`)
	assert.Contains(t, encoded, ` refs="other.xml#//first other.xml#//second"`)
	assert.NotContains(t, encoded, "href=")
	assert.Equal(t, "other.xml#//first", reloaded.EGetResolve(m.ref, false).(ecore.EObjectInternal).EProxyURI().String())
	assert.Equal(t, 2, reloaded.EGetResolve(m.refs, false).(ecore.EList).Size())
}

// A kind="attribute" reference to an object in no resource is a dangling reference, an error of
// the save as EMF's handleDanglingHREF reports it: not an href element, nor an IDREF "#/-1",
// which could not be read back (audit F10).
func TestXMLEncoderKindAttributeReferenceToADetachedObject(t *testing.T) {
	m := newKindsModel()
	root := m.pkg.GetEFactoryInstance().Create(m.root)
	root.ESet(m.ref, m.pkg.GetEFactoryInstance().Create(m.target))
	processor := NewProcessor(ProcessorPackages([]ecore.EPackage{m.pkg}))
	resource := processor.GetResourceSet().CreateResource(ecore.NewURI("root.xml"))
	resource.GetContents().Add(root)
	encoded := processor.SaveToString(resource, map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()})
	require.Equal(t, 1, resource.GetErrors().Size())
	assert.Contains(t, diagnosticError(resource.GetErrors()), "is not contained in a resource")
	assert.NotContains(t, encoded, ` ref=`)
	assert.NotContains(t, encoded, "/-1")
	assert.NotContains(t, encoded, "href=")
}

// A kind="simple" attribute is the element's text content.
func TestXMLEncoderKindSimpleContentIsElementText(t *testing.T) {
	m := newKindsModel()
	root := m.pkg.GetEFactoryInstance().Create(m.root)
	note := m.pkg.GetEFactoryInstance().Create(m.note)
	note.ESet(m.noteText, "en g/m3 & more")
	root.EGet(m.notes).(ecore.EList).Add(note)

	encoded, reloaded := m.roundTrip(t, root)
	assert.Contains(t, encoded, ">en g/m3 &amp; more</notes>")
	assert.Equal(t, "en g/m3 & more", reloaded.EGet(m.notes).(ecore.EList).Get(0).(ecore.EObject).EGet(m.noteText))
}

// An object saved with both a kind="simple" text and child elements does not load its text back:
// the save warns, once per class (audit F14).
func TestXMLEncoderKindSimpleContentWithChildrenWarns(t *testing.T) {
	m := newKindsModel()
	parts := ecore.GetFactory().CreateEReference()
	parts.SetName("parts")
	parts.SetEType(m.target)
	parts.SetContainment(true)
	parts.SetUpperBound(-1)
	m.note.GetEStructuralFeatures().Add(parts)

	newNote := func(text string, withPart bool) ecore.EObject {
		note := m.pkg.GetEFactoryInstance().Create(m.note)
		note.ESet(m.noteText, text)
		if withPart {
			note.EGet(parts).(ecore.EList).Add(m.pkg.GetEFactoryInstance().Create(m.target))
		}
		return note
	}
	save := func(notes ...ecore.EObject) ecore.EResource {
		root := m.pkg.GetEFactoryInstance().Create(m.root)
		root.EGet(m.notes).(ecore.EList).AddAll(ecore.NewImmutableEList(func() []any {
			values := make([]any, len(notes))
			for i, note := range notes {
				values[i] = note
			}
			return values
		}()))
		processor := NewProcessor(ProcessorPackages([]ecore.EPackage{m.pkg}))
		resource := processor.GetResourceSet().CreateResource(ecore.NewURI("root.xml"))
		resource.GetContents().Add(root)
		processor.SaveToString(resource, map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()})
		require.True(t, resource.GetErrors().Empty())
		return resource
	}

	resource := save(newNote("first", true), newNote("second", true), newNote("third", false))
	require.Equal(t, 1, resource.GetWarnings().Size())
	assert.Contains(t, resource.GetWarnings().Get(0).(ecore.EDiagnostic).GetMessage(),
		"An object of class Note is saved with both the text of feature text and child elements")

	assert.True(t, save(newNote("only text", false), newNote("", true)).GetWarnings().Empty())
}

// A scalar attribute declared kind="element" is written as a child element.
func TestXMLEncoderKindElementAttributeIsAChildElement(t *testing.T) {
	m := newKindsModel()
	root := m.pkg.GetEFactoryInstance().Create(m.root)
	root.ESet(m.category, "ANT & co")

	encoded, reloaded := m.roundTrip(t, root)
	assert.Contains(t, encoded, "<category>ANT &amp; co</category>")
	assert.NotContains(t, encoded, ` category="`)
	assert.Equal(t, "ANT & co", reloaded.EGet(m.category))
}

// with a line width, an attribute starts a new line once the line is longer, as EMF wraps them:
// indented by two levels from its element, the namespaces of the root element included, which
// the width of the other attributes does not count, as they are added at the end
func TestXMLEncoder_LineWidth(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "library")
	library.EGet(m.books).(ecore.EList).Add(m.create(m.book, "a book whose name is long enough"))
	library.EGet(m.books).(ecore.EList).Get(0).(ecore.EObject).ESet(m.pages, 10)
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)

	for _, options := range []map[string]any{nil, {OPTION_LINE_WIDTH: 0}, {OPTION_LINE_WIDTH: -1}} {
		document := encodeResource(t, eResource, options)
		assert.Equal(t, 4, strings.Count(document, "\n"), options)
	}

	document := encodeResource(t, eResource, map[string]any{OPTION_LINE_WIDTH: 10})
	assert.Equal(t, strings.Join([]string{
		`<?xml version="1.0" encoding="UTF-8"?>`,
		`<lib:Library`,
		`    xmlns:lib="http://lib"`,
		`    name="library">`,
		`  <books name="a book whose name is long enough"`,
		`      pages="10"/>`,
		`</lib:Library>`,
		``,
	}, "\n"), strings.ReplaceAll(document, "\r\n", "\n"))
}

// EncodeObject of an object in no resource writes the references to its own tree as if it were the
// root of the resource: they were written "#/-1", and the document did not load (audit F06)
func TestXMLEncoder_EncodeObjectOutsideResource(t *testing.T) {
	m := newLibraryModel()
	library := m.create(m.library, "l")
	b0 := m.create(m.book, "b0")
	b1 := m.create(m.book, "b1")
	library.EGet(m.books).(ecore.EList).Add(b0)
	library.EGet(m.books).(ecore.EList).Add(b1)
	library.ESet(m.best, b1)
	library.EGet(m.favorites).(ecore.EList).Add(b1)
	library.EGet(m.favorites).(ecore.EList).Add(b0)
	library.ESet(m.any, library)
	require.Nil(t, library.EResource())

	r := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	var w bytes.Buffer
	require.NoError(t, NewEncoder(r, &w, nil).EncodeObject(library))
	assert.NotContains(t, w.String(), "/-1")

	decoded := decodeWithErrors(t, m, w.String(), nil)
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	loaded := decoded.GetContents().Get(0).(ecore.EObject)
	books := loaded.EGet(m.books).(ecore.EList)
	assert.Equal(t, books.Get(1), loaded.EGet(m.best))
	assert.Equal(t, []string{"b1", "b0"}, names(m, loaded.EGet(m.favorites)))
	assert.Equal(t, loaded, loaded.EGet(m.any))
}

// a data type feature of a document root is a root element of simple type, whatever its kind but
// attribute: it
// was written as an attribute of the nameless element of the document root (audit F17)
func TestXMLEncoder_DocumentRootOfSimpleType(t *testing.T) {
	m := newDocumentRootModel()
	f := ecore.GetFactory()
	title := f.CreateEAttribute()
	title.SetName("title")
	title.SetEType(ecore.GetPackage().GetEString())
	eAnnotation := f.CreateEAnnotation()
	eAnnotation.SetSource(annotationURI)
	eAnnotation.GetDetails().Put("name", "title")
	eAnnotation.GetDetails().Put("namespace", "##targetNamespace")
	title.GetEAnnotations().Add(eAnnotation)
	m.documentRoot.GetEStructuralFeatures().Add(title)

	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	root := m.ePackage.GetEFactoryInstance().Create(m.documentRoot)
	root.ESet(title, "hello")
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("title.xml"))
	eResource.GetContents().Add(root)
	document := encodeResource(t, eResource, options)
	assert.Equal(t, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<lib:title xmlns:lib=\"http://lib\">hello</lib:title>\n", document)

	decoded := decodeResource(t, m.newResourceSet().CreateResource(ecore.NewURI("title.xml")), document, options)
	assert.Equal(t, "hello", decoded.EGet(title))
}

// a document root without root element has no document to write: an error of the save, where it
// wrote "/>" (audit F17)
func TestXMLEncoder_EmptyDocumentRoot(t *testing.T) {
	m := newDocumentRootModel()
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("empty.xml"))
	eResource.GetContents().Add(m.ePackage.GetEFactoryInstance().Create(m.documentRoot))
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, options).EncodeResource()
	require.False(t, eResource.GetErrors().Empty())
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "no root element")
	assert.NotContains(t, buffer.String(), "/>")
}

// an XML document holds one root, as EMF's XMLSaveImpl writes it: the roots after the first are
// not written, and the resource says so with a warning, where it was silent (audit F05)
func TestXMLEncoder_SeveralRootsWarning(t *testing.T) {
	m := newLibraryModel()
	r := m.newResourceSet().CreateResource(ecore.NewURI("file:///roots.xml"))
	r.GetContents().Add(m.create(m.library, "l1"))
	r.GetContents().Add(m.create(m.library, "l2"))
	var w bytes.Buffer
	NewEncoder(r, &w, nil).EncodeResource()
	assert.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	require.Equal(t, 1, r.GetWarnings().Size())
	assert.Contains(t, r.GetWarnings().Get(0).(ecore.EDiagnostic).GetMessage(), "2 root objects")
	assert.Contains(t, w.String(), `name="l1"`)
	assert.NotContains(t, w.String(), `name="l2"`)
}

// OPTION_SCHEMA_LOCATION names the schemas of a document a save writes, over the ones its document
// root records, and leaves the document root as it is.
func TestXMLSchemaLocationOption(t *testing.T) {
	m := newDocumentRootModel()
	emd := NewExtendedMetaData()
	document := `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://lib schemas/1.0/lib.xsd" name="l"/>
`
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("library.xml"))
	root := decodeResource(t, eResource, document, map[string]any{OPTION_EXTENDED_META_DATA: emd})
	encode := func(locations map[string]string) string {
		return encodeResource(t, eResource, map[string]any{OPTION_EXTENDED_META_DATA: emd, OPTION_SCHEMA_LOCATION: locations})
	}
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://lib schemas/2.0/lib.xsd http://other other.xsd" name="l"/>
`, encode(map[string]string{"http://other": "other.xsd", "http://lib": "schemas/2.0/lib.xsd"}))
	// an empty option writes no schema; xmlns:xsi is still declared by the prefix map of the document
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="l"/>
`, encode(map[string]string{}))
	assert.Equal(t, "schemas/1.0/lib.xsd", root.EGet(m.schemaLocation).(ecore.EMap).GetValue("http://lib"))
}

// OPTION_SCHEMA_LOCATION with a schema without namespace writes a document without namespace from a
// document with one: its xsi:noNamespaceSchemaLocation, or none for an empty location.
func TestXMLSchemaLocationOptionNoNamespace(t *testing.T) {
	_, rs := newUnqualifiedDocumentRootModel()
	emd := NewExtendedMetaData()
	eResource := rs.CreateResource(ecore.NewURI("library.xml"))
	decodeResource(t, eResource, `<lib:library xmlns:lib="http://lib" name="l"><books name="b"/></lib:library>`, map[string]any{OPTION_EXTENDED_META_DATA: emd})
	encode := func(locations map[string]string) string {
		return encodeResource(t, eResource, map[string]any{OPTION_EXTENDED_META_DATA: emd, OPTION_SCHEMA_LOCATION: locations})
	}
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="lib.xsd" name="l">
  <books name="b"/>
</library>
`, encode(map[string]string{"": "lib.xsd"}))
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<library name="l">
  <books name="b"/>
</library>
`, encode(map[string]string{"": ""}))
}

// putInResource puts the package of a model in a resource at uri, as a package loaded from a file.
func putInResource(ePackage ecore.EPackage, uri string) {
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(ecore.NewURI(uri))
	eResource.GetContents().Add(ePackage)
}

// OPTION_SCHEMA_LOCATION true writes the location of the packages of the document, as EMF: the uri of
// the resource of a package, relative to the document, and none for a package without resource or
// registered at its namespace.
func TestXMLSchemaLocationOptionPackages(t *testing.T) {
	m := newDocumentRootModel()
	emd := NewExtendedMetaData()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///data/library.xml"))
	decodeResource(t, eResource, `<lib:library xmlns:lib="http://lib" name="l"/>`, map[string]any{OPTION_EXTENDED_META_DATA: emd})
	options := map[string]any{OPTION_EXTENDED_META_DATA: emd, OPTION_SCHEMA_LOCATION: true}

	// a package without resource
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" name="l"/>
`, encodeResource(t, eResource, options))

	// a package loaded from a file
	putInResource(m.ePackage, "file:///data/schemas/lib.ecore")
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://lib schemas/lib.ecore" name="l"/>
`, encodeResource(t, eResource, options))
	// false writes none
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" name="l"/>
`, encodeResource(t, eResource, map[string]any{OPTION_EXTENDED_META_DATA: emd, OPTION_SCHEMA_LOCATION: false}))

	// a package registered at its namespace, as a generated package is
	putInResource(m.ePackage, "http://lib")
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" name="l"/>
`, encodeResource(t, eResource, options))
}

// OPTION_SCHEMA_LOCATION true keeps the schemas a document names, and gives a location to the schema
// without namespace it names without one.
func TestXMLSchemaLocationOptionPackagesNoNamespace(t *testing.T) {
	m, rs := newUnqualifiedDocumentRootModel()
	emd := NewExtendedMetaData()
	putInResource(m.ePackage, "file:///data/schemas/lib.ecore")
	eResource := rs.CreateResource(ecore.NewURI("file:///data/library.xml"))
	root := decodeResource(t, eResource, `<library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="lib.xsd" name="l"/>`, map[string]any{OPTION_EXTENDED_META_DATA: emd})
	options := map[string]any{OPTION_EXTENDED_META_DATA: emd, OPTION_SCHEMA_LOCATION: true}
	kept := `<?xml version="1.0" encoding="UTF-8"?>
<library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="lib.xsd" name="l"/>
`
	assert.Equal(t, kept, encodeResource(t, eResource, options))

	root.EGet(m.schemaLocation).(ecore.EMap).Put("", "")
	assert.Equal(t, `<?xml version="1.0" encoding="UTF-8"?>
<library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="schemas/lib.ecore" name="l"/>
`, encodeResource(t, eResource, options))
}

// newDocumentRootAttribute adds to the document root of m a string attribute with the extended
// metadata details
func newDocumentRootAttribute(m *documentRootModel, name string, details map[string]string) ecore.EAttribute {
	f := ecore.GetFactory()
	eAttribute := f.CreateEAttribute()
	eAttribute.SetName(name)
	eAttribute.SetEType(ecore.GetPackage().GetEString())
	eAnnotation := f.CreateEAnnotation()
	eAnnotation.SetSource(annotationURI)
	for key, value := range details {
		eAnnotation.GetDetails().Put(key, value)
	}
	eAttribute.GetEAnnotations().Add(eAnnotation)
	m.documentRoot.GetEStructuralFeatures().Add(eAttribute)
	return eAttribute
}

// a document root without root element writes nothing, not even the namespaces of its prefix map,
// which followed the header (audit F17)
func TestXMLEncoder_EmptyDocumentRootWritesNothing(t *testing.T) {
	m := newDocumentRootModel()
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	root := m.ePackage.GetEFactoryInstance().Create(m.documentRoot)
	root.EGet(m.prefixMap).(ecore.EMap).Put("foo", "http://foo")
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("empty.xml"))
	eResource.GetContents().Add(root)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, options).EncodeResource()
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "no root element")
	assert.Empty(t, buffer.String())
}

// a feature set to nil and a kind="attribute" feature of a document root are no root element: a
// nil value writes nothing, and a global attribute is no element (audit F17)
func TestXMLEncoder_DocumentRootWithoutElementValue(t *testing.T) {
	m := newDocumentRootModel()
	title := newDocumentRootAttribute(m, "title", map[string]string{"name": "title", "namespace": "##targetNamespace"})
	title.SetUnsettable(true)
	lang := newDocumentRootAttribute(m, "lang", map[string]string{"name": "lang", "kind": "attribute", "namespace": "##targetNamespace"})
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	root := m.ePackage.GetEFactoryInstance().Create(m.documentRoot)
	root.ESet(title, nil)
	root.ESet(lang, "fr")
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("nil.xml"))
	eResource.GetContents().Add(root)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, options).EncodeResource()
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "no root element")
	assert.Empty(t, buffer.String())
}
