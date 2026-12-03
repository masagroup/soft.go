package json

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
