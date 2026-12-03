package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

// newDataListTestStore returns a store of a copy of the datalist test database, the book of id 5
// and its contents feature, a list of strings.
func newDataListTestStore(tb testing.TB, options map[string]any) (*Store, string, *MockObject, ecore.EStructuralFeature) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(tb, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(tb, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(tb, eFeature)

	dbPath := filepath.Join(tb.TempDir(), "library.datalist.sqlite")
	require.NoError(tb, copyFile("testdata/legacy/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, newSQLMockEPackageRegistry(tb), options)
	require.NoError(tb, err)

	book := NewMockObject(tb)
	book.EXPECT().GetSQLID().Return(int64(5)).Maybe()
	book.EXPECT().SetSQLID(int64(5)).Return().Maybe()
	book.EXPECT().EClass().Return(eClass).Maybe()
	return s, dbPath, book, eFeature
}

// BenchmarkSQLStore_Append appends n elements one by one to an empty list of the store, as
// EStoreList.PerformAdd does, and waits for them to be written.
func BenchmarkSQLStore_Append(b *testing.B) {
	s, _, book, eFeature := newDataListTestStore(b, nil)
	defer s.Close()
	for _, n := range []int{5000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for range b.N {
				b.StopTimer()
				s.Clear(book, eFeature)
				require.NoError(b, s.WaitOperations(context.Background(), nil))
				b.StartTimer()
				for i := range n {
					s.Add(book, eFeature, i, "content")
				}
				require.NoError(b, s.WaitOperations(context.Background(), nil))
			}
		})
	}
}

// countLogs returns the number of queries the store executed whose text holds part.
func countLogs(logs *observer.ObservedLogs, part string) int {
	return logs.FilterMessage("executing").Filter(func(entry observer.LoggedEntry) bool {
		return strings.Contains(entry.ContextMap()["query"].(string), part)
	}).Len()
}

// TestSQLStore_AppendWithoutWalk checks appending to a list does not read the idx of the last
// element at each append: that query walks the list from its start.
func TestSQLStore_AppendWithoutWalk(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	s, _, book, eFeature := newDataListTestStore(t, map[string]any{OPTION_LOGGER: zap.New(core)})
	defer s.Close()
	size := s.Size(book, eFeature)
	const n = 200
	for i := range n {
		s.Add(book, eFeature, size+i, fmt.Sprintf("content %d", i))
	}
	require.NoError(t, s.Flush(context.Background()))
	require.LessOrEqual(t, countLogs(logs, "LIMIT ? OFFSET ?"), 1)
	require.Equal(t, size+n, s.Size(book, eFeature))
	require.Equal(t, "content 199", s.Get(book, eFeature, size+n-1))
}

// TestSQLStore_AppendAfterWrites appends between the other writes of a list, and a write of
// another connection: the list is the one expected.
func TestSQLStore_AppendAfterWrites(t *testing.T) {
	s, dbPath, book, eFeature := newDataListTestStore(t, nil)
	defer s.Close()
	s.Clear(book, eFeature)
	expected := []any{}
	add := func(index int, value string) {
		s.Add(book, eFeature, index, value)
		expected = slices.Insert(expected, index, any(value))
	}
	appendValues := func(prefix string, n int) {
		for i := range n {
			add(len(expected), fmt.Sprintf("%s %d", prefix, i))
		}
	}
	check := func() {
		t.Helper()
		require.NoError(t, s.Flush(context.Background()))
		require.Equal(t, expected, s.ToArray(book, eFeature))
	}
	appendValues("a", 5)
	add(0, "first")
	appendValues("b", 2)
	s.Remove(book, eFeature, 3, false)
	expected = slices.Delete(expected, 3, 4)
	appendValues("c", 2)
	s.Move(book, eFeature, 0, len(expected)-1, false)
	expected = append(expected[1:], expected[0])
	appendValues("d", 2)
	s.AddAll(book, eFeature, len(expected), ecore.NewImmutableEList([]any{"e 0", "e 1"}))
	expected = append(expected, "e 0", "e 1")
	appendValues("f", 2)
	s.Move(book, eFeature, len(expected)-1, 0, false)
	expected = append([]any{expected[len(expected)-1]}, expected[:len(expected)-1]...)
	appendValues("g", 2)
	check()

	// another connection moves the last element far after: the next append is after it
	conn, err := sqlite.OpenConn(dbPath)
	require.NoError(t, err)
	var table string
	require.NoError(t, sqlitex.ExecuteTransient(conn, "SELECT name FROM sqlite_master WHERE type='table' AND name LIKE '%contents%'", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			table = stmt.ColumnText(0)
			return nil
		}}))
	require.NotEmpty(t, table)
	require.NoError(t, sqlitex.ExecuteTransient(conn, "UPDATE "+table+" SET idx=idx+100 WHERE rowid=(SELECT rowid FROM "+table+" WHERE bookID=5 ORDER BY idx DESC LIMIT 1)", nil))
	require.NoError(t, conn.Close())
	appendValues("h", 2)
	check()

	s.Clear(book, eFeature)
	expected = expected[:0]
	appendValues("i", 3)
	check()
}
