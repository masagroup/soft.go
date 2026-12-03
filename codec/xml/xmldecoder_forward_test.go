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
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
