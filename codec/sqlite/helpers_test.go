// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package sqlite

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/codec/xmi"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func diagnosticError(errors ecore.EList) string {
	if errors.Empty() {
		return ""
	} else {
		return errors.Get(0).(ecore.EDiagnostic).GetMessage()
	}
}

func loadPackage(packageFileName string) ecore.EPackage {
	xmiProcessor := xmi.NewProcessor()
	eResource := xmiProcessor.Load(ecore.NewURI("testdata/" + packageFileName))
	if eResource.IsLoaded() && eResource.GetContents().Size() > 0 {
		ePackage, _ := eResource.GetContents().Get(0).(ecore.EPackage)
		return ePackage
	} else {
		return nil
	}
}

type NoWriter struct {
}

func (nw *NoWriter) Write(p []byte) (n int, err error) {
	return len(p), nil
}

func (nw *NoWriter) Sync() error {
	return nil
}

// hostileModel is a package with a node containing nodes, an abstract class and a holder of
// references to objects of other resources
type hostileModel struct {
	ePackage ecore.EPackage
	node     ecore.EClass
	children ecore.EReference
	holder   ecore.EClass
	abstract ecore.EReference // typed by the abstract class
	concrete ecore.EReference // typed by its concrete sub class
	impl     ecore.EClass
}

func (m *hostileModel) resourceSet() ecore.EResourceSet {
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(m.ePackage)
	return rs
}

// encode returns the database of a resource holding a reference to an object of another resource
func (m *hostileModel) encodeHolder(t *testing.T, reference ecore.EReference) []byte {
	rs := m.resourceSet()
	other := rs.CreateResource(ecore.NewURI("file:///other.sqlite"))
	target := m.ePackage.GetEFactoryInstance().Create(m.impl)
	other.GetContents().Add(target)
	r := rs.CreateResource(ecore.NewURI("file:///holder.sqlite"))
	holder := m.ePackage.GetEFactoryInstance().Create(m.holder)
	r.GetContents().Add(holder)
	holder.ESet(reference, target)
	return encodeResource(t, r)
}

func encodeResource(t *testing.T, r ecore.EResource) []byte {
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, r, nil).EncodeResource()
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	return buffer.Bytes()
}

// orderModel is a library of writers, persons and books: Writer.books is the opposite of the
// single Book.author, Person.borrowed and Book.borrowers are many to many
type orderModel struct {
	ePackage                                 ecore.EPackage
	library, writer, person, book            ecore.EClass
	writers, persons, books                  ecore.EReference
	writerBooks, author, borrowed, borrowers ecore.EReference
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

// itemsModel is a dynamic model: a Root holds Items in a containment list, an Item has a name.
type itemsModel struct {
	ePackage  ecore.EPackage
	rootClass ecore.EClass
	itemClass ecore.EClass
	items     ecore.EReference
	name      ecore.EAttribute
}

// newResource returns a resource of a root holding n items.
func (m *itemsModel) newResource(n int) ecore.EResource {
	factory := m.ePackage.GetEFactoryInstance()
	root := factory.Create(m.rootClass)
	items := root.EGet(m.items).(ecore.EList)
	for i := range n {
		item := factory.Create(m.itemClass)
		item.ESet(m.name, fmt.Sprintf("item %d", i))
		items.Add(item)
	}
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(ecore.NewURI("file:///items.sqlite"))
	eResource.GetContents().Add(root)
	return eResource
}

// storeSQLEObjectImpl is a store object with an sql id of its own, not caching its values
type storeSQLEObjectImpl struct {
	ecore.EStoreEObjectImpl
	sqlID int64
}

func (o *storeSQLEObjectImpl) SetSQLID(sqlID int64) {
	o.sqlID = sqlID
}

func (o *storeSQLEObjectImpl) GetSQLID() int64 {
	return o.sqlID
}

// newWriterTestStore creates a store on a copy of testdata/library.store.sqlite,
// with the Lendable class and its copies feature
func newWriterTestStore(t *testing.T, options map[string]any) (s *Store, dbPath string, eClass ecore.EClass, eFeature ecore.EStructuralFeature) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	eClass, _ = ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature = eClass.GetEStructuralFeatureFromName("copies")
	require.NotNil(t, eFeature)

	dbPath = filepath.Join(t.TempDir(), "library.store.sqlite")
	require.NoError(t, copyFile("testdata/library.store.sqlite", dbPath))

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, options)
	require.NoError(t, err)
	require.NotNil(t, s)
	return
}

func countCopies(t *testing.T, dbPath string, lendableID int64) int {
	copies, err := committedCopies(dbPath, lendableID)
	require.NoError(t, err)
	return copies
}

// committedCopies reads the copies of a lendable committed in the database file, from any goroutine
func committedCopies(dbPath string, lendableID int64) (int, error) {
	conn, err := sqlite.OpenConn(dbPath, sqlite.OpenReadOnly)
	if err != nil {
		return -1, err
	}
	defer conn.Close()
	copies := -1
	err = sqlitex.ExecuteTransient(conn, "SELECT copies FROM Lendable WHERE lendableID=?", &sqlitex.ExecOptions{
		Args: []any{lendableID},
		ResultFunc: func(stmt *sqlite.Stmt) error {
			copies = stmt.ColumnInt(0)
			return nil
		},
	})
	return copies, err
}
