package sqlite

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestGetSQLCodecFeatureKind_Transient(t *testing.T) {
	mockFeature := ecore.NewMockEStructuralFeature(t)
	mockFeature.EXPECT().IsTransient().Return(true).Once()
	require.Equal(t, sfkTransient, getSQLCodecFeatureKind(mockFeature))
	mockFeature.EXPECT().IsTransient().Return(false).Once()
	require.Equal(t, sqlFeatureKind(-1), getSQLCodecFeatureKind(mockFeature))
}

func TestGetSQLCodecFeatureKind_Attribute(t *testing.T) {
	mockAttribute := ecore.NewMockEAttribute(t)
	mockDataType := ecore.NewMockEDataType(t)
	mockEnumType := ecore.NewMockEEnum(t)

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(true).Once()
	require.Equal(t, sfkDataList, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("").Once()
	require.Equal(t, sfkData, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("float64").Once()
	require.Equal(t, sfkFloat64, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("float32").Once()
	require.Equal(t, sfkFloat32, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("int").Once()
	require.Equal(t, sfkInt, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("int64").Once()
	require.Equal(t, sfkInt64, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("int32").Once()
	require.Equal(t, sfkInt32, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("int16").Once()
	require.Equal(t, sfkInt16, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("byte").Once()
	require.Equal(t, sfkByte, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("bool").Once()
	require.Equal(t, sfkBool, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("string").Once()
	require.Equal(t, sfkString, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("[]byte").Once()
	require.Equal(t, sfkByteArray, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Maybe()
	mockDataType.EXPECT().GetInstanceTypeName().Return("java.util.Date").Once()
	require.Equal(t, sfkDate, getSQLCodecFeatureKind(mockAttribute))

	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockEnumType).Once()
	require.Equal(t, sfkEnum, getSQLCodecFeatureKind(mockAttribute))
}

func TestGetSQLCodecFeatureKind_Reference(t *testing.T) {
	mockReference := ecore.NewMockEReference(t)

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsMany().Return(false).Once()
	require.Equal(t, sfkObject, getSQLCodecFeatureKind(mockReference))

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsMany().Return(true).Once()
	require.Equal(t, sfkObjectList, getSQLCodecFeatureKind(mockReference))

	mockOpposite := ecore.NewMockEReference(t)
	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	require.Equal(t, sfkTransient, getSQLCodecFeatureKind(mockReference))

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().IsMany().Return(true).Once()
	require.Equal(t, sfkObjectReferenceList, getSQLCodecFeatureKind(mockReference))

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().IsMany().Return(false).Once()
	require.Equal(t, sfkObjectReference, getSQLCodecFeatureKind(mockReference))

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().IsContainer().Return(true).Once()
	require.Equal(t, sfkTransient, getSQLCodecFeatureKind(mockReference))

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().IsContainer().Return(false).Once()
	mockReference.EXPECT().IsMany().Return(false).Once()
	require.Equal(t, sfkObject, getSQLCodecFeatureKind(mockReference))

	mockReference.EXPECT().IsTransient().Return(false).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().IsContainer().Return(false).Once()
	mockReference.EXPECT().IsMany().Return(true).Once()
	require.Equal(t, sfkObjectList, getSQLCodecFeatureKind(mockReference))
}

func TestNewSQLEncoder(t *testing.T) {
	codec := &Codec{}
	mockResource := ecore.NewMockEResource(t)
	mockResource.EXPECT().GetURI().Return(ecore.NewURI("")).Twice()
	mockResource.EXPECT().GetObjectIDManager().Return(nil).Once()
	require.NotNil(t, codec.NewEncoder(mockResource, nil, nil))
}

func TestNewSQLDecoder(t *testing.T) {
	codec := &Codec{}
	mockResource := ecore.NewMockEResource(t)
	mockResource.EXPECT().GetResourceSet().Return(nil).Once()
	mockResource.EXPECT().GetURI().Return(ecore.NewURI("")).Once()
	mockResource.EXPECT().GetObjectIDManager().Return(nil).Once()
	require.NotNil(t, codec.NewDecoder(mockResource, nil, nil))
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

// useTempDir makes os.TempDir a new directory of the test, and returns it
func useTempDir(t *testing.T) string {
	dir := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, dir)
	}
	require.Equal(t, dir, os.TempDir())
	return dir
}

func dirEntries(t *testing.T, dir string) []string {
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// assertGoroutines asserts the number of goroutines comes back to before: a released pool stops
// its goroutines after a while
func assertGoroutines(t *testing.T, before int) {
	t.Helper()
	// counted here: assert.Eventually runs its condition in a goroutine of its own
	now := runtime.NumGoroutine()
	for deadline := time.Now().Add(5 * time.Second); now > before && time.Now().Before(deadline); now = runtime.NumGoroutine() {
		time.Sleep(10 * time.Millisecond)
	}
	assert.LessOrEqual(t, now, before, "goroutines before %d, now %d", before, now)
}

// an encoder or a decoder created and not run starts no goroutine: each one started the 2
// goroutines of its pool, stopped only by a run (audit H08)
func TestSQLCodec_NotRunLeaksNothing(t *testing.T) {
	eResource, _ := newNodeResource("file:///leak.sqlite", 1)
	runtime.GC()
	before := runtime.NumGoroutine()
	for range 20 {
		NewWriterEncoder(&bytes.Buffer{}, eResource, nil)
		NewReaderDecoder(bytes.NewReader(nil), eResource, nil)
	}
	assertGoroutines(t, before)
}

// a decode of an input that is not a database leaves no goroutine and no temp file: its pool and
// its temp database stayed (audit H08)
func TestSQLCodec_FailedDecodeLeaksNothing(t *testing.T) {
	dir := useTempDir(t)
	invalid := bytes.Repeat([]byte("not a database"), 300)
	for name, options := range map[string]map[string]any{
		"file":   nil,
		"memory": {OPTION_IN_MEMORY_DATABASE: true},
	} {
		t.Run(name, func(t *testing.T) {
			runtime.GC()
			before := runtime.NumGoroutine()
			for range 20 {
				eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///leak.sqlite"))
				NewReaderDecoder(bytes.NewReader(invalid), eResource, options).DecodeResource()
				require.False(t, eResource.GetErrors().Empty())
			}
			assertGoroutines(t, before)
			assert.Empty(t, dirEntries(t, dir))
		})
	}
}

// an encode whose writer fails leaves no temp file: its temp database stayed (audit H08)
func TestSQLCodec_FailedWriterLeaksNothing(t *testing.T) {
	dir := useTempDir(t)
	eResource, _ := newNodeResource("file:///leak.sqlite", 10)
	NewWriterEncoder(failingWriter{}, eResource, nil).EncodeResource()
	require.False(t, eResource.GetErrors().Empty())
	assert.Contains(t, diagnosticError(eResource.GetErrors()), "disk full")
	assert.Empty(t, dirEntries(t, dir))
}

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

func newValuesPackage() (ecore.EPackage, ecore.EClass) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("values")
	ePackage.SetNsURI("http://values")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Values")
	ePackage.GetEClassifiers().Add(eClass)
	for name, eType := range map[string]ecore.EDataType{
		"f64":  ecore.GetPackage().GetEDouble(),
		"f32":  ecore.GetPackage().GetEFloat(),
		"date": ecore.GetPackage().GetEDate(),
	} {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(eType)
		eClass.GetEStructuralFeatures().Add(eAttribute)
	}
	return ePackage, eClass
}

func roundTripValues(t *testing.T, set func(eObject ecore.EObject, eClass ecore.EClass)) (ecore.EObject, ecore.EClass) {
	t.Helper()
	ePackage, eClass := newValuesPackage()
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///values.sqlite"))
	eObject := ePackage.GetEFactoryInstance().Create(eClass)
	set(eObject, eClass)
	eResource.GetContents().Add(eObject)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
	NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	require.Equal(t, 1, decoded.GetContents().Size())
	return decoded.GetContents().Get(0).(ecore.EObject), eClass
}

// dates keep the fraction of their second, NaN floats stay NaN, and a nil or a time.Time date
// is encoded: dates were written to the second, NaN as NULL (decoded 0), and a typed nil
// *time.Time or a time.Time panicked (audit H13)
func TestSQLCodec_Values(t *testing.T) {
	date := time.Date(2026, 12, 2, 10, 11, 12, 123456789, time.FixedZone("", 3600))
	t.Run("date and NaN", func(t *testing.T) {
		decoded, eClass := roundTripValues(t, func(eObject ecore.EObject, eClass ecore.EClass) {
			eObject.ESet(eClass.GetEStructuralFeatureFromName("f64"), math.NaN())
			eObject.ESet(eClass.GetEStructuralFeatureFromName("f32"), float32(math.NaN()))
			eObject.ESet(eClass.GetEStructuralFeatureFromName("date"), &date)
		})
		f64, _ := decoded.EGet(eClass.GetEStructuralFeatureFromName("f64")).(float64)
		assert.True(t, math.IsNaN(f64), "f64 %v", f64)
		f32, _ := decoded.EGet(eClass.GetEStructuralFeatureFromName("f32")).(float32)
		assert.True(t, math.IsNaN(float64(f32)), "f32 %v", f32)
		decodedDate, _ := decoded.EGet(eClass.GetEStructuralFeatureFromName("date")).(*time.Time)
		require.NotNil(t, decodedDate)
		assert.True(t, date.Equal(*decodedDate), "date %v", decodedDate)
	})
	t.Run("infinities", func(t *testing.T) {
		decoded, eClass := roundTripValues(t, func(eObject ecore.EObject, eClass ecore.EClass) {
			eObject.ESet(eClass.GetEStructuralFeatureFromName("f64"), math.Inf(-1))
			eObject.ESet(eClass.GetEStructuralFeatureFromName("f32"), float32(math.Inf(1)))
		})
		assert.Equal(t, math.Inf(-1), decoded.EGet(eClass.GetEStructuralFeatureFromName("f64")))
		assert.Equal(t, float32(math.Inf(1)), decoded.EGet(eClass.GetEStructuralFeatureFromName("f32")))
	})
	t.Run("typed nil date", func(t *testing.T) {
		decoded, eClass := roundTripValues(t, func(eObject ecore.EObject, eClass ecore.EClass) {
			eObject.ESet(eClass.GetEStructuralFeatureFromName("date"), (*time.Time)(nil))
		})
		assert.Nil(t, decoded.EGet(eClass.GetEStructuralFeatureFromName("date")))
	})
	t.Run("time value date", func(t *testing.T) {
		decoded, eClass := roundTripValues(t, func(eObject ecore.EObject, eClass ecore.EClass) {
			eObject.ESet(eClass.GetEStructuralFeatureFromName("date"), date)
		})
		decodedDate, _ := decoded.EGet(eClass.GetEStructuralFeatureFromName("date")).(*time.Time)
		require.NotNil(t, decodedDate)
		assert.True(t, date.Equal(*decodedDate), "date %v", decodedDate)
	})
}

func TestSQLCodec_OptionCodecVersion(t *testing.T) {
	for _, options := range []map[string]any{nil, {OPTION_CODEC_VERSION: "2"}} {
		_, isVersion := optionCodecVersion(options)
		assert.False(t, isVersion)
	}
	for _, options := range []map[string]any{{OPTION_CODEC_VERSION: int64(2)}, {OPTION_CODEC_VERSION: 2}} {
		v, isVersion := optionCodecVersion(options)
		assert.True(t, isVersion)
		assert.Equal(t, int64(2), v)
	}
}

func TestSQLCodec_OptionLogger(t *testing.T) {
	logger := zap.NewExample()
	assert.Same(t, logger, optionLogger(map[string]any{OPTION_LOGGER: logger}))
	for _, options := range []map[string]any{nil, {OPTION_LOGGER: nil}, {OPTION_LOGGER: (*zap.Logger)(nil)}, {OPTION_LOGGER: "logger"}} {
		assert.NotNil(t, optionLogger(options))
	}
}

// the same options with an int version write a database that they read back
func TestSQLCodec_CodecVersionInt(t *testing.T) {
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	model := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.simple.xml"), nil)
	require.True(t, model.GetErrors().Empty(), diagnosticError(model.GetErrors()))

	options := map[string]any{OPTION_CODEC_VERSION: 2, OPTION_IN_MEMORY_DATABASE: true, OPTION_LOGGER: nil}
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, model, options).EncodeResource()
	require.True(t, model.GetErrors().Empty(), diagnosticError(model.GetErrors()))

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	decoded := eResourceSet.CreateResource(ecore.NewURI("file:///library.simple.sqlite"))
	NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, options).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	assert.True(t, ecore.EqualsAll(model.GetContents(), decoded.GetContents()))
}
