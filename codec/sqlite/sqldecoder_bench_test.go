package sqlite

import (
	"bytes"
	"io"
	"os"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
)

func BenchmarkSQLDecoder_Complex(b *testing.B) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(b, ePackage)

	// resource
	uri := ecore.NewURI("testdata/library.complex.sqlite")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	r, err := os.Open(uri.String())
	require.NoError(b, err)
	defer r.Close()

	// initialize db with reader bytes
	array, err := io.ReadAll(r)
	require.NoError(b, err)

	for b.Loop() {
		r := bytes.NewReader(array)
		sqlDecoder := NewReaderDecoder(r, eResource, nil)
		sqlDecoder.DecodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func BenchmarkSQLDecoder_Complex_Memory(b *testing.B) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(b, ePackage)

	// resource
	uri := ecore.NewURI("testdata/library.complex.sqlite")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	r, err := os.Open(uri.String())
	require.NoError(b, err)
	defer r.Close()

	// initialize db with reader bytes
	array, err := io.ReadAll(r)
	require.NoError(b, err)

	for b.Loop() {
		r := bytes.NewReader(array)
		sqlDecoder := NewReaderDecoder(r, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
		sqlDecoder.DecodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}
