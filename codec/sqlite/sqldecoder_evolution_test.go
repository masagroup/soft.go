package sqlite

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newEvolutionPackage returns a package "evolution" with a class Person of string attributes,
// many-valued for the names in many
func newEvolutionPackage(attributes []string, many map[string]bool) (ecore.EPackage, ecore.EClass) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("evolution")
	ePackage.SetNsURI("http://evolution")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Person")
	ePackage.GetEClassifiers().Add(eClass)
	for _, name := range attributes {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		if many[name] {
			eAttribute.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(eAttribute)
	}
	return ePackage, eClass
}

// a database written with another version of a class is decoded by column name: the values were
// read by position, and landed in the wrong features when the class had changed (audit H10)
func TestSQLDecoder_ClassEvolution(t *testing.T) {
	ePackage, eClass := newEvolutionPackage([]string{"firstName", "lastName"}, nil)
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///evolution.sqlite"))
	person := ePackage.GetEFactoryInstance().Create(eClass)
	person.ESet(eClass.GetEStructuralFeatureFromName("firstName"), "John")
	person.ESet(eClass.GetEStructuralFeatureFromName("lastName"), "Doe")
	eResource.GetContents().Add(person)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	for name, version := range map[string]struct {
		attributes []string
		many       map[string]bool
		expected   map[string]any
	}{
		"added before":   {[]string{"title", "firstName", "lastName"}, nil, map[string]any{"title": "", "firstName": "John", "lastName": "Doe"}},
		"reordered":      {[]string{"lastName", "firstName"}, nil, map[string]any{"firstName": "John", "lastName": "Doe"}},
		"removed":        {[]string{"lastName"}, nil, map[string]any{"lastName": "Doe"}},
		"added after":    {[]string{"firstName", "lastName", "nickName"}, nil, map[string]any{"firstName": "John", "lastName": "Doe", "nickName": ""}},
		"added many":     {[]string{"firstName", "lastName", "aliases"}, map[string]bool{"aliases": true}, map[string]any{"firstName": "John", "lastName": "Doe"}},
		"added only one": {[]string{"title"}, nil, map[string]any{"title": ""}},
	} {
		t.Run(name, func(t *testing.T) {
			ePackage, eClass := newEvolutionPackage(version.attributes, version.many)
			rs := ecore.NewEResourceSetImpl()
			rs.GetPackageRegistry().RegisterPackage(ePackage)
			decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
			NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
			require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
			require.Equal(t, 1, decoded.GetContents().Size())
			decodedPerson := decoded.GetContents().Get(0).(ecore.EObject)
			for feature, value := range version.expected {
				assert.Equal(t, value, decodedPerson.EGet(eClass.GetEStructuralFeatureFromName(feature)), feature)
			}
			if version.many["aliases"] {
				assert.True(t, decodedPerson.EGet(eClass.GetEStructuralFeatureFromName("aliases")).(ecore.EList).Empty())
			}
		})
	}
}
