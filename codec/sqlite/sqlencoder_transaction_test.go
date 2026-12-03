// *****************************************************************************
// Copyright(c) 2026 MASA Group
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
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

// itemsModel is a dynamic model: a Root holds Items in a containment list, an Item has a name.
type itemsModel struct {
	ePackage  ecore.EPackage
	rootClass ecore.EClass
	itemClass ecore.EClass
	items     ecore.EReference
	name      ecore.EAttribute
}

func newItemsModel() *itemsModel {
	f := ecore.GetFactory()
	m := &itemsModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("items")
	m.ePackage.SetNsPrefix("items")
	m.ePackage.SetNsURI("http://items")
	m.itemClass = f.CreateEClass()
	m.itemClass.SetName("Item")
	m.name = f.CreateEAttribute()
	m.name.SetName("name")
	m.name.SetEType(ecore.GetPackage().GetEString())
	m.itemClass.GetEStructuralFeatures().Add(m.name)
	m.rootClass = f.CreateEClass()
	m.rootClass.SetName("Root")
	m.items = f.CreateEReference()
	m.items.SetName("items")
	m.items.SetEType(m.itemClass)
	m.items.SetContainment(true)
	m.items.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	m.rootClass.GetEStructuralFeatures().Add(m.items)
	m.ePackage.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{m.itemClass, m.rootClass}))
	return m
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

// BenchmarkSQLEncoder_Rows encodes a resource of 2000 objects of one attribute each: a few rows
// per object.
func BenchmarkSQLEncoder_Rows(b *testing.B) {
	eResource := newItemsModel().newResource(2000)
	for _, inMemory := range []bool{false, true} {
		b.Run(fmt.Sprintf("memory=%v", inMemory), func(b *testing.B) {
			for b.Loop() {
				var buffer bytes.Buffer
				NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: inMemory}).EncodeResource()
				require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
			}
		})
	}
	b.Run("db", func(b *testing.B) {
		for b.Loop() {
			b.StopTimer()
			connPool, err := sqlitex.NewPool(filepath.Join(b.TempDir(), "items.sqlite"), sqlitex.PoolOptions{})
			require.NoError(b, err)
			b.StartTimer()
			NewDBEncoder(connPool, eResource, nil).EncodeResource()
			require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
			b.StopTimer()
			require.NoError(b, connPool.Close())
			b.StartTimer()
		}
	})
}

// TestSQLEncoder_OneConnection checks the encoder executes its queries on one connection, in one
// transaction: a scheduled query runs alone on a connection of the pool, and commits alone.
func TestSQLEncoder_OneConnection(t *testing.T) {
	m := newItemsModel()
	eResource := m.newResource(100)
	for _, inMemory := range []bool{false, true} {
		core, logs := observer.New(zap.DebugLevel)
		var buffer bytes.Buffer
		NewWriterEncoder(&buffer, eResource, map[string]any{
			OPTION_IN_MEMORY_DATABASE: inMemory,
			OPTION_LOGGER:             zap.New(core),
		}).EncodeResource()
		require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
		require.Zero(t, logs.FilterMessage("schedule").Len(), "in memory %v", inMemory)
		require.Positive(t, logs.FilterMessage("executing").Len(), "in memory %v", inMemory)

		// the database holds the model
		rs := ecore.NewEResourceSetImpl()
		rs.GetPackageRegistry().RegisterPackage(m.ePackage)
		decoded := rs.CreateResource(eResource.GetURI())
		NewReaderDecoder(&buffer, decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
		require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
		require.Equal(t, 1, decoded.GetContents().Size())
		require.Equal(t, 100, decoded.GetContents().Get(0).(ecore.EObject).EGet(m.items).(ecore.EList).Size())
	}
}

// TestSQLEncoder_DBFailedWritesNothing checks a failed encoding to the database of its caller writes
// nothing to it: the encoding is one transaction.
func TestSQLEncoder_DBFailedWritesNothing(t *testing.T) {
	m := newItemsModel()
	f := ecore.GetFactory()
	eEnum := f.CreateEEnum()
	eEnum.SetName("E")
	literal := f.CreateEEnumLiteral()
	literal.SetName("a")
	literal.SetLiteral("a")
	eEnum.GetELiterals().Add(literal)
	m.ePackage.GetEClassifiers().Add(eEnum)
	kind := f.CreateEAttribute()
	kind.SetName("kind")
	kind.SetEType(eEnum)
	m.itemClass.GetEStructuralFeatures().Add(kind)
	eResource := m.newResource(10)
	// a literal of no enum: the encoding of the last item fails
	unknown := f.CreateEEnumLiteral()
	unknown.SetName("unknown")
	unknown.SetLiteral("unknown")
	eResource.GetContents().Get(0).(ecore.EObject).EGet(m.items).(ecore.EList).Get(9).(ecore.EObject).ESet(kind, unknown)

	dbPath := filepath.Join(t.TempDir(), "items.sqlite")
	connPool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{})
	require.NoError(t, err)
	NewDBEncoder(connPool, eResource, nil).EncodeResource()
	require.False(t, eResource.GetErrors().Empty())
	require.NoError(t, connPool.Close())

	conn, err := sqlite.OpenConn(dbPath, sqlite.OpenReadOnly)
	require.NoError(t, err)
	defer conn.Close()
	tables := -1
	require.NoError(t, sqlitex.ExecuteTransient(conn, "SELECT COUNT(*) FROM sqlite_master", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			tables = stmt.ColumnInt(0)
			return nil
		}}))
	require.Zero(t, tables)
}
