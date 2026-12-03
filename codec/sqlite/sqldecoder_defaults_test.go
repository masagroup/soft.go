package sqlite

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a feature that is not set is encoded as NULL, and decoded unset with its default value: NULL
// was decoded as the zero of the type of the feature, and set (audit H05)
func TestSQLDecoder_NullKeepsDefault(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("defaults")
	ePackage.SetNsURI("http://defaults")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Item")
	ePackage.GetEClassifiers().Add(eClass)
	attributes := []struct {
		name, literal string
		eType         ecore.EDataType
		defaultValue  any
		setValue      any
	}{
		{"s", "abc", ecore.GetPackage().GetEString(), "abc", ""},
		{"i", "5", ecore.GetPackage().GetEInt(), 5, 0},
		{"b", "true", ecore.GetPackage().GetEBoolean(), true, false},
		{"f", "1.5", ecore.GetPackage().GetEDouble(), 1.5, 0.0},
		{"n", "", ecore.GetPackage().GetEInt(), 0, 0},
	}
	features := []ecore.EAttribute{}
	for _, a := range attributes {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(a.name)
		eAttribute.SetEType(a.eType)
		eAttribute.SetDefaultValueLiteral(a.literal)
		eClass.GetEStructuralFeatures().Add(eAttribute)
		features = append(features, eAttribute)
	}
	eReference := f.CreateEReference()
	eReference.SetName("items")
	eReference.SetEType(eClass)
	eReference.SetContainment(true)
	eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(eReference)

	// a root with its features untouched, and a child with every feature set to the zero
	root := ePackage.GetEFactoryInstance().Create(eClass)
	child := ePackage.GetEFactoryInstance().Create(eClass)
	for i, a := range attributes {
		child.ESet(features[i], a.setValue)
	}
	root.EGet(eReference).(ecore.EList).Add(child)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///defaults.sqlite"))
	eResource.GetContents().Add(root)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
	NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	decodedRoot := decoded.GetContents().Get(0).(ecore.EObject)
	decodedChild := decodedRoot.EGet(eReference).(ecore.EList).Get(0).(ecore.EObject)
	for i, a := range attributes {
		assert.Equal(t, a.defaultValue, decodedRoot.EGet(features[i]), "root %s", a.name)
		assert.False(t, decodedRoot.EIsSet(features[i]), "root %s is set", a.name)
		assert.Equal(t, a.setValue, decodedChild.EGet(features[i]), "child %s", a.name)
		assert.Equal(t, child.EIsSet(features[i]), decodedChild.EIsSet(features[i]), "child %s is set", a.name)
	}
}
