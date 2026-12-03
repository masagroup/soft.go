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

// Delete deletes the rows of an object and of its contents, refuses an object still in the
// store's tree, and forgets the objects, which keep their values: the rows of the removed objects
// stayed in the database for ever (audit I08)
func TestSQLStore_Delete(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	branches := m.libraryClass.GetEStructuralFeatureFromName("branches")
	require.NotNil(t, branches)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()

	count := func(table string, where string, args ...any) int {
		var n int
		require.NoError(t, s.ExecuteQuery(ctx, `SELECT COUNT(*) FROM `+sqlEscapeIdentifier(table)+where, &sqlitex.ExecOptions{
			Args:       args,
			ResultFunc: func(stmt *sqlite.Stmt) error { n = stmt.ColumnInt(0); return nil },
		}))
		return n
	}
	newBook := func(name string) *ecore.EStoreEObjectImpl {
		book := ecore.NewEStoreEObjectImpl(false)
		book.SetEClass(m.bookClass)
		book.ESet(title, name)
		return book
	}
	newLibrary := func() *ecore.EStoreEObjectImpl {
		library := ecore.NewEStoreEObjectImpl(false)
		library.SetEClass(m.libraryClass)
		return library
	}

	// library { books: [kept, leaf], branches: [branch { books: [b1, b2] }] }
	library := newLibrary()
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	books := library.EGet(m.libraryBooks).(ecore.EList)
	kept, leaf := newBook("kept"), newBook("leaf")
	books.AddAll(ecore.NewImmutableEList([]any{kept, leaf}))
	branch := newLibrary()
	library.EGet(branches).(ecore.EList).Add(branch)
	b1, b2 := newBook("b1"), newBook("b2")
	branch.EGet(m.libraryBooks).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{b1, b2}))
	require.NoError(t, s.Flush(ctx))

	bookTable := s.schema.getClassSchema(m.bookClass).table.name
	libraryTable := s.schema.getClassSchema(m.libraryClass).table.name
	booksTable := s.schema.getClassSchema(m.libraryClass).getFeatureSchema(m.libraryBooks).table.name
	require.Equal(t, 6, count(".objects", ""))
	require.Equal(t, 4, count(bookTable, ""))
	require.Equal(t, 2, count(libraryTable, ""))
	require.Equal(t, 4, count(booksTable, ""))

	sqlID := func(object ecore.EObject) int64 {
		id, isID := s.sqlIDManager.GetObjectID(object)
		require.True(t, isID)
		return id
	}
	refused := func(object ecore.EObject, withContents bool, message string) {
		t.Helper()
		_, err := s.Delete(object, withContents).Await(ctx)
		require.ErrorContains(t, err, message)
		require.ErrorContains(t, s.Flush(ctx), message, "reported by Flush")
		assert.Equal(t, 6, count(".objects", ""), "nothing deleted")
		assert.Equal(t, 4, count(bookTable, ""), "nothing deleted")
		assert.Equal(t, 4, count(booksTable, ""), "nothing deleted")
		assert.True(t, object.(ecore.EStoreProvider).GetEStore() == ecore.EStore(s), "not detached")
	}

	// refused: a root, a contained object, an object with contents without them, an unknown object
	refused(library, true, "a root")
	refused(leaf, false, "contained")
	refused(branch, true, "contained")
	library.EGet(branches).(ecore.EList).Remove(branch)
	require.NoError(t, s.Flush(ctx))
	refused(branch, false, "has contents")
	_, err = s.Delete(newBook("unknown"), false).Await(ctx)
	require.ErrorContains(t, err, "not in the store")
	require.Error(t, s.Flush(ctx))

	// a leaf
	books.Remove(leaf)
	require.NoError(t, s.Flush(ctx))
	leafID := sqlID(leaf)
	_, err = s.Delete(leaf, false).Await(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, 5, count(".objects", ""))
	assert.Equal(t, 0, count(".objects", " WHERE objectID=?", leafID))
	assert.Equal(t, 0, count(bookTable, " WHERE "+s.schema.getClassSchema(m.bookClass).table.keyName()+"=?", leafID))
	assert.Equal(t, 3, count(bookTable, ""))
	assert.Nil(t, leaf.GetEStore(), "detached")
	assert.Equal(t, "leaf", leaf.EGet(title), "with its values")
	_, registered := s.sqlIDManager.GetObjectID(leaf)
	assert.False(t, registered, "forgotten")

	// a subtree
	branchID := sqlID(branch)
	_, err = s.Delete(branch, true).Await(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, 2, count(".objects", ""), "the library and the kept book")
	assert.Equal(t, 1, count(bookTable, ""))
	assert.Equal(t, 1, count(libraryTable, ""))
	assert.Equal(t, 1, count(booksTable, ""), "the list rows of the branch")
	assert.Equal(t, 0, count(booksTable, " WHERE "+s.schema.getClassSchema(m.libraryClass).table.keyName()+"=?", branchID))
	for _, object := range []*ecore.EStoreEObjectImpl{branch, b1, b2} {
		assert.Nil(t, object.GetEStore(), "detached")
	}
	assert.Equal(t, "b1", b1.EGet(title))
	assert.Equal(t, []any{b1, b2}, branch.EGet(m.libraryBooks).(ecore.EList).ToArray(), "with its contents")
	assert.Equal(t, "kept", s.Get(kept, title, -1), "the other objects are kept")

	// added again : encoded again, under a new id
	books.Add(leaf)
	require.NoError(t, s.Flush(ctx))
	assert.NotEqual(t, leafID, sqlID(leaf))
	assert.Equal(t, "leaf", s.Get(leaf, title, -1))
	assert.Equal(t, 3, count(".objects", ""))
}
