package json

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONEncoder_EncodeResourceSimple(t *testing.T) {
	// load libray simple ecore	package
	ePackage := loadPackage("library.simple.ecore")
	assert.NotNil(t, ePackage)

	// load model file
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library.simple.xml"))
	require.NotNil(t, eResource)
	assert.True(t, eResource.IsLoaded())
	assert.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	buffer := &bytes.Buffer{}
	encoder := NewEncoder(eResource, buffer, nil)
	encoder.EncodeResource()

	bytes, err := os.ReadFile("testdata/library.simple.json")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(buffer.String(), "\r\n", "\n"))

}

func TestJSONEncoder_EncodeResourceComplex(t *testing.T) {
	// load libray simple ecore	package
	ePackage := loadPackage("library.complex.ecore")
	assert.NotNil(t, ePackage)

	// load model file
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.Load(ecore.CreateFileURI("testdata/library.complex.xml"))
	require.NotNil(t, eResource)
	assert.True(t, eResource.IsLoaded())
	assert.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	buffer := &bytes.Buffer{}
	encoder := NewEncoder(eResource, buffer, nil)
	encoder.EncodeResource()

	bytes, err := os.ReadFile("testdata/library.complex.json")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(buffer.String(), "\r\n", "\n"))
}

func TestJSONEncoder_EncodeObject(t *testing.T) {
	eResourceSet := ecore.NewEResourceSetImpl()
	// load packages & models
	eShopPackageResource, eShopPackage := loadTestPackage(t, eResourceSet, ecore.NewURI("testdata/shop.ecore"))
	require.NotNil(t, eShopPackage)
	require.NotNil(t, eShopPackageResource)
	eShopModelResource, eShopModel := loadTestModel(t, eResourceSet, ecore.NewURI("testdata/shop.xml"))
	require.NotNil(t, eShopModel)
	require.NotNil(t, eShopModelResource)

	eOrdersPackageResource, eOrdersPackage := loadTestPackage(t, eResourceSet, ecore.NewURI("testdata/orders.ecore"))
	require.NotNil(t, eOrdersPackageResource)
	require.NotNil(t, eOrdersPackage)
	eOrdersModelResource, eOrdersModel := loadTestModel(t, eResourceSet, ecore.NewURI("testdata/orders.xml"))
	require.NotNil(t, eOrdersModelResource)
	require.NotNil(t, eOrdersModel)

	codecOptions := map[string]any{OPTION_ID_ATTRIBUTE_NAME: "id"}
	var buffer bytes.Buffer
	jsonEncoder := NewEncoder(eOrdersModelResource, &buffer, codecOptions)
	require.NoError(t, jsonEncoder.EncodeObject(eOrdersModel))

	//os.WriteFile("testdata/orders.json", buffer.Bytes(), 0644)

	bytes, err := os.ReadFile("testdata/orders.json")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(buffer.String(), "\r\n", "\n"))
}

func loadTestModel(t *testing.T, resourceSet ecore.EResourceSet, modelURI *ecore.URI) (ecore.EResource, ecore.EObject) {
	// load package
	r := resourceSet.CreateResource(modelURI)
	r.SetObjectIDManager(ecore.NewIncrementalIDManager())
	r.Load()
	require.True(t, r.IsLoaded())
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	require.True(t, r.GetWarnings().Empty(), diagnosticError(r.GetWarnings()))
	require.Equal(t, 1, r.GetContents().Size())

	// retrieve root object
	return r, r.GetContents().Get(0).(ecore.EObject)
}

// an unset feature with a default value is saved only with the keep defaults option
func TestJSONEncoder_KeepDefaults(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("lib")
	ePackage.SetNsURI("http://lib")
	ePackage.SetNsPrefix("lib")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eBook := f.CreateEClass()
	eBook.SetName("Book")
	ePackage.GetEClassifiers().Add(eBook)
	ePages := f.CreateEAttribute()
	ePages.SetName("pages")
	ePages.SetEType(ecore.GetPackage().GetEInt())
	ePages.SetDefaultValueLiteral("100")
	eBook.GetEStructuralFeatures().Add(ePages)
	eTitle := f.CreateEAttribute()
	eTitle.SetName("title")
	eTitle.SetEType(ecore.GetPackage().GetEString())
	eBook.GetEStructuralFeatures().Add(eTitle)

	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(ecore.NewURI("file:///library.json"))
	eResource.GetContents().Add(ePackage.GetEFactoryInstance().Create(eBook))

	encode := func(options map[string]any) string {
		var buffer bytes.Buffer
		NewEncoder(eResource, &buffer, options).EncodeResource()
		require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
		return buffer.String()
	}
	assert.NotContains(t, encode(nil), `"pages"`)
	assert.NotContains(t, encode(map[string]any{OPTION_KEEP_DEFAULTS: false}), `"pages"`)
	document := encode(map[string]any{OPTION_KEEP_DEFAULTS: true})
	assert.Contains(t, document, `"pages":"100"`)
	// a feature without a default value is still not saved
	assert.NotContains(t, document, `"title"`)
}

// a JSON document holds one root: a resource with several roots is a save error, where the roots
// after the first were lost silently (audit G06)
func TestJSONEncoder_SeveralRoots(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("lib")
	ePackage.SetNsURI("http://lib")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eBook := f.CreateEClass()
	eBook.SetName("Book")
	ePackage.GetEClassifiers().Add(eBook)

	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(ecore.NewURI("file:///library.json"))
	eResource.GetContents().Add(ePackage.GetEFactoryInstance().Create(eBook))

	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	eResource.GetContents().Add(ePackage.GetEFactoryInstance().Create(eBook))
	buffer.Reset()
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.Equal(t, 1, eResource.GetErrors().Size())
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "2 root objects")
}

// newChainResource returns a resource holding a chain of depth Node objects, each one containing
// the next by the single containment "child" or by the list containment "children"
func newChainResource(t *testing.T, depth int, many bool) ecore.EResource {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("chain")
	ePackage.SetNsURI("http://chain")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eNode := f.CreateEClass()
	eNode.SetName("Node")
	ePackage.GetEClassifiers().Add(eNode)
	eReference := f.CreateEReference()
	eReference.SetName("child")
	eReference.SetContainment(true)
	eReference.SetEType(eNode)
	if many {
		eReference.SetName("children")
		eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	}
	eNode.GetEStructuralFeatures().Add(eReference)

	// built from the leaf: attaching a child to an object in no resource is cheap
	var eChild ecore.EObject
	for range depth {
		eObject := ePackage.GetEFactoryInstance().Create(eNode)
		if eChild != nil {
			if many {
				eObject.EGet(eReference).(ecore.EList).Add(eChild)
			} else {
				eObject.ESet(eReference, eChild)
			}
		}
		eChild = eObject
	}
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := eResourceSet.CreateResource(ecore.NewURI("file:///chain.json"))
	eResource.GetContents().Add(eChild)
	return eResource
}

// a model nested deeper than encoding/json reads is reported instead of written unreadable (audit G10):
// each single containment nests one JSON object, each list containment an array and an object
func TestJSONEncoder_MaxDepth(t *testing.T) {
	for _, test := range []struct {
		readable int // the deepest chain read back
		many     bool
	}{{maxDepth, false}, {maxDepth / 2, true}} {
		eResource := newChainResource(t, test.readable, test.many)
		data := encode(t, eResource, nil)
		eDecoded := eResource.GetResourceSet().CreateResource(ecore.NewURI("file:///decoded.json"))
		decode(eDecoded, string(data), nil)
		require.True(t, eDecoded.GetErrors().Empty(), diagnosticError(eDecoded.GetErrors()))

		// one more level
		eResource = newChainResource(t, test.readable+1, test.many)
		var buffer bytes.Buffer
		NewEncoder(eResource, &buffer, nil).EncodeResource()
		require.Equal(t, 1, eResource.GetErrors().Size())
		assert.Contains(t, diagnosticError(eResource.GetErrors()), "nested deeper than")

		err := NewEncoder(eResource, &buffer, nil).EncodeObject(eResource.GetContents().Get(0).(ecore.EObject))
		require.Error(t, err)
	}
}

// a reference to an object in no resource and without id is a dangling reference: an error of the
// save and no reference, as the XML codec reports it (audit G11)
func TestJSONEncoder_DanglingReference(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("graph")
	ePackage.SetNsURI("http://graph")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eNode := f.CreateEClass()
	eNode.SetName("Node")
	ePackage.GetEClassifiers().Add(eNode)
	eTarget := f.CreateEReference()
	eTarget.SetName("target")
	eTarget.SetEType(eNode)
	eNode.GetEStructuralFeatures().Add(eTarget)
	eTargets := f.CreateEReference()
	eTargets.SetName("targets")
	eTargets.SetEType(eNode)
	eTargets.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eNode.GetEStructuralFeatures().Add(eTargets)

	eRoot := ePackage.GetEFactoryInstance().Create(eNode)
	eDangling := ePackage.GetEFactoryInstance().Create(eNode)
	eRoot.ESet(eTarget, eDangling)
	eRoot.EGet(eTargets).(ecore.EList).Add(eDangling)
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///graph.json"))
	eResource.GetContents().Add(eRoot)

	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.Equal(t, 2, eResource.GetErrors().Size())
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "is not contained in a resource")
	assert.Equal(t, `{"eClass":"http://graph#//Node","targets":[]}`, buffer.String())
}
