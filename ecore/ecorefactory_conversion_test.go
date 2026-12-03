package ecore

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// the whitespace around an EDouble or an EFloat is ignored, as EMF
// Double.valueOf and Float.valueOf trim it (Java String.trim: the characters
// up to U+0020); the one around an EInt or an EBigDecimal is not, as
// Integer.valueOf and new BigDecimal
func TestEcoreFactory_FloatWhitespace(t *testing.T) {
	factory := GetFactory()
	ePackage := GetPackage()
	for _, eDataType := range []EDataType{ePackage.GetEDouble(), ePackage.GetEDoubleObject()} {
		for _, literal := range []string{" 10", "10 ", "\t10", "\r\n10\x00"} {
			assert.Equal(t, float64(10), factory.CreateFromString(eDataType, literal), "%v %q", eDataType.GetName(), literal)
		}
		assert.Panics(t, func() { factory.CreateFromString(eDataType, " ") }, eDataType.GetName())
		assert.Panics(t, func() { factory.CreateFromString(eDataType, " 10") }, eDataType.GetName())
	}
	for _, eDataType := range []EDataType{ePackage.GetEFloat(), ePackage.GetEFloatObject()} {
		for _, literal := range []string{" 10", "10 ", "\t10"} {
			assert.Equal(t, float32(10), factory.CreateFromString(eDataType, literal), "%v %q", eDataType.GetName(), literal)
		}
	}
	for _, eDataType := range []EDataType{ePackage.GetEInt(), ePackage.GetEIntegerObject(), ePackage.GetEBigDecimal()} {
		assert.Panics(t, func() { factory.CreateFromString(eDataType, " 10") }, eDataType.GetName())
	}
}
