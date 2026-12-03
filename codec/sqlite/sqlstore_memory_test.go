package sqlite

import (
	"path/filepath"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

// tableCount returns the number of tables of the database file at path
func tableCount(t *testing.T, path string) int {
	conn, err := sqlite.OpenConn(path, sqlite.OpenReadOnly)
	require.NoError(t, err)
	defer conn.Close()
	count := 0
	require.NoError(t, sqlitex.ExecuteTransient(conn, "SELECT count(*) FROM sqlite_master WHERE type='table'", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		},
	}))
	return count
}

// two in-memory stores of files of the same name in other directories each have their own
// database: they used one, and the second emptied the first, on disk too (audit I01)
func TestSQLStore_Memory_SameFileName(t *testing.T) {
	pathA := filepath.Join(t.TempDir(), "history.sqlite")
	pathB := filepath.Join(t.TempDir(), "history.sqlite")
	require.NoError(t, copyFile("testdata/library.store.sqlite", pathA))
	tables := tableCount(t, pathA)
	require.Greater(t, tables, 0)

	options := map[string]any{OPTION_IN_MEMORY_DATABASE: true}
	a, err := NewStore(pathA, ecore.NewURI(""), nil, nil, options)
	require.NoError(t, err)
	b, err := NewStore(pathB, ecore.NewURI(""), nil, nil, options)
	require.NoError(t, err)
	require.NoError(t, b.Close())
	require.NoError(t, a.Close())

	require.Equal(t, tables, tableCount(t, pathA))
}
