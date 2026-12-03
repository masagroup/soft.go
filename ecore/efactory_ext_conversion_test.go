package ecore

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func newConversionDataType(instanceTypeName string) (EFactory, EDataType) {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eDataType := f.CreateEDataType()
	eDataType.SetName("T")
	eDataType.SetInstanceTypeName(instanceTypeName)
	ePackage.GetEClassifiers().Add(eDataType)
	return ePackage.GetEFactoryInstance(), eDataType
}

func TestEFactoryExt_ByteArrayRoundTrip(t *testing.T) {
	eFactory, eDataType := newConversionDataType("[]byte")
	// hexadecimal, as EMF: raw bytes are not valid XML
	value := eFactory.CreateFromString(eDataType, "616263")
	assert.Equal(t, []byte("abc"), value)
	assert.Equal(t, "616263", eFactory.ConvertToString(eDataType, value))
}

// an invalid literal panics, as EMF throws, instead of becoming a zero value
func TestEFactoryExt_InvalidLiteral(t *testing.T) {
	for _, instanceTypeName := range []string{"int", "int64", "int32", "int16", "int8", "uint64", "float64", "float32", "bool"} {
		eFactory, eDataType := newConversionDataType(instanceTypeName)
		assert.Panics(t, func() { eFactory.CreateFromString(eDataType, "12x") }, instanceTypeName)
	}
	eFactory, eDataType := newConversionDataType("int")
	assert.Equal(t, 12, eFactory.CreateFromString(eDataType, "12"))
}

// the whitespace around a float is ignored, as EMF Double.valueOf and Float.valueOf
// trim it (Java String.trim: the characters up to U+0020); the one around an
// integer is not, as Integer.valueOf
func TestEFactoryExt_FloatWhitespace(t *testing.T) {
	for _, instanceTypeName := range []string{"float64", "java.lang.Double", "double"} {
		eFactory, eDataType := newConversionDataType(instanceTypeName)
		for _, literal := range []string{" 10", "10 ", "\t10", "\r\n10\x00"} {
			assert.Equal(t, float64(10), eFactory.CreateFromString(eDataType, literal), "%v %q", instanceTypeName, literal)
		}
	}
	for _, instanceTypeName := range []string{"float32", "java.lang.Float", "float"} {
		eFactory, eDataType := newConversionDataType(instanceTypeName)
		for _, literal := range []string{" 10", "10 ", "\t10"} {
			assert.Equal(t, float32(10), eFactory.CreateFromString(eDataType, literal), "%v %q", instanceTypeName, literal)
		}
	}
	// neither inside the number nor another space (no-break space, em space)
	eFactory, eDataType := newConversionDataType("float64")
	for _, literal := range []string{" ", "1 0", " 10", "10 "} {
		assert.Panics(t, func() { eFactory.CreateFromString(eDataType, literal) }, "%q", literal)
	}
	for _, instanceTypeName := range []string{"int", "int64", "int32"} {
		eFactory, eDataType := newConversionDataType(instanceTypeName)
		assert.Panics(t, func() { eFactory.CreateFromString(eDataType, " 10") }, instanceTypeName)
	}
}
