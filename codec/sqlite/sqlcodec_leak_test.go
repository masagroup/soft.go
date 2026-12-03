package sqlite

import (
	"bytes"
	"errors"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

// useTempDir makes os.TempDir a new directory of the test, and returns it
func useTempDir(t *testing.T) string {
	dir := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, dir)
	}
	require.Equal(t, dir, os.TempDir())
	return dir
}

func dirEntries(t *testing.T, dir string) []string {
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// assertGoroutines asserts the number of goroutines comes back to before: a released pool stops
// its goroutines after a while
func assertGoroutines(t *testing.T, before int) {
	t.Helper()
	// counted here: assert.Eventually runs its condition in a goroutine of its own
	now := runtime.NumGoroutine()
	for deadline := time.Now().Add(5 * time.Second); now > before && time.Now().Before(deadline); now = runtime.NumGoroutine() {
		time.Sleep(10 * time.Millisecond)
	}
	assert.LessOrEqual(t, now, before, "goroutines before %d, now %d", before, now)
}

// an encoder or a decoder created and not run starts no goroutine: each one started the 2
// goroutines of its pool, stopped only by a run (audit H08)
func TestSQLCodec_NotRunLeaksNothing(t *testing.T) {
	eResource, _ := newNodeResource("file:///leak.sqlite", 1)
	runtime.GC()
	before := runtime.NumGoroutine()
	for range 20 {
		NewWriterEncoder(&bytes.Buffer{}, eResource, nil)
		NewReaderDecoder(bytes.NewReader(nil), eResource, nil)
	}
	assertGoroutines(t, before)
}

// a decode of an input that is not a database leaves no goroutine and no temp file: its pool and
// its temp database stayed (audit H08)
func TestSQLCodec_FailedDecodeLeaksNothing(t *testing.T) {
	dir := useTempDir(t)
	invalid := bytes.Repeat([]byte("not a database"), 300)
	for name, options := range map[string]map[string]any{
		"file":   nil,
		"memory": {OPTION_IN_MEMORY_DATABASE: true},
	} {
		t.Run(name, func(t *testing.T) {
			runtime.GC()
			before := runtime.NumGoroutine()
			for range 20 {
				eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///leak.sqlite"))
				NewReaderDecoder(bytes.NewReader(invalid), eResource, options).DecodeResource()
				require.False(t, eResource.GetErrors().Empty())
			}
			assertGoroutines(t, before)
			assert.Empty(t, dirEntries(t, dir))
		})
	}
}

// an encode whose writer fails leaves no temp file: its temp database stayed (audit H08)
func TestSQLCodec_FailedWriterLeaksNothing(t *testing.T) {
	dir := useTempDir(t)
	eResource, _ := newNodeResource("file:///leak.sqlite", 10)
	NewWriterEncoder(failingWriter{}, eResource, nil).EncodeResource()
	require.False(t, eResource.GetErrors().Empty())
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "disk full")
	assert.Empty(t, dirEntries(t, dir))
}
