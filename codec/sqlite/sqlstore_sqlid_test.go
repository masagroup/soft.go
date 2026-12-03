package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

// storeSQLEObjectImpl is a store object with an sql id of its own, not caching its values
type storeSQLEObjectImpl struct {
	ecore.EStoreEObjectImpl
	sqlID int64
}

func newStoreSQLEObjectImpl(eClass ecore.EClass) *storeSQLEObjectImpl {
	o := &storeSQLEObjectImpl{}
	o.SetInterfaces(o)
	o.Initialize()
	o.SetEClass(eClass)
	return o
}

func (o *storeSQLEObjectImpl) SetSQLID(sqlID int64) {
	o.sqlID = sqlID
}

func (o *storeSQLEObjectImpl) GetSQLID() int64 {
	return o.sqlID
}

func countObjects(t *testing.T, s *Store) int {
	var objects int
	require.NoError(t, s.ExecuteQuery(context.Background(), `SELECT COUNT(*) FROM ".objects"`, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error { objects = stmt.ColumnInt(0); return nil },
	}))
	return objects
}

// an Object carrying the sql id of the row of an object of another class, from another database,
// is encoded with a new id: it was bound to that row, its values were lost and its writes updated
// the rows of the other object (audit I10)
func TestSQLStore_ObjectWithForeignSQLID(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	libraryName := m.libraryClass.GetEStructuralFeatureFromName("name")
	require.NotNil(t, libraryName)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()

	library := newStoreSQLEObjectImpl(m.libraryClass)
	library.ESet(libraryName, "L")
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	libraryID := library.GetSQLID()
	require.NotZero(t, libraryID)

	// a book of another database, with the id of the library here
	book := newStoreSQLEObjectImpl(m.bookClass)
	book.ESet(title, "T")
	book.SetSQLID(libraryID)
	library.EGet(m.libraryBooks).(ecore.EList).Add(book)
	require.NoError(t, s.Flush(ctx))
	assert.NotEqual(t, libraryID, book.GetSQLID())
	assert.Equal(t, 2, countObjects(t, s), "the book is encoded")
	assert.Equal(t, "T", s.Get(book, title, -1))
	s.Set(book, title, -1, "U", false)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, "U", s.Get(book, title, -1))
	assert.Equal(t, "L", s.Get(library, libraryName, -1))
}

// an Object unregistered forgets its sql id, and is encoded again, with its values, when added
// again: it kept its id and was bound again to its old rows (audit I10)
func TestSQLStore_ObjectUnRegisteredForgetsSQLID(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()

	library := newStoreSQLEObjectImpl(m.libraryClass)
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	books := library.EGet(m.libraryBooks).(ecore.EList)
	book := newStoreSQLEObjectImpl(m.bookClass)
	book.ESet(title, "T")
	books.Add(book)
	require.NoError(t, s.Flush(ctx))
	oldID := book.GetSQLID()
	require.NotZero(t, oldID)

	books.Remove(book)
	_, err = s.UnRegister(book, true).Await(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))
	assert.Zero(t, book.GetSQLID(), "the sql id is forgotten")
	assert.Nil(t, book.GetEStore(), "detached")
	assert.Equal(t, "T", book.EGet(title), "with its values")

	books.Add(book)
	require.NoError(t, s.Flush(ctx))
	assert.NotZero(t, book.GetSQLID())
	assert.NotEqual(t, oldID, book.GetSQLID(), "encoded again")
	assert.Equal(t, "T", s.Get(book, title, -1))
}
