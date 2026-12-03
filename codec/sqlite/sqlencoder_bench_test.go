package sqlite

import (
	"bytes"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
	"zombiezen.com/go/sqlite/sqlitex"
)

func BenchmarkSQLEncoder_Complex(b *testing.B) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(b, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(b, eResource)
	require.True(b, eResource.IsLoaded())
	require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(b, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	for b.Loop() {
		w := &bytes.Buffer{}
		sqliteEncoder := NewWriterEncoder(w, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: false})
		sqliteEncoder.EncodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func BenchmarkSQLEncoder_Complex_Memory(b *testing.B) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(b, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(b, eResource)
	require.True(b, eResource.IsLoaded())
	require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(b, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	for b.Loop() {
		w := &bytes.Buffer{}
		sqliteEncoder := NewWriterEncoder(w, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
		sqliteEncoder.EncodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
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
