package xmi

import (
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// DecodeObject reads the output of EncodeObject of an object in no resource, whose references to
// its own tree are fragment paths: they were unresolved references (audit F11)
func TestXMIDecoder_DecodeObjectReferences(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	ePackage.SetNsURI("urn:p")
	ePackage.SetNsPrefix("p")
	a := f.CreateEClass()
	a.SetName("A")
	b := f.CreateEClass()
	b.SetName("B")
	ePackage.GetEClassifiers().Add(a)
	ePackage.GetEClassifiers().Add(b)
	b.GetESuperTypes().Add(a)

	var w strings.Builder
	require.NoError(t, NewEncoder(ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///p.ecore")), &w, nil).EncodeObject(ePackage))
	decoded, err := NewDecoder(ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///p.ecore")), strings.NewReader(w.String()), nil).DecodeObject()
	require.NoError(t, err, w.String())
	decodedPackage := decoded.(ecore.EPackage)
	decodedA := decodedPackage.GetEClassifier("A")
	decodedB := decodedPackage.GetEClassifier("B").(ecore.EClass)
	require.NotNil(t, decodedA)
	assert.Equal(t, []any{decodedA}, decodedB.GetESuperTypes().ToArray())
}
