// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package library

import (
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Book inherits Lendable, which declares borrowers, from its second super type: the ID of
// borrowers in Book is not its ID in Lendable, and both ends of borrowed / borrowers agree
func TestOpposite_InheritedFromSecondSuperType(t *testing.T) {
	require.NotEqual(t, LENDABLE__BORROWERS, BOOK__BORROWERS)
	f := GetFactory()
	borrower := f.CreateBorrower()
	book := f.CreateBook()

	borrower.GetBorrowed().Add(book)
	assert.True(t, book.GetBorrowers().Contains(borrower))
	borrower.GetBorrowed().Remove(book)
	assert.False(t, book.GetBorrowers().Contains(borrower))

	// the other direction
	book.GetBorrowers().Add(borrower)
	assert.True(t, borrower.GetBorrowed().Contains(book))
	book.GetBorrowers().Remove(borrower)
	assert.False(t, borrower.GetBorrowed().Contains(book))
}

// extendedBook extends the generated Book as a generated sub class or an _ext class does: the object
// is the outer struct
type extendedBook struct {
	bookImpl
}

func newExtendedBook() *extendedBook {
	b := new(extendedBook)
	b.SetInterfaces(b)
	b.Initialize()
	return b
}

type notifierAdapter struct {
	ecore.AbstractEAdapter
	notifiers []ecore.ENotifier
}

func (a *notifierAdapter) NotifyChanged(n ecore.ENotification) {
	a.notifiers = append(a.notifiers, n.GetNotifier())
}

// the setter of an embedded generated class gives the object, not the embedded struct, to the
// other end and to the notifications
func TestOpposite_EmbeddedImplementation(t *testing.T) {
	f := GetFactory()
	w1 := f.CreateWriter()
	w2 := f.CreateWriter()
	book := newExtendedBook()
	book.SetAuthor(w1)
	book.SetAuthor(w2)
	assert.False(t, w1.GetBooks().Contains(book))
	assert.True(t, w2.GetBooks().Contains(book))

	// RESOLVE of a proxy author
	rs := ecore.NewEResourceSetImpl()
	r := rs.CreateResource(ecore.NewURI("memory://library/writers.xml"))
	r.GetContents().Add(w1)
	r.GetContents().Add(book)
	proxy := f.CreateWriter()
	proxy.(ecore.EObjectInternal).ESetProxyURI(ecore.NewURI("memory://library/writers.xml#/0"))
	book.author = proxy
	adapter := &notifierAdapter{}
	book.EAdapters().Add(adapter)
	assert.Equal(t, w1, book.GetAuthor())
	require.Len(t, adapter.notifiers, 1)
	assert.Equal(t, ecore.ENotifier(book), adapter.notifiers[0])
}
