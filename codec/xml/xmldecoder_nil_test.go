package xml

import (
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
