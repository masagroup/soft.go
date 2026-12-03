package integration

import (
	"os"

	"strings"
	"testing"

	_ "github.com/masagroup/soft.go/codec/defaults"
	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/masagroup/soft.go/test/library"
	"github.com/stretchr/testify/assert"
)

func diagnosticError(errors ecore.EList) string {
	if errors.Empty() {
		return ""
	} else {
		return errors.Get(0).(ecore.EDiagnostic).GetMessage()
	}
}

func TestSerializationLoadSimpleDefaultXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.simple.default.xml"))
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))
}

func TestSerializationLoadSimplePrefixXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.simple.prefix.xml"))
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))
}

func TestSerializationLoadProprietaryXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.proprietary.xml"))
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))
}

func TestSerializationLoadComplexXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.complex.xml"))
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))
}

func TestSerializationSaveSimpleXml(t *testing.T) {
	// create a library model with a single employee
	root := library.GetFactory().CreateDocumentRoot()

	lib := library.GetFactory().CreateLibrary()
	lib.SetName("My Library")
	lib.SetAddress("My Library Adress")
	root.SetLibrary(lib)

	employee := library.GetFactory().CreateEmployee()
	employee.SetFirstName("First Name")
	employee.SetLastName("Last Name")
	employee.SetAddress("adress")
	lib.GetEmployees().Add(employee)

	// save library model with a resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	xmlProcessor.SaveObject(ecore.CreateFileURI("testdata/library/dynamic.simple.output.xml"), root)

	bytesInput, errInput := os.ReadFile("testdata/library/dynamic.simple.result.xml")
	assert.Nil(t, errInput)
	bytesOutput, errOutput := os.ReadFile("testdata/library/dynamic.simple.output.xml")
	assert.Nil(t, errOutput)
	assert.Equal(t, strings.ReplaceAll(string(bytesInput), "\r\n", "\n"), strings.ReplaceAll(string(bytesOutput), "\r\n", "\n"))

}

func TestSerializationLoadSaveSimpleXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.simple.default.xml"))

	var strbuff strings.Builder
	resource.SaveWithWriter(&strbuff, nil)

	bytes, err := os.ReadFile("testdata/library/library.simple.default.xml")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(strbuff.String(), "\r\n", "\n"))
}

func TestSerializationLoadSavePrefixXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.simple.prefix.xml"))

	var strbuff strings.Builder
	resource.SaveWithWriter(&strbuff, nil)

	bytes, err := os.ReadFile("testdata/library/library.simple.prefix.xml")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(strbuff.String(), "\r\n", "\n"))
}

func TestSerializationLoadSaveComplexXML(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.complex.xml"))

	var strbuff strings.Builder
	resource.SaveWithWriter(&strbuff, nil)

	bytes, err := os.ReadFile("testdata/library/library.complex.xml")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(strbuff.String(), "\r\n", "\n"))
}

func TestSerializationSaveComplexSqlite(t *testing.T) {
	srcURI := ecore.CreateFileURI("testdata/library/library.complex.xml")
	destURI := ecore.CreateFileURI("testdata/library/library.output.sqlite")
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(srcURI)
	resource.SetURI(destURI)
	resource.Save()
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))
}

func TestSerializationLoadComplexSqlite(t *testing.T) {
	srcURI := ecore.CreateFileURI("testdata/library/library.complex.sqlite")
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(srcURI)
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))
}

func TestDeepOperations(t *testing.T) {
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{library.GetPackage()}))
	resource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library/library.complex.xml"))

	eObject := resource.GetContents().Get(0).(ecore.EObject)
	eCopyObject := ecore.Copy(eObject)
	assert.True(t, ecore.Equals(eObject, eCopyObject))
}
