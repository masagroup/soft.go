package sqlite

import (
	"bytes"
	"fmt"
	"sync"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newNodeResource returns a resource of uri holding a root node with n named children
func newNodeResource(uri string, n int) (ecore.EResource, ecore.EReference) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("nodes")
	ePackage.SetNsURI("http://nodes")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Node")
	ePackage.GetEClassifiers().Add(eClass)
	name := f.CreateEAttribute()
	name.SetName("name")
	name.SetEType(ecore.GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)
	children := f.CreateEReference()
	children.SetName("children")
	children.SetEType(eClass)
	children.SetContainment(true)
	children.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(children)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI(uri))
	root := ePackage.GetEFactoryInstance().Create(eClass)
	for i := range n {
		child := ePackage.GetEFactoryInstance().Create(eClass)
		child.ESet(name, fmt.Sprintf("%s-%d", uri, i))
		root.EGet(children).(ecore.EList).Add(child)
	}
	eResource.GetContents().Add(root)
	return eResource, children
}

// in-memory encoders and decoders run at the same time each have their own database: the encoders
// shared one, and the decoders one per file name (audit H07)
func TestSQLCodec_ConcurrentInMemory(t *testing.T) {
	const resources = 4
	const n = 100
	options := map[string]any{OPTION_IN_MEMORY_DATABASE: true}
	type result struct {
		encoded, decoded ecore.EResource
		children         ecore.EReference
	}
	results := make([]result, resources)
	encoded := make([][]byte, resources)
	var wg sync.WaitGroup
	for i := range resources {
		// the same file name in other directories
		eResource, children := newNodeResource(fmt.Sprintf("file:///dir%d/model.sqlite", i), n)
		results[i] = result{encoded: eResource, children: children}
		wg.Go(func() {
			var buffer bytes.Buffer
			NewWriterEncoder(&buffer, eResource, options).EncodeResource()
			encoded[i] = buffer.Bytes()
		})
	}
	wg.Wait()
	for i := range resources {
		eResource := results[i].encoded
		require.True(t, eResource.GetErrors().Empty(), "encode %d: %s", i, diagnosticError(eResource.GetErrors()))
		decoded := eResource.GetResourceSet().CreateResource(eResource.GetURI())
		results[i].decoded = decoded
		wg.Go(func() {
			NewReaderDecoder(bytes.NewReader(encoded[i]), decoded, options).DecodeResource()
		})
	}
	wg.Wait()
	for i, r := range results {
		require.True(t, r.decoded.GetErrors().Empty(), "decode %d: %s", i, diagnosticError(r.decoded.GetErrors()))
		require.Equal(t, 1, r.decoded.GetContents().Size(), "decode %d", i)
		children := r.decoded.GetContents().Get(0).(ecore.EObject).EGet(r.children).(ecore.EList)
		require.Equal(t, n, children.Size(), "decode %d", i)
		first := children.Get(0).(ecore.EObject)
		assert.Equal(t, fmt.Sprintf("file:///dir%d/model.sqlite-0", i), first.EGet(first.EClass().GetEStructuralFeatureFromName("name")))
	}
}
