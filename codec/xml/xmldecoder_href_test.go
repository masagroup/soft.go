package xml

import (
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
