// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package binary

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// borrowModel is a library of persons and books, Person.borrowed and Book.borrowers many to many
type borrowModel struct {
	ePackage                            ecore.EPackage
	library, person, book               ecore.EClass
	persons, books, borrowed, borrowers ecore.EReference
}

func newBorrowModel() *borrowModel {
	f := ecore.GetFactory()
	m := &borrowModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("borrow")
	m.ePackage.SetNsURI("http://borrow")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	newClass := func(name string) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		m.ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass, containment bool) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(containment)
		eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.library = newClass("Library")
	m.person = newClass("Person")
	m.book = newClass("Book")
	for _, eClass := range []ecore.EClass{m.person, m.book} {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName("name")
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
	}
	m.persons = newReference(m.library, "persons", m.person, true)
	m.books = newReference(m.library, "books", m.book, true)
	m.borrowed = newReference(m.person, "borrowed", m.book, false)
	m.borrowers = newReference(m.book, "borrowers", m.person, false)
	m.borrowed.SetEOpposite(m.borrowers)
	m.borrowers.SetEOpposite(m.borrowed)
	return m
}

// describe returns the borrowed and borrowers lists of every person and book of library
func (m *borrowModel) describe(library ecore.EObject) string {
	var b strings.Builder
	nameOf := func(o ecore.EObject) any { return o.EGet(o.EClass().GetEStructuralFeatureFromName("name")) }
	for _, pair := range []struct{ owners, list ecore.EReference }{{m.persons, m.borrowed}, {m.books, m.borrowers}} {
		for _, owner := range library.EGet(pair.owners).(ecore.EList).ToArray() {
			o := owner.(ecore.EObject)
			fmt.Fprintf(&b, "%v.%s=[", nameOf(o), pair.list.GetName())
			for _, v := range o.EGet(pair.list).(ecore.EList).ToArray() {
				fmt.Fprintf(&b, "%v ", nameOf(v.(ecore.EObject)))
			}
			b.WriteString("] ")
		}
	}
	return b.String()
}

// both sides of a many-to-many reference keep their order in a binary round trip: the values
// decoded into a list the opposite had partly filled were appended, not inserted at 0 as EMF's
// BinaryResourceImpl does (audit G03)
func TestBinaryDecoder_ManyToManyOrder(t *testing.T) {
	m := newBorrowModel()
	factory := m.ePackage.GetEFactoryInstance()
	library := factory.Create(m.library)
	named := func(eClass ecore.EClass, name string, list ecore.EReference) ecore.EObject {
		o := factory.Create(eClass)
		o.ESet(eClass.GetEStructuralFeatureFromName("name"), name)
		library.EGet(list).(ecore.EList).Add(o)
		return o
	}
	persons := []ecore.EObject{named(m.person, "p0", m.persons), named(m.person, "p1", m.persons), named(m.person, "p2", m.persons)}
	books := []ecore.EObject{named(m.book, "b0", m.books), named(m.book, "b1", m.books), named(m.book, "b2", m.books), named(m.book, "b3", m.books)}
	for i, borrowed := range [][]int{{3, 1, 2}, {2, 3, 0}, {1, 0, 3, 2}} {
		for _, j := range borrowed {
			persons[i].EGet(m.borrowed).(ecore.EList).Add(books[j])
		}
	}
	// the borrowers of b2 and b3 in an order of their own
	books[2].EGet(m.borrowers).(ecore.EList).Move(2, 0)
	books[3].EGet(m.borrowers).(ecore.EList).Move(0, 2)
	before := m.describe(library)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(m.ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///borrow.bin"))
	eResource.GetContents().Add(library)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	decoded := rs.CreateResource(ecore.NewURI("file:///decoded.bin"))
	NewDecoder(decoded, bytes.NewReader(buffer.Bytes()), nil).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	assert.Equal(t, before, m.describe(decoded.GetContents().Get(0).(ecore.EObject)))
}
