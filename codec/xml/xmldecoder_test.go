package xml

import (
	"encoding/xml"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const libraryDocument = `<?xml version="1.0" encoding="ISO-8859-1"?>
<!-- a library -->
<!DOCTYPE library>
<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
    xsi:schemaLocation="http://lib lib.xsd" xsi:noNamespaceSchemaLocation="lib.xsd"
    name="l" best="#//@books.1" favorites="#//@books.1 #//@books.0">
  <books name="b1" author="#//@writers.0"/>
  <books xsi:type="lib:Novel" name="b2"/>
  <writers name="w1" books="#//@books.0"/>
</lib:Library>
`

func TestXMLDecoder_Document(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	decoder := NewDecoder(eResource, strings.NewReader(libraryDocument), nil)
	decoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, "1.0", decoder.GetXMLVersion())
	assert.Equal(t, "ISO-8859-1", decoder.GetEncoding())

	require.Equal(t, 1, eResource.GetContents().Size())
	library := eResource.GetContents().Get(0).(ecore.EObject)
	books := library.EGet(m.books).(ecore.EList)
	writers := library.EGet(m.writers).(ecore.EList)
	require.Equal(t, 2, books.Size())
	require.Equal(t, 1, writers.Size())
	b1 := books.Get(0).(ecore.EObject)
	b2 := books.Get(1).(ecore.EObject)
	w1 := writers.Get(0).(ecore.EObject)
	assert.Equal(t, m.novel, b2.EClass())
	// forward references
	assert.Same(t, b2, library.EGet(m.best))
	assert.Equal(t, []any{b2, b1}, library.EGet(m.favorites).(ecore.EList).ToArray())
	assert.Same(t, w1, b1.EGet(m.author))
	assert.Equal(t, []any{b1}, w1.EGet(m.written).(ecore.EList).ToArray())
}

// the references resolved at the end of the document, the roots attached at the end of the
// document: the same objects
func TestXMLDecoder_DeferredOptions(t *testing.T) {
	m := newLibraryModel()
	expected := decodeResource(t, m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml")), libraryDocument, nil)
	for _, option := range []string{OPTION_DEFERRED_REFERENCE_RESOLUTION, OPTION_DEFERRED_ROOT_ATTACHMENT} {
		eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
		library := decodeResource(t, eResource, libraryDocument, map[string]any{option: true})
		assert.True(t, ecore.Equals(expected, library), option)
	}
}

func TestXMLDecoder_DecodeObject(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eObject, err := NewDecoder(eResource, strings.NewReader(`<lib:Library xmlns:lib="http://lib" name="l"/>`), nil).DecodeObject()
	require.NoError(t, err)
	require.NotNil(t, eObject)
	assert.Equal(t, "l", eObject.EGet(m.name))
	assert.True(t, eResource.GetContents().Empty())

	// the first error is returned
	_, err = NewDecoder(eResource, strings.NewReader(`<lib:Library xmlns:lib="http://lib" unknown="u"><lib:Library`), nil).DecodeObject()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Feature unknown not found")
	assert.True(t, eResource.GetErrors().Empty())
}

// DecodeObject returns the root with OPTION_DEFERRED_ROOT_ATTACHMENT too, and resolves the fragment
// paths of the document in the tree of that root, which is in no resource: with the option it
// returned nil and added the root to the resource, and every reference by fragment path was an
// unresolved reference, so the output of EncodeObject did not decode (audit F11).
func TestXMLDecoder_DecodeObjectReferences(t *testing.T) {
	m := newLibraryModel()
	expected := decodeResource(t, m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml")), libraryDocument, nil)
	for _, options := range []map[string]any{
		nil,
		{OPTION_DEFERRED_ROOT_ATTACHMENT: true},
		{OPTION_DEFERRED_REFERENCE_RESOLUTION: true},
	} {
		eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
		library, err := NewDecoder(eResource, strings.NewReader(libraryDocument), options).DecodeObject()
		require.NoError(t, err, options)
		require.NotNil(t, library, options)
		assert.True(t, eResource.GetContents().Empty(), options)
		assert.Nil(t, library.EResource(), options)
		assert.True(t, ecore.Equals(expected, library), options)
		books := library.EGet(m.books).(ecore.EList)
		assert.Same(t, books.Get(1), library.EGet(m.best), options)
	}

	// the output of EncodeObject of an object in no resource
	library := expected
	ecore.Remove(library)
	var w strings.Builder
	require.NoError(t, NewEncoder(m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml")), &w, nil).EncodeObject(library))
	decoded, err := NewDecoder(m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml")), strings.NewReader(w.String()), nil).DecodeObject()
	require.NoError(t, err)
	assert.True(t, ecore.Equals(library, decoded))
}

func TestXMLDecoder_Errors(t *testing.T) {
	m := newLibraryModel()
	for _, test := range []struct {
		name     string
		document string
		message  string
	}{
		{"malformed", `<lib:Library xmlns:lib="http://lib">`, "XML syntax error on line 1: unexpected EOF"},
		{"unknown package", `<x:Library xmlns:x="http://unknown"/>`, "Package {'x'='http://unknown'} not found"},
		{"unknown class", `<lib:Nope xmlns:lib="http://lib"/>`, "Class {'http://lib':'Nope'} not found"},
		{"abstract class", `<lib:Named xmlns:lib="http://lib"/>`, "Class {'http://lib':'Named'} not found"},
		{"unknown attribute", `<lib:Library xmlns:lib="http://lib" nope="x"/>`, "Feature nope not found"},
		{"unknown element", `<lib:Library xmlns:lib="http://lib"><nope/></lib:Library>`, "Feature nope not found"},
		{"unknown type", `<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><books xsi:type="lib:Nope"/></lib:Library>`, "Class {'http://lib':'Nope'} not found"},
		{"unknown type package", `<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><books xsi:type="x:Book"/></lib:Library>`, "Package {'x'=''} not found"},
		{"unresolved reference", `<lib:Library xmlns:lib="http://lib" best="#//@books.3"/>`, "Unresolved reference '//@books.3'"},
	} {
		eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
		NewDecoder(eResource, strings.NewReader(test.document), nil).DecodeResource()
		assert.Equal(t, test.message, diagnosticError(eResource.GetErrors()), test.name)
	}
}

// The children of a root element of an unknown package are not read as roots: the unknown root is
// reported, and its content skipped as the content of an unknown element (audit F16).
func TestXMLDecoder_UnknownRootChildren(t *testing.T) {
	m := newLibraryModel()
	eResource := decodeWithErrors(t, m, `<x:Root xmlns:x="http://unknown" xmlns:lib="http://lib">
  <lib:Library name="l1"/>
  <lib:Library name="l2"/>
</x:Root>`, nil)
	assert.Equal(t, 0, eResource.GetContents().Size())
	require.False(t, eResource.GetErrors().Empty())
	assert.Equal(t, "Package {'x'='http://unknown'} not found", diagnosticError(eResource.GetErrors()))
}

// The diagnostics give the line and the column of the document where the error is read, not its
// byte offset (audit F12).
func TestXMLDecoder_ErrorPosition(t *testing.T) {
	m := newLibraryModel()
	eResource := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib">
  <books name="b0"/>
  <nope/>
</lib:Library>`, nil)
	require.Equal(t, 1, eResource.GetErrors().Size())
	diagnostic := eResource.GetErrors().Get(0).(ecore.EDiagnostic)
	assert.Equal(t, "Feature nope not found", diagnostic.GetMessage())
	assert.Equal(t, 3, diagnostic.GetLine())
	assert.Equal(t, 10, diagnostic.GetColumn())
}

// the references to objects of another document are proxies: href attributes of elements and
// uris of IDREF attributes, with or without the type of the proxy
func TestXMLDecoder_Proxies(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	library := decodeResource(t, eResource, `<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
    favorites="other.xml#//@books.0 lib:Novel other.xml#//@books.1 #//@books.0" others="">
  <books name="b"/>
  <best href="other.xml#//@books.2"/>
  <any xsi:type="lib:Writer" href="other.xml#//@writers.0"/>
</lib:Library>`, nil)

	proxyURI := func(value any) string {
		eObject := value.(ecore.EObjectInternal)
		require.True(t, eObject.EIsProxy())
		return eObject.EProxyURI().String()
	}
	favorites := library.EGetResolve(m.favorites, false).(ecore.EList)
	require.Equal(t, 3, favorites.Size())
	assert.Equal(t, "file:///other.xml#//@books.0", proxyURI(favorites.Get(0)))
	assert.Equal(t, m.book, favorites.Get(0).(ecore.EObject).EClass())
	assert.Equal(t, "file:///other.xml#//@books.1", proxyURI(favorites.Get(1)))
	assert.Equal(t, m.novel, favorites.Get(1).(ecore.EObject).EClass())
	assert.Same(t, library.EGet(m.books).(ecore.EList).Get(0), favorites.Get(2))
	assert.Equal(t, "file:///other.xml#//@books.2", proxyURI(library.EGetResolve(m.best, false)))
	assert.Equal(t, "file:///other.xml#//@writers.0", proxyURI(library.EGetResolve(m.any, false)))
	assert.Equal(t, m.writer, library.EGetResolve(m.any, false).(ecore.EObject).EClass())
	assert.True(t, library.EGet(m.others).(ecore.EList).Empty())
}

// in a resource without uri, an href is the proxy uri as it is written, not resolved (audit F13)
func TestXMLDecoder_ProxiesWithoutResourceURI(t *testing.T) {
	m := newLibraryModel()
	eResource := ecore.NewEResourceImpl()
	m.newResourceSet().GetResources().Add(eResource)
	library := decodeResource(t, eResource, `<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="l" favorites="other.xml#//@books.0">
  <best href="file:///other.xml#//@books.1"/>
  <any xsi:type="lib:Writer" href="other.xml#//@writers.0"/>
</lib:Library>`, nil)
	for feature, expected := range map[ecore.EStructuralFeature]string{
		m.best: "file:///other.xml#//@books.1",
		m.any:  "other.xml#//@writers.0",
	} {
		eProxy := library.EGetResolve(feature, false).(ecore.EObjectInternal)
		require.True(t, eProxy.EIsProxy(), feature.GetName())
		assert.Equal(t, expected, eProxy.EProxyURI().String())
	}
	favorites := library.EGetResolve(m.favorites, false).(ecore.EList)
	require.Equal(t, 1, favorites.Size())
	favorite := favorites.Get(0).(ecore.EObjectInternal)
	require.True(t, favorite.EIsProxy())
	assert.Equal(t, "other.xml#//@books.0", favorite.EProxyURI().String())
}

// a proxy to an object of the same document is replaced by the object in the list holding it
func TestXMLDecoder_SameDocumentProxy(t *testing.T) {
	m := newLibraryModel()
	for name, document := range map[string]string{
		// the opposite of the book is unset when the proxy is resolved
		"proxy first": `<lib:Library xmlns:lib="http://lib">
  <writers name="w"><books href="#//@books.0"/></writers>
  <books name="b"/>
</lib:Library>`,
		// the book is in the list of the writer, after the proxy
		"book first": `<lib:Library xmlns:lib="http://lib">
  <writers name="w"><books href="#//@books.0"/></writers>
  <books name="b" author="#//@writers.0"/>
</lib:Library>`,
	} {
		eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
		library := decodeResource(t, eResource, document, nil)
		book := library.EGet(m.books).(ecore.EList).Get(0).(ecore.EObject)
		writer := library.EGet(m.writers).(ecore.EList).Get(0).(ecore.EObject)
		assert.Equal(t, []any{book}, writer.EGetResolve(m.written, false).(ecore.EList).ToArray(), name)
		assert.Same(t, writer, book.EGet(m.author), name)
	}
}

// a prefix declared again in a nested element maps to the namespace declared there
func TestXMLDecoder_PrefixRedeclared(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	library := decodeResource(t, eResource, `<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
  <books xmlns:lib="http://lib" xsi:type="lib:Novel" name="b"/>
  <books xmlns:lib="http://lib" xsi:type="lib:Novel" name="c"/>
</lib:Library>`, nil)
	books := library.EGet(m.books).(ecore.EList)
	require.Equal(t, 2, books.Size())
	assert.Equal(t, m.novel, books.Get(1).(ecore.EObject).EClass())
}

// the hooks of a decoder embedding Decoder are called instead of its own
type hookedDecoder struct {
	*Decoder
	attributes int
}

func (d *hookedDecoder) GetXSIType() string {
	return d.Decoder.GetXSIType()
}

func (d *hookedDecoder) HandleAttributes(eObject ecore.EObject) {
	d.attributes++
	d.Decoder.HandleAttributes(eObject)
}

func TestXMLDecoder_Interfaces(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	decoder := &hookedDecoder{Decoder: NewDecoder(eResource, strings.NewReader(libraryDocument), nil)}
	decoder.SetInterfaces(decoder)
	decoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, 4, decoder.attributes)
}

// An element of a feature of abstract type without xsi:type creates no object, and is reported as
// a class not found, as EMF's XMLHandler.createObjectFromFeatureType reports it
// (validateCreateObjectFromFactory): the element and its attributes were dropped silently. An href
// without type name to a reference of abstract type is reported the same way (audit F09).
func TestXMLDecoder_AbstractFeatureType(t *testing.T) {
	m := newLibraryModel()
	items := ecore.GetFactory().CreateEReference()
	items.SetName("items")
	items.SetEType(m.named)
	items.SetContainment(true)
	items.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	m.library.GetEStructuralFeatures().Add(items)

	r := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" name="l"><items name="i0"/><books name="b0"/></lib:Library>`, nil)
	require.Equal(t, 1, r.GetErrors().Size(), diagnosticError(r.GetErrors()))
	assert.Contains(t, r.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "Named")
	library := r.GetContents().Get(0).(ecore.EObject)
	assert.Equal(t, 0, library.EGet(items).(ecore.EList).Size())
	assert.Equal(t, []string{"b0"}, names(m, library.EGet(m.books)))

	// an href attribute and an href element to a reference of abstract type
	for _, document := range []string{
		`<lib:Library xmlns:lib="http://lib" name="l" any="other.xml#//x"/>`,
		`<lib:Library xmlns:lib="http://lib" name="l"><any href="other.xml#//x"/></lib:Library>`,
	} {
		r = decodeWithErrors(t, m, document, nil)
		require.Equal(t, 1, r.GetErrors().Size(), "%s: %s", document, diagnosticError(r.GetErrors()))
		assert.Contains(t, r.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "Named")
		assert.Nil(t, r.GetContents().Get(0).(ecore.EObject).EGet(m.any))
	}
}

func newLongListModel() *longListModel {
	f := ecore.GetFactory()
	m := &longListModel{pkg: f.CreateEPackage()}
	m.pkg.SetName("long")
	m.pkg.SetNsPrefix("long")
	m.pkg.SetNsURI("urn:long")
	root, item := f.CreateEClass(), f.CreateEClass()
	root.SetName("Root")
	item.SetName("Item")
	m.name = f.CreateEAttribute()
	m.name.SetName("name")
	m.name.SetEType(ecore.GetPackage().GetEString())
	item.GetEStructuralFeatures().Add(m.name)
	m.items = f.CreateEReference()
	m.items.SetName("items")
	m.items.SetEType(item)
	m.items.SetContainment(true)
	m.items.SetUpperBound(-1)
	root.GetEStructuralFeatures().Add(m.items)
	m.pkg.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{root, item}))
	return m
}

func longListDocument(n int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<long:Root xmlns:long="urn:long">` + "\n")
	for i := range n {
		fmt.Fprintf(&b, "  <items name=\"item%d\"/>\n", i)
	}
	b.WriteString("</long:Root>\n")
	return b.String()
}

// A long many-valued feature loads every item, in document order.
func TestXMLDecoderLoadsALongListInOrder(t *testing.T) {
	m := newLongListModel()
	items := m.load(t, longListDocument(2000))
	require.Equal(t, 2000, items.Size())
	assert.Equal(t, "item0", items.Get(0).(ecore.EObject).EGet(m.name))
	assert.Equal(t, "item1999", items.Get(1999).(ecore.EObject).EGet(m.name))
}

func newTagListModel() *tagListModel {
	f := ecore.GetFactory()
	m := &tagListModel{pkg: f.CreateEPackage()}
	m.pkg.SetName("tags")
	m.pkg.SetNsPrefix("tags")
	m.pkg.SetNsURI("urn:tags")
	root := f.CreateEClass()
	root.SetName("Root")
	m.tags = f.CreateEAttribute()
	m.tags.SetName("tags")
	m.tags.SetEType(ecore.GetPackage().GetEString())
	m.tags.SetUpperBound(-1)
	root.GetEStructuralFeatures().Add(m.tags)
	m.pkg.GetEClassifiers().Add(root)
	return m
}

func tagListDocument(n int) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<tags:Root xmlns:tags="urn:tags">` + "\n")
	for i := range n {
		fmt.Fprintf(&b, "  <tags>tag%d</tags>\n", i)
	}
	b.WriteString("</tags:Root>\n")
	return b.String()
}

// A long many-valued data type feature loads every value, in document order.
func TestXMLDecoderLoadsALongDataTypeListInOrder(t *testing.T) {
	m := newTagListModel()
	tags := m.load(t, tagListDocument(2000))
	require.Equal(t, 2000, tags.Size())
	assert.Equal(t, "tag0", tags.Get(0))
	assert.Equal(t, "tag1999", tags.Get(1999))
}

// A list written as one XML attribute is split on white space, as EMF reads it, instead of being
// dropped.
func TestXMLDecoderSplitsADataTypeListWrittenAsAnAttribute(t *testing.T) {
	m := newTagListModel()
	tags := m.load(t, `<?xml version="1.0" encoding="UTF-8"?>`+"\n"+`<tags:Root xmlns:tags="urn:tags" tags="alpha  beta`+"\t"+`gamma"/>`)
	require.Equal(t, 3, tags.Size())
	assert.Equal(t, []any{"alpha", "beta", "gamma"}, tags.ToArray())
}

// A data type contained by no package is reported as a load error instead of crashing the decode.
func TestXMLDecoderDataTypeWithNoPackageIsReportedNotDereferenced(t *testing.T) {
	factory := ecore.GetFactory()

	// Deliberately never added to the package's classifiers: this is the whole fixture.
	detached := factory.CreateEDataType()
	detached.SetName("Detached")
	detached.SetInstanceTypeName("string")

	single := factory.CreateEAttribute()
	single.SetName("value")
	single.SetEType(detached)

	many := factory.CreateEAttribute()
	many.SetName("values")
	many.SetEType(detached)
	many.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)

	eClass := factory.CreateEClass()
	eClass.SetName("Root")
	eClass.GetEStructuralFeatures().Add(single)
	eClass.GetEStructuralFeatures().Add(many)

	ePackage := factory.CreateEPackage()
	ePackage.SetName("detachedtype")
	ePackage.SetNsPrefix("d")
	ePackage.SetNsURI("http://masa/test/detachedtype")
	ePackage.GetEClassifiers().Add(eClass)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := eResourceSet.CreateResource(ecore.NewURI("detachedtype.xml"))
	require.NotNil(t, eResource)

	document := `<?xml version="1.0" encoding="UTF-8"?>
<d:Root xmlns:d="http://masa/test/detachedtype" value="7" values="1 2 3"/>`
	require.NotPanics(t, func() {
		eResource.LoadWithReader(strings.NewReader(document), nil)
	})

	errors := eResource.GetErrors()
	require.False(t, errors.Empty(), "a metamodel the decoder cannot use has to be reported")
	reported := ""
	for it := errors.Iterator(); it.HasNext(); {
		reported += it.Next().(ecore.EDiagnostic).GetMessage() + "\n"
	}
	assert.Contains(t, reported, "Detached", "the diagnostic names the type")
	assert.Contains(t, reported, "value", "and the feature that led to it")
}

// a root element of simple type is a value of the document root, which is kept when the document
// root is suppressed: the decoder dereferenced a nil object (audit F07)
func TestXMLDecoder_SuppressedDocumentRootOfSimpleType(t *testing.T) {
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

	document := `<lib:title xmlns:lib="http://lib">hello</lib:title>`
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData(), OPTION_SUPPRESS_DOCUMENT_ROOT: true}
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("title.xml"))
	var root ecore.EObject
	require.NotPanics(t, func() { root = decodeResource(t, eResource, document, options) })
	require.Same(t, m.documentRoot, root.EClass())
	assert.Equal(t, "hello", root.EGet(title))
}

// a many-valued reference whose list mixes targets before and after the object keeps its order:
// the forward references were appended at the end of the list (audit F03)
func TestXMLDecoder_ForwardReferencesKeepTheirPosition(t *testing.T) {
	m := newLibraryModel()
	related := ecore.GetFactory().CreateEReference()
	related.SetName("related")
	related.SetEType(m.book)
	related.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	m.book.GetEStructuralFeatures().Add(related)
	document := `<lib:Library xmlns:lib="http://lib" name="l">
  <books name="b0"/>
  <books name="b1" related="//@books.3 //@books.0 //@books.2 //@books.4"/>
  <books name="b2"/>
  <books name="b3"/>
  <books name="b4"/>
</lib:Library>`
	for _, options := range []map[string]any{nil, {OPTION_DEFERRED_REFERENCE_RESOLUTION: true}} {
		r := decodeWithErrors(t, m, document, options)
		require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
		library := r.GetContents().Get(0).(ecore.EObject)
		b1 := library.EGet(m.books).(ecore.EList).Get(1).(ecore.EObject)
		assert.Equal(t, []string{"b3", "b0", "b2", "b4"}, names(m, b1.EGet(related)), options)
	}
}

// An href that is not a uri is reported, and the object created for it is not kept: it stayed in the
// reference as an ordinary empty object of the feature type, not a proxy and contained nowhere, and
// nothing was reported (audit F18).
func TestXMLDecoder_InvalidHref(t *testing.T) {
	m := newLibraryModel()
	const bad = "http://[bad/x.xml#a"
	for _, document := range []string{
		`<lib:Library xmlns:lib="http://lib" name="l"><best href="` + bad + `"/></lib:Library>`,
		`<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="l"><best xsi:type="lib:Novel" href="` + bad + `"/></lib:Library>`,
		`<lib:Library xmlns:lib="http://lib" name="l" best="` + bad + `"/>`,
		`<lib:Library xmlns:lib="http://lib" name="l" best="lib:Novel ` + bad + `"/>`,
	} {
		r := decodeWithErrors(t, m, document, nil)
		require.Equal(t, 1, r.GetErrors().Size(), "%s: %s", document, diagnosticError(r.GetErrors()))
		assert.Contains(t, r.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), bad, document)
		library := r.GetContents().Get(0).(ecore.EObject)
		assert.Nil(t, library.EGet(m.best), document)
	}

	// in a list, the valid hrefs are kept
	r := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" name="l" favorites="other.xml#//@books.0 `+bad+` other.xml#//@books.1"/>`, nil)
	require.Equal(t, 1, r.GetErrors().Size(), diagnosticError(r.GetErrors()))
	favorites := r.GetContents().Get(0).(ecore.EObject).EGet(m.favorites).(ecore.EList)
	require.Equal(t, 2, favorites.Size())
	for i, fragment := range []string{"//@books.0", "//@books.1"} {
		proxy := favorites.Get(i).(ecore.EObjectInternal)
		require.True(t, proxy.EIsProxy())
		assert.Equal(t, "file:///other.xml#"+fragment, proxy.EProxyURI().String())
	}
}

// An xsi:nil element of an object feature, as the encoder writes an unsettable feature set to nil,
// creates no object, and the elements after it are read in the object holding it: it took that
// object off the stack of the decoder, so the next element was read in its parent, and an element
// of a concrete type created an object and read "nil" as one of its features.
func TestXMLDecoder_NilElement(t *testing.T) {
	m := newLibraryModel()
	document := `<?xml version="1.0" encoding="UTF-8"?>
<lib:Library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:lib="http://lib" name="l" favorites="//@books.0">
  <books name="b"/>
  <optional xsi:nil="true"/>
  <maybe xsi:nil="true"/>
  <books name="c"/>
</lib:Library>
`
	decoded := m.newResourceSet().CreateResource(ecore.NewURI("file:///decoded.xml"))
	NewDecoder(decoded, strings.NewReader(document), nil).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), "errors: %v", decoded.GetErrors().ToArray())
	require.Equal(t, 1, decoded.GetContents().Size())
	library := decoded.GetContents().Get(0).(ecore.EObject)
	assert.Nil(t, library.EGet(m.optional), "no object created for an xsi:nil containment")
	assert.Nil(t, library.EGet(m.maybe), "no object created for an xsi:nil reference")
	books := library.EGet(m.books).(ecore.EList)
	require.Equal(t, 2, books.Size(), "the element after the xsi:nil ones is read in the library")
	assert.Equal(t, "c", books.Get(1).(ecore.EObject).EGet(m.name))
	favorites := library.EGet(m.favorites).(ecore.EList)
	require.Equal(t, 1, favorites.Size())
	assert.Same(t, books.Get(0), favorites.Get(0))
}

// An xsi:nil element of a data type feature sets it to nil, or adds nil to a list, as EMF's
// XMLHandler reads no text for it: the value was created from the empty text. xsi:nil="false" is
// not a feature: it was reported as "Feature nil not found" (audit F08).
func TestXMLDecoder_NilDataTypeElement(t *testing.T) {
	m := newLibraryModel()
	// an unsettable attribute of a data type without default value keeps nil as a value
	opaque := ecore.GetFactory().CreateEDataType()
	opaque.SetName("Opaque")
	m.ePackage.GetEClassifiers().Add(opaque)
	note := ecore.GetFactory().CreateEAttribute()
	note.SetName("note")
	note.SetEType(opaque)
	note.SetUnsettable(true)
	m.library.GetEStructuralFeatures().Add(note)

	r := decodeWithErrors(t, m, `<lib:Library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:lib="http://lib" name="l">
  <nick xsi:nil="true"/>
  <note xsi:nil="1"/>
  <tags>a</tags>
  <tags xsi:nil="true"/>
  <optional xsi:nil="false" name="w"/>
</lib:Library>`, nil)
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	library := r.GetContents().Get(0).(ecore.EObject)
	// nil set to an EString, whose Go default value is "", unsets it: it was set to "" from the text
	assert.False(t, library.EIsSet(m.nick))
	assert.True(t, library.EIsSet(note))
	assert.Nil(t, library.EGet(note))
	assert.Equal(t, []any{"a", nil}, library.EGet(m.tags).(ecore.EList).ToArray())
	optional, _ := library.EGet(m.optional).(ecore.EObject)
	require.NotNil(t, optional)
	assert.Equal(t, "w", optional.EGet(m.name))
}

// sibling elements declaring namespaces reuse the slots of the namespaces of their previous sibling
func TestXMLDecoder_SiblingNamespaces(t *testing.T) {
	r := ecore.NewEResourceImpl()
	r.SetURI(ecore.NewURI("file:///a.xml"))
	require.NotPanics(t, func() {
		NewDecoder(r, strings.NewReader(`<a:x xmlns:a="u"><a:y xmlns:b="v"/><a:z xmlns:c="w"/></a:x>`), nil).DecodeResource()
	})
}

// an invalid literal is reported as a diagnostic, the other values are decoded
func TestXMLDecoder_InvalidLiteral(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	ePackage.SetNsURI("http://p")
	ePackage.SetNsPrefix("p")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eInt := f.CreateEDataType()
	eInt.SetName("Int")
	eInt.SetInstanceTypeName("int")
	ePackage.GetEClassifiers().Add(eInt)
	eClass := f.CreateEClass()
	eClass.SetName("C")
	ePackage.GetEClassifiers().Add(eClass)
	count := f.CreateEAttribute()
	count.SetName("count")
	count.SetEType(eInt)
	eClass.GetEStructuralFeatures().Add(count)
	name := f.CreateEAttribute()
	name.SetName("name")
	name.SetEType(ecore.GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	r := rs.CreateResource(ecore.NewURI("file:///c.xml"))
	require.NotPanics(t, func() {
		NewDecoder(r, strings.NewReader(`<p:C xmlns:p="http://p" count="12x" name="n"/>`), nil).DecodeResource()
	})
	require.Equal(t, 1, r.GetErrors().Size())
	illegal, isIllegal := r.GetErrors().Get(0).(*IllegalValueDiagnostic)
	require.True(t, isIllegal, "a refused value is told from the other diagnostics: %T", r.GetErrors().Get(0))
	assert.Equal(t, count, illegal.Feature)
	assert.Equal(t, eInt, illegal.DataType)
	assert.Equal(t, "12x", illegal.Value)
	assert.Equal(t, "file:///c.xml", illegal.GetLocation())
	require.Equal(t, 1, r.GetContents().Size())
	eObject := r.GetContents().Get(0).(ecore.EObject)
	assert.False(t, eObject.EIsSet(count))
	assert.Equal(t, "n", eObject.EGet(name))
}

// each refused token of a list written as one attribute is reported, the accepted ones are kept
func TestXMLDecoder_InvalidLiteralInAList(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	ePackage.SetNsURI("http://p")
	ePackage.SetNsPrefix("p")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eInt := f.CreateEDataType()
	eInt.SetName("Int")
	eInt.SetInstanceTypeName("int")
	ePackage.GetEClassifiers().Add(eInt)
	eClass := f.CreateEClass()
	eClass.SetName("C")
	ePackage.GetEClassifiers().Add(eClass)
	counts := f.CreateEAttribute()
	counts.SetName("counts")
	counts.SetEType(eInt)
	counts.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(counts)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	r := rs.CreateResource(ecore.NewURI("file:///c.xml"))
	require.NotPanics(t, func() {
		NewDecoder(r, strings.NewReader(`<p:C xmlns:p="http://p" counts="1 x 3 y"/>`), nil).DecodeResource()
	})
	var refused []string
	for it := r.GetErrors().Iterator(); it.HasNext(); {
		illegal, isIllegal := it.Next().(*IllegalValueDiagnostic)
		require.True(t, isIllegal)
		assert.Equal(t, counts, illegal.Feature)
		refused = append(refused, illegal.Value)
	}
	assert.Equal(t, []string{"x", "y"}, refused)
	eObject := r.GetContents().Get(0).(ecore.EObject)
	assert.Equal(t, []any{1, 3}, eObject.EGet(counts).(ecore.EList).ToArray())
}

// an encoded href whose type has an unknown prefix is reported, and does not pop the object
// holding the attribute: on the root element, it panicked
func TestXMLDecoder_UnknownPrefixInHref(t *testing.T) {
	m := newLibraryModel()
	r := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" name="l" any="unk:T other.xml#//x"/>`, nil)
	assert.False(t, r.GetErrors().Empty())
	require.Equal(t, 1, r.GetContents().Size())

	r = decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" name="l">
  <books name="b0" author="unk:T other.xml#//x"/>
  <books name="b1"/>
  <writers name="w"/>
</lib:Library>`, nil)
	assert.False(t, r.GetErrors().Empty())
	require.Equal(t, 1, r.GetContents().Size())
	library := r.GetContents().Get(0).(ecore.EObject)
	assert.Equal(t, []string{"b0", "b1"}, names(m, library.EGet(m.books)))
	assert.Equal(t, []string{"w"}, names(m, library.EGet(m.writers)))
}

// an element whose xsi:type has an unknown prefix is reported and skipped: the siblings after it
// are read in their place
func TestXMLDecoder_UnknownXsiTypeKeepsSiblings(t *testing.T) {
	m := newLibraryModel()
	r := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="l">
  <books name="b0"/>
  <books xsi:type="unk:Novel" name="b1"/>
  <books name="b2"/>
  <writers name="w"/>
</lib:Library>`, nil)
	require.Equal(t, 1, r.GetErrors().Size(), diagnosticError(r.GetErrors()))
	assert.Contains(t, r.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "unk")
	require.Equal(t, 1, r.GetContents().Size())
	library := r.GetContents().Get(0).(ecore.EObject)
	assert.Equal(t, []string{"b0", "b2"}, names(m, library.EGet(m.books)))
	assert.Equal(t, []string{"w"}, names(m, library.EGet(m.writers)))
}

// manyToMany adds to m the many-valued references Book.readers and Writer.read, opposite of each
// other
func manyToMany(m *libraryModel) (readers, read ecore.EReference) {
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass) ecore.EReference {
		eReference := ecore.GetFactory().CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	readers = newReference(m.book, "readers", m.writer)
	read = newReference(m.writer, "read", m.book)
	readers.SetEOpposite(read)
	read.SetEOpposite(readers)
	return readers, read
}

// both sides of a many-to-many reference keep their order, with every reference resolved at the
// end of the document too: with OPTION_DEFERRED_REFERENCE_RESOLUTION, the output of the encoder
// panicked
func TestXMLDecoder_ManyToMany(t *testing.T) {
	m := newLibraryModel()
	readers, read := manyToMany(m)
	library := m.create(m.library, "l")
	var books, writers []ecore.EObject
	for i := range 3 {
		books = append(books, m.create(m.book, fmt.Sprintf("b%d", i)))
		writers = append(writers, m.create(m.writer, fmt.Sprintf("w%d", i)))
	}
	library.EGet(m.books).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{books[0], books[1], books[2]}))
	library.EGet(m.writers).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{writers[0], writers[1], writers[2]}))
	books[0].EGet(readers).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{writers[2], writers[0]}))
	books[1].EGet(readers).(ecore.EList).Add(writers[0])
	books[2].EGet(readers).(ecore.EList).Add(writers[0])
	// w0.read is b0 b1 b2 now: reorder it, so that it is not the order of the books
	writers[0].EGet(read).(ecore.EList).Move(0, 2)
	require.Equal(t, []string{"b1", "b2", "b0"}, names(m, writers[0].EGet(read)))

	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///library.xml"))
	eResource.GetContents().Add(library)
	document := encodeResource(t, eResource, nil)

	for name, options := range map[string]map[string]any{
		"default":  nil,
		"deferred": {OPTION_DEFERRED_REFERENCE_RESOLUTION: true},
	} {
		t.Run(name, func(t *testing.T) {
			r := decodeWithErrors(t, m, document, options)
			require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
			decoded := r.GetContents().Get(0).(ecore.EObject)
			b := decoded.EGet(m.books).(ecore.EList)
			w := decoded.EGet(m.writers).(ecore.EList)
			assert.Equal(t, []string{"w2", "w0"}, names(m, b.Get(0).(ecore.EObject).EGet(readers)))
			assert.Equal(t, []string{"b1", "b2", "b0"}, names(m, w.Get(0).(ecore.EObject).EGet(read)))
			assert.Equal(t, []string{"b0"}, names(m, w.Get(2).(ecore.EObject).EGet(read)))
		})
	}
}

// a document naming one side of a many-to-many reference only is read: the other side is filled
// by the opposite
func TestXMLDecoder_ManyToManyOneSide(t *testing.T) {
	m := newLibraryModel()
	readers, read := manyToMany(m)
	for name, options := range map[string]map[string]any{
		"default":  nil,
		"deferred": {OPTION_DEFERRED_REFERENCE_RESOLUTION: true},
	} {
		t.Run(name, func(t *testing.T) {
			r := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" name="l">
  <books name="b0" readers="//@writers.1 //@writers.0"/>
  <writers name="w0"/>
  <writers name="w1"/>
</lib:Library>`, options)
			require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
			decoded := r.GetContents().Get(0).(ecore.EObject)
			b0 := decoded.EGet(m.books).(ecore.EList).Get(0).(ecore.EObject)
			w0 := decoded.EGet(m.writers).(ecore.EList).Get(0).(ecore.EObject)
			assert.Equal(t, []string{"w1", "w0"}, names(m, b0.EGet(readers)))
			assert.Equal(t, []string{"b0"}, names(m, w0.EGet(read)))
		})
	}
}

// a side naming more objects than the list holds is reported, instead of a panic
func TestXMLDecoder_ManyToManyInvalidPosition(t *testing.T) {
	m := newLibraryModel()
	manyToMany(m)
	r := decodeWithErrors(t, m, `<lib:Library xmlns:lib="http://lib" name="l">
  <books name="b0" readers="//@writers.0 //@writers.0 //@writers.0"/>
  <writers name="w0" read="//@books.0"/>
</lib:Library>`, nil)
	require.False(t, r.GetErrors().Empty())
	assert.Contains(t, r.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "Invalid position")
	require.Equal(t, 1, r.GetContents().Size())
}

// An unknown element, nested content included, must not cost the known siblings after it.
func TestXMLDecoderUnknownElementKeepsLaterSiblings(t *testing.T) {
	factory := ecore.GetFactory()
	pkg := factory.CreateEPackage()
	pkg.SetName("lenient")
	pkg.SetNsPrefix("lenient")
	pkg.SetNsURI("urn:lenient")
	rootClass, itemClass := factory.CreateEClass(), factory.CreateEClass()
	rootClass.SetName("Root")
	itemClass.SetName("Item")
	name := factory.CreateEAttribute()
	name.SetName("name")
	name.SetEType(ecore.GetPackage().GetEString())
	itemClass.GetEStructuralFeatures().Add(name)
	items := factory.CreateEReference()
	items.SetName("items")
	items.SetEType(itemClass)
	items.SetContainment(true)
	items.SetUpperBound(-1)
	rootClass.GetEStructuralFeatures().Add(items)
	pkg.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{rootClass, itemClass}))

	document := `<?xml version="1.0" encoding="UTF-8"?>
<lenient:Root xmlns:lenient="urn:lenient">
  <items name="first"/>
  <unknown><nested><deeper/></nested></unknown>
  <items name="second"/>
</lenient:Root>`
	processor := NewProcessor(ProcessorPackages([]ecore.EPackage{pkg}))
	resource := processor.GetResourceSet().CreateResource(ecore.NewURI("lenient.xml"))
	resource.LoadWithReader(strings.NewReader(document), nil)

	require.Equal(t, 1, resource.GetContents().Size())
	root := resource.GetContents().Get(0).(ecore.EObject)
	list := root.EGet(items).(ecore.EList)
	require.Equal(t, 2, list.Size(), "the item after the unknown element was dropped")
	assert.Equal(t, "second", list.Get(1).(ecore.EObject).EGet(name))
	assert.False(t, resource.GetErrors().Empty(), "the unknown element is still reported")
}

// A document written before the XSD forms, with the Go forms +Inf and -Inf, is still read.
func TestXMLDecoder_GoSpecialFloats(t *testing.T) {
	m := newFloatModel()
	document := `<?xml version="1.0" encoding="UTF-8"?>
<floats:Sample xmlns:floats="http://floats" d1="+Inf" d2="-Inf" d3="NaN"/>`
	decoded := decodeResource(t, m.newResource(), document, nil)
	assert.True(t, math.IsInf(decoded.EGet(m.d1).(float64), 1))
	assert.True(t, math.IsInf(decoded.EGet(m.d2).(float64), -1))
	assert.True(t, math.IsNaN(decoded.EGet(m.d3).(float64)))
}

// the decoder without extended metadata, an attribute declared as not a feature
func TestXMLDecoder_NotFeatures(t *testing.T) {
	m := newLibraryModel()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("library.xml"))
	decoder := NewDecoder(eResource, strings.NewReader(`<lib:Library xmlns:lib="http://lib" version="2" name="l"/>`), nil)
	decoder.SetExtendedMetaData(nil)
	decoder.AddNotFeatures(xml.Name{Local: "version"})
	decoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, "l", eResource.GetContents().Get(0).(ecore.EObject).EGet(m.name))
}

// A document without namespace keeps its xsi:noNamespaceSchemaLocation, recorded in its document
// root under "", and is written back without namespace.
func TestXMLDocumentRootNoNamespaceSchemaLocation(t *testing.T) {
	m, rs := newUnqualifiedDocumentRootModel()
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	document := `<?xml version="1.0" encoding="UTF-8"?>
<library xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:noNamespaceSchemaLocation="schemas/1.0/lib.xsd" name="l">
  <books name="b"/>
</library>
`
	eResource := rs.CreateResource(ecore.NewURI("library.xml"))
	root := decodeResource(t, eResource, document, options)
	assert.Equal(t, "schemas/1.0/lib.xsd", root.EGet(m.schemaLocation).(ecore.EMap).GetValue(""))
	assert.Equal(t, document, encodeResource(t, eResource, options))
}

// A document of a package that is not qualified, and that names no schema without namespace, keeps
// its namespace: the package is written qualified, as before.
func TestXMLDocumentRootUnqualifiedNamespaced(t *testing.T) {
	_, rs := newUnqualifiedDocumentRootModel()
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	document := `<?xml version="1.0" encoding="UTF-8"?>
<lib:library xmlns:lib="http://lib" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xsi:schemaLocation="http://lib schemas/1.0/lib.xsd" name="l"/>
`
	eResource := rs.CreateResource(ecore.NewURI("library.xml"))
	decodeResource(t, eResource, document, options)
	assert.Equal(t, document, encodeResource(t, eResource, options))
}
