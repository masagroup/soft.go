package xml

import (
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
