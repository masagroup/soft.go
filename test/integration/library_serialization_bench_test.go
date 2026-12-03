package integration

import (
	"bytes"
	"io"
	"os"

	"strings"
	"testing"

	"github.com/masagroup/soft.go/codec/binary"
	_ "github.com/masagroup/soft.go/codec/defaults"
	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/masagroup/soft.go/test/library"
	"github.com/stretchr/testify/require"
)

func BenchmarkXMLDecoderLibraryComplexBig(b *testing.B) {
	// create resource
	uri := ecore.CreateFileURI("testdata/library/library.complex.xml")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(library.GetPackage())

	// get file content
	content, err := os.ReadFile(uri.String())
	require.Nil(b, err)
	r := bytes.NewReader(content)

	for b.Loop() {
		_, err := r.Seek(0, io.SeekStart)
		require.Nil(b, err)
		xmlDecoder := xml.NewDecoder(eResource, r, nil)
		xmlDecoder.DecodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func BenchmarkXMLEncoderLibraryComplexBig(b *testing.B) {
	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	eResource := xmlProcessor.LoadWithOptions(ecore.CreateFileURI("testdata/library/library.complex.xml"), nil)
	require.NotNil(b, eResource)
	require.True(b, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	for b.Loop() {
		var strbuff strings.Builder
		binaryEncoder := xml.NewEncoder(eResource, &strbuff, nil)
		binaryEncoder.EncodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func BenchmarkBinaryDecoderLibraryComplexBig(b *testing.B) {
	// create resource
	uri := ecore.CreateFileURI("testdata/library/library.complex.bin")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(library.GetPackage())

	// get file content
	content, err := os.ReadFile(uri.String())
	require.Nil(b, err)
	r := bytes.NewReader(content)

	for b.Loop() {
		_, err := r.Seek(0, io.SeekStart)
		require.Nil(b, err)
		xmlDecoder := binary.NewDecoder(eResource, r, nil)
		xmlDecoder.DecodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func BenchmarkBinaryEncoderLibraryComplexBig(b *testing.B) {
	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	eResource := xmlProcessor.LoadWithOptions(ecore.CreateFileURI("testdata/library/library.complex.xml"), nil)
	require.NotNil(b, eResource)
	require.True(b, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	for b.Loop() {
		var strbuff strings.Builder
		binaryEncoder := binary.NewEncoder(eResource, &strbuff, nil)
		binaryEncoder.EncodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}
