package sqlite

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
)

// orderModel is a library of writers, persons and books: Writer.books is the opposite of the
// single Book.author, Person.borrowed and Book.borrowers are many to many
type orderModel struct {
	ePackage                                 ecore.EPackage
	library, writer, person, book            ecore.EClass
	writers, persons, books                  ecore.EReference
	writerBooks, author, borrowed, borrowers ecore.EReference
}

func newOrderModel() *orderModel {
	f := ecore.GetFactory()
	m := &orderModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("order")
	m.ePackage.SetNsURI("http://order")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	newClass := func(name string) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		m.ePackage.GetEClassifiers().Add(eClass)
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName("name")
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
		return eClass
	}
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass, containment bool, upperBound int) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(containment)
		eReference.SetUpperBound(upperBound)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.library = newClass("Library")
	m.writer = newClass("Writer")
	m.person = newClass("Person")
	m.book = newClass("Book")
	m.writers = newReference(m.library, "writers", m.writer, true, ecore.UNBOUNDED_MULTIPLICITY)
	m.persons = newReference(m.library, "persons", m.person, true, ecore.UNBOUNDED_MULTIPLICITY)
	m.books = newReference(m.library, "books", m.book, true, ecore.UNBOUNDED_MULTIPLICITY)
	m.writerBooks = newReference(m.writer, "books", m.book, false, ecore.UNBOUNDED_MULTIPLICITY)
	m.author = newReference(m.book, "author", m.writer, false, 1)
	m.writerBooks.SetEOpposite(m.author)
	m.author.SetEOpposite(m.writerBooks)
	m.borrowed = newReference(m.person, "borrowed", m.book, false, ecore.UNBOUNDED_MULTIPLICITY)
	m.borrowers = newReference(m.book, "borrowers", m.person, false, ecore.UNBOUNDED_MULTIPLICITY)
	m.borrowed.SetEOpposite(m.borrowers)
	m.borrowers.SetEOpposite(m.borrowed)
	return m
}

// describe returns the many lists with an opposite of every writer, person and book of library
func (m *orderModel) describe(library ecore.EObject) string {
	var b strings.Builder
	nameOf := func(o ecore.EObject) any { return o.EGet(o.EClass().GetEStructuralFeatureFromName("name")) }
	for _, pair := range []struct{ owners, list ecore.EReference }{{m.writers, m.writerBooks}, {m.persons, m.borrowed}, {m.books, m.borrowers}} {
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

// the many lists with an opposite keep their stored order, at every decode: the classes were set
// in the order of a map, and the inverse of the other side, set first, filled the list in its own
// order that the stored values did not change (audit H06)
func TestSQLDecoder_OppositeOrder(t *testing.T) {
	m := newOrderModel()
	factory := m.ePackage.GetEFactoryInstance()
	library := factory.Create(m.library)
	named := func(eClass ecore.EClass, name string, list ecore.EReference) ecore.EObject {
		o := factory.Create(eClass)
		o.ESet(eClass.GetEStructuralFeatureFromName("name"), name)
		library.EGet(list).(ecore.EList).Add(o)
		return o
	}
	writers := []ecore.EObject{named(m.writer, "w0", m.writers), named(m.writer, "w1", m.writers)}
	persons := []ecore.EObject{named(m.person, "p0", m.persons), named(m.person, "p1", m.persons), named(m.person, "p2", m.persons)}
	books := []ecore.EObject{}
	for i := range 5 {
		books = append(books, named(m.book, fmt.Sprintf("b%d", i), m.books))
	}
	// the books of the writers in an order that is not the order of the books
	for i, written := range [][]int{{3, 1, 0}, {4, 2}} {
		for _, j := range written {
			writers[i].EGet(m.writerBooks).(ecore.EList).Add(books[j])
		}
	}
	for i, borrowed := range [][]int{{3, 1, 2}, {2, 3, 0}, {1, 0, 3, 2, 4}} {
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
	eResource := rs.CreateResource(ecore.NewURI("file:///order.sqlite"))
	eResource.GetContents().Add(library)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	for i := range 20 {
		decoded := rs.CreateResource(ecore.NewURI(fmt.Sprintf("file:///decoded%d.sqlite", i)))
		NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
		require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
		require.Equal(t, before, m.describe(decoded.GetContents().Get(0).(ecore.EObject)), "decode %d", i)
	}
}
