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
	"fmt"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// decodeWithErrors decodes document in a new resource of m and returns it, whatever its errors
func decodeWithErrors(t *testing.T, m *libraryModel, document string, options map[string]any) ecore.EResource {
	t.Helper()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///decoded.xml"))
	require.NotPanics(t, func() {
		NewDecoder(eResource, strings.NewReader(document), options).DecodeResource()
	})
	return eResource
}

// names returns the names of the objects of a list of the library model
func names(m *libraryModel, value any) []string {
	result := []string{}
	for _, eObject := range value.(ecore.EList).ToArray() {
		result = append(result, fmt.Sprint(eObject.(ecore.EObject).EGet(m.name)))
	}
	return result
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
