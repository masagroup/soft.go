package sqlite

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
