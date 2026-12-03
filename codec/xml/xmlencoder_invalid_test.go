// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package xml

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
