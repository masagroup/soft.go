package binary

import (
	"bytes"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBinaryEncoder_Complex(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	w := &bytes.Buffer{}
	binaryEncoder := NewEncoder(eResource, w, nil)
	binaryEncoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	//os.WriteFile("testdata/library.complex.bin", w.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/library.complex.bin")
	assert.Nil(t, err)
	assert.Equal(t, bytes, w.Bytes())
}

func TestBinaryEncoder_ComplexWithID(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	uri := ecore.NewURI("testdata/library.complex.id.xml")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResource.SetObjectIDManager(ecore.NewUUIDManager())
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource.LoadWithOptions(map[string]any{xml.OPTION_ID_ATTRIBUTE_NAME: "id"})
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// set DocumentRoot uuid, because it is not defined in xml and is always regenerated
	eDocumentRoot, _ := eResource.GetContents().Get(0).(ecore.EObject)
	require.NotNil(t, eDocumentRoot)
	require.Nil(t, eResource.GetObjectIDManager().SetID(eDocumentRoot, uuid.MustParse("dc48710b-0e2e-419f-94fb-178c7fc1370b")))

	w := &bytes.Buffer{}
	binaryEncoder := NewEncoder(eResource, w, map[string]any{
		OPTION_ID_ATTRIBUTE:        true,
		OPTION_NAMESPACE_ATTRIBUTE: false,
	})
	binaryEncoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	//os.WriteFile("testdata/library.complex.id.bin", w.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/library.complex.id.bin")
	assert.Nil(t, err)
	assert.Equal(t, bytes, w.Bytes())
}

func TestBinaryEncoder_ComplexBig(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.big.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	w := &bytes.Buffer{}
	binaryEncoder := NewEncoder(eResource, w, map[string]any{})
	binaryEncoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	//os.WriteFile("testdata/library.complex.big.bin", w.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/library.complex.big.bin")
	assert.Nil(t, err)
	assert.Equal(t, bytes, w.Bytes())
}

func TestBinaryEncoder_SimpleWithDataTypeList(t *testing.T) {
	// load package
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.datalist.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	w := &bytes.Buffer{}
	binaryEncoder := NewEncoder(eResource, w, map[string]any{})
	binaryEncoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	//os.WriteFile("testdata/library.datalist.bin", w.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/library.datalist.bin")
	assert.Nil(t, err)
	assert.Equal(t, bytes, w.Bytes())
}

func TestBinaryEncoder_Maps(t *testing.T) {
	// load package
	ePackage := loadPackage("emap.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/emap.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	w := &bytes.Buffer{}
	binaryEncoder := NewEncoder(eResource, w, map[string]any{})
	binaryEncoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	// os.WriteFile("testdata/emap.bin", w.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/emap.bin")
	assert.Nil(t, err)
	assert.Equal(t, bytes, w.Bytes())
}

func TestBinaryEncoder_AllTypes(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/alltypes.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	w := &bytes.Buffer{}
	binaryEncoder := NewEncoder(eResource, w, map[string]any{})
	binaryEncoder.EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	//os.WriteFile("testdata/alltypes.bin", w.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/alltypes.bin")
	assert.Nil(t, err)
	assert.Equal(t, bytes, w.Bytes())
}

// a class added to a package after the encoder wrote a first class of that package gets its own id
// (audit G12)
func TestBinaryEncoder_ClassAddedAfterFirstEncoding(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("growing")
	ePackage.SetNsURI("http://growing")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	newClass := func(name string) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	eClassA := newClass("A")
	ecore.GetPackageRegistry().RegisterPackage(ePackage)
	t.Cleanup(func() { ecore.GetPackageRegistry().UnregisterPackage(ePackage) })

	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///growing.bin"))
	var buffer bytes.Buffer
	encoder := NewEncoder(eResource, &buffer, nil)
	require.NoError(t, encoder.EncodeObject(ePackage.GetEFactoryInstance().Create(eClassA)))

	eClassB := newClass("B")
	require.NoError(t, encoder.EncodeObject(ePackage.GetEFactoryInstance().Create(eClassB)))

	decoder := NewDecoder(eResource, &buffer, nil)
	eObjectA, err := decoder.DecodeObject()
	require.NoError(t, err)
	assert.Equal(t, eClassA, eObjectA.EClass())
	eObjectB, err := decoder.DecodeObject()
	require.NoError(t, err)
	assert.Equal(t, eClassB, eObjectB.EClass())
}
