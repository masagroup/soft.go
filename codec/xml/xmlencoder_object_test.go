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
