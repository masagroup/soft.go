package sqlite

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
)

// the object ids are decoded with and without the container columns: with them, the id was read
// from the column of the container id (audit H09)
func TestSQLDecoder_ObjectIDWithContainerID(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("ids")
	ePackage.SetNsURI("http://ids")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Node")
	ePackage.GetEClassifiers().Add(eClass)
	eReference := f.CreateEReference()
	eReference.SetName("children")
	eReference.SetEType(eClass)
	eReference.SetContainment(true)
	eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(eReference)

	for name, options := range map[string]map[string]any{
		"object id":               {OPTION_OBJECT_ID: "myID"},
		"object id, container id": {OPTION_OBJECT_ID: "myID", OPTION_CONTAINER_ID: true},
	} {
		t.Run(name, func(t *testing.T) {
			options[OPTION_IN_MEMORY_DATABASE] = true
			rs := ecore.NewEResourceSetImpl()
			rs.GetPackageRegistry().RegisterPackage(ePackage)

			idManager := ecore.NewIncrementalIDManager()
			eResource := rs.CreateResource(ecore.NewURI("file:///ids.sqlite"))
			eResource.SetObjectIDManager(idManager)
			root := ePackage.GetEFactoryInstance().Create(eClass)
			child := ePackage.GetEFactoryInstance().Create(eClass)
			root.EGet(eReference).(ecore.EList).Add(child)
			eResource.GetContents().Add(root)
			require.NoError(t, idManager.SetID(root, int64(10)))
			require.NoError(t, idManager.SetID(child, int64(20)))
			var buffer bytes.Buffer
			NewWriterEncoder(&buffer, eResource, options).EncodeResource()
			require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

			decodedManager := ecore.NewIncrementalIDManager()
			decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
			decoded.SetObjectIDManager(decodedManager)
			NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, options).DecodeResource()
			require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
			decodedRoot := decoded.GetContents().Get(0).(ecore.EObject)
			decodedChild := decodedRoot.EGet(eReference).(ecore.EList).Get(0).(ecore.EObject)
			require.Equal(t, int64(10), decodedManager.GetID(decodedRoot))
			require.Equal(t, int64(20), decodedManager.GetID(decodedChild))
		})
	}
}

// with OPTION_OBJECT_ID "objectID", the key column of the objects table, the integer ids of the
// objects, 0 included, are their row ids: the decoder took the row ids as ids, but the encoder gave
// the rows new ids, and the ids of the objects changed after a save and a load (audit H15)
func TestSQLCodec_ObjectIDIsRowID(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("rowids")
	ePackage.SetNsURI("http://rowids")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Node")
	ePackage.GetEClassifiers().Add(eClass)
	eReference := f.CreateEReference()
	eReference.SetName("children")
	eReference.SetEType(eClass)
	eReference.SetContainment(true)
	eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(eReference)

	for name, options := range map[string]map[string]any{
		"object id":               {OPTION_OBJECT_ID: "objectID"},
		"object id, container id": {OPTION_OBJECT_ID: "objectID", OPTION_CONTAINER_ID: true},
	} {
		t.Run(name, func(t *testing.T) {
			options[OPTION_IN_MEMORY_DATABASE] = true
			rs := ecore.NewEResourceSetImpl()
			rs.GetPackageRegistry().RegisterPackage(ePackage)

			idManager := ecore.NewIncrementalIDManager()
			eResource := rs.CreateResource(ecore.NewURI("file:///rowids.sqlite"))
			eResource.SetObjectIDManager(idManager)
			root := ePackage.GetEFactoryInstance().Create(eClass)
			child := ePackage.GetEFactoryInstance().Create(eClass)
			root.EGet(eReference).(ecore.EList).Add(child)
			eResource.GetContents().Add(root)
			require.NoError(t, idManager.SetID(root, int64(0)))
			require.NoError(t, idManager.SetID(child, int64(20)))
			var buffer bytes.Buffer
			NewWriterEncoder(&buffer, eResource, options).EncodeResource()
			require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

			decodedManager := ecore.NewIncrementalIDManager()
			decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
			decoded.SetObjectIDManager(decodedManager)
			NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, options).DecodeResource()
			require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
			decodedRoot := decoded.GetContents().Get(0).(ecore.EObject)
			decodedChild := decodedRoot.EGet(eReference).(ecore.EList).Get(0).(ecore.EObject)
			require.Equal(t, int64(0), decodedManager.GetID(decodedRoot))
			require.Equal(t, int64(20), decodedManager.GetID(decodedChild))
		})
	}
}
