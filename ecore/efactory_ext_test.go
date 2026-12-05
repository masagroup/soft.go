// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEFactoryExtCreate(t *testing.T) {
	f := newEFactoryExt()
	mockClass := NewMockEClass(t)
	mockPackage := NewMockEPackage(t)
	mockClass.EXPECT().GetEPackage().Return(mockPackage).Once()
	mockClass.EXPECT().GetName().Return("mockClass").Once()
	assert.Panics(t, func() { f.Create(mockClass) })
}

func TestEFactoryExt_CreateFromString_IncompatiblePackage(t *testing.T) {
	f := newEFactoryExt()
	mockEPackage := NewMockEPackage(t)
	mockEDataType := NewMockEDataType(t)
	mockEDataType.EXPECT().GetEPackage().Return(mockEPackage).Once()
	mockEDataType.EXPECT().GetName().Return("name").Once()
	assert.Panics(t, func() {
		f.CreateFromString(mockEDataType, "")
	})
}

func TestEFactoryExt_CreateFromString_TypeNotSupported(t *testing.T) {
	f := newEFactoryExt()
	mockEDataType := NewMockEDataType(t)
	mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
	mockEDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Once()
	mockEDataType.EXPECT().GetInstanceTypeName().Return("unknown").Once()
	mockEDataType.EXPECT().GetName().Return("T").Once()
	assert.PanicsWithValue(t, "data type 'T' (instance type 'unknown') is not supported", func() {
		f.CreateFromString(mockEDataType, "literalValue")
	})
}

func TestEFactoryExt_CreateFromString_EEnum(t *testing.T) {
	f := newEFactoryExt()
	mockEEnum := NewMockEEnum(t)
	mockEEnum.EXPECT().GetEPackage().Return(nil).Once()
	mockEEnum.EXPECT().GetEEnumLiteralByLiteral("literalValue").Return(nil).Once()
	mockEEnum.EXPECT().GetName().Return("name").Once()
	assert.Panics(t, func() {
		f.CreateFromString(mockEEnum, "literalValue")
	})

	mockEEnumLiteral := NewMockEEnumLiteral(t)
	mockEEnum.EXPECT().GetEPackage().Return(nil).Once()
	mockEEnum.EXPECT().GetEEnumLiteralByLiteral("literalValue").Return(mockEEnumLiteral).Once()
	mockEEnumLiteral.EXPECT().GetValue().Return(1).Once()
	assert.Equal(t, 1, f.CreateFromString(mockEEnum, "literalValue"))
}

func TestEFactoryExt_CreateFromString_Primitives(t *testing.T) {
	f := newEFactoryExt()
	mockEDataType := NewMockEDataType(t)
	for _, test := range []struct {
		instanceTypeName string
		literalValue     string
		expectedValue    any
	}{
		{"float64", "1.2", float64(1.2)},
		{"float32", "1.2", float32(1.2)},
		{"int", "1", int(1)},
		{"uint64", "1", uint64(1)},
		{"int64", "1", int64(1)},
		{"int32", "1", int32(1)},
		{"int16", "1", int16(1)},
		{"int8", "1", int8(1)},
		{"bool", "true", true},
		{"bool", "tRuE", true},
		{"java.lang.Boolean", "FALSE", false},
		{"boolean", "false", false},
		{"string", "string", "string"},
		{"[]byte", "abC", []byte{0xab, 0x0c}},
		{"byte[]", "", []byte{}},
	} {
		mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
		mockEDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Once()
		mockEDataType.EXPECT().GetInstanceTypeName().Return(test.instanceTypeName).Once()
		assert.Equal(t, test.expectedValue, f.CreateFromString(mockEDataType, test.literalValue))
		mockEDataType.AssertExpectations(t)
	}
}

func TestEFactoryExt_ConvertToString_IncompatiblePackage(t *testing.T) {
	f := newEFactoryExt()
	mockEPackage := NewMockEPackage(t)
	mockEDataType := NewMockEDataType(t)
	mockEDataType.EXPECT().GetEPackage().Return(mockEPackage).Once()
	mockEDataType.EXPECT().GetName().Return("name").Once()
	assert.Panics(t, func() {
		f.ConvertToString(mockEDataType, "")
	})
}

// A value of another data type is printed, as EMF toString.
func TestEFactoryExt_ConvertToString_OtherType(t *testing.T) {
	f := newEFactoryExt()
	mockEDataType := NewMockEDataType(t)
	mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
	mockEDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Once()
	mockEDataType.EXPECT().GetInstanceTypeName().Return("unknown").Once()
	assert.Equal(t, "value", f.ConvertToString(mockEDataType, "value"))
}

func TestEFactoryExt_ConvertToString_EEnum(t *testing.T) {
	f := newEFactoryExt()
	mockEEnum := NewMockEEnum(t)
	mockEEnum.EXPECT().GetEPackage().Return(nil).Once()
	mockEEnum.EXPECT().GetEEnumLiteralByValue(0).Return(nil).Once()
	mockEEnum.EXPECT().GetName().Return("name").Once()
	assert.Panics(t, func() {
		f.ConvertToString(mockEEnum, 0)
	})

	mockEEnumLiteral := NewMockEEnumLiteral(t)
	mockEEnum.EXPECT().GetEPackage().Return(nil).Once()
	mockEEnum.EXPECT().GetEEnumLiteralByValue(0).Return(mockEEnumLiteral).Once()
	mockEEnumLiteral.EXPECT().GetLiteral().Return("enumValue").Once()
	assert.Equal(t, "enumValue", f.ConvertToString(mockEEnum, 0))
}

func TestEFactoryExt_ConvertToString_Primitives(t *testing.T) {
	f := newEFactoryExt()
	mockEDataType := NewMockEDataType(t)
	for _, test := range []struct {
		instanceTypeName string
		stringValue      string
		inputValue       any
	}{
		{"float64", "1.2", float64(1.2)},
		{"float32", "1.2", float32(1.2)},
		{"int", "1", int(1)},
		{"uint64", "1", uint64(1)},
		{"int64", "1", int64(1)},
		{"int32", "1", int32(1)},
		{"int16", "1", int16(1)},
		{"int8", "1", int8(1)},
		{"bool", "true", true},
		{"string", "string", "string"},
		{"[]byte", "AB0C", []byte{0xab, 0x0c}},
		// a value of another type is printed, not a zero value
		{"int", "wrong", "wrong"},
		{"bool", "1", 1},
		{"[]byte", "wrong", "wrong"},
	} {
		mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
		mockEDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Once()
		mockEDataType.EXPECT().GetInstanceTypeName().Return(test.instanceTypeName).Once()
		assert.Equal(t, test.stringValue, f.ConvertToString(mockEDataType, test.inputValue))
		mockEDataType.AssertExpectations(t)
	}
}

// nil is the empty string, as EMF null, for every data type: an enum included.
func TestEFactoryExt_ConvertToString_Nil(t *testing.T) {
	f := newEFactoryExt()
	mockEEnum := NewMockEEnum(t)
	mockEEnum.EXPECT().GetEPackage().Return(nil).Once()
	assert.Equal(t, "", f.ConvertToString(mockEEnum, nil))
	mockEDataType := NewMockEDataType(t)
	mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
	assert.Equal(t, "", f.ConvertToString(mockEDataType, nil))
}

// Bytes are hexadecimal: a literal that is not panics.
func TestEFactoryExt_CreateFromString_InvalidBytes(t *testing.T) {
	f := newEFactoryExt()
	mockEDataType := NewMockEDataType(t)
	mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
	mockEDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Once()
	mockEDataType.EXPECT().GetInstanceTypeName().Return("[]byte").Once()
	mockEDataType.EXPECT().GetName().Return("bytes").Once()
	assert.Panics(t, func() { f.CreateFromString(mockEDataType, "zz") })
}

// A boolean is true or false in any case, as EMF: another literal panics, though strconv.ParseBool
// takes it.
func TestEFactoryExt_CreateFromString_InvalidBool(t *testing.T) {
	f := newEFactoryExt()
	for _, literal := range []string{"", "1", "t", "T", "0", "yes"} {
		mockEDataType := NewMockEDataType(t)
		mockEDataType.EXPECT().GetEPackage().Return(nil).Once()
		mockEDataType.EXPECT().GetEAnnotation("http://net.masagroup/soft/2019/GenGo").Return(nil).Once()
		mockEDataType.EXPECT().GetInstanceTypeName().Return("bool").Once()
		mockEDataType.EXPECT().GetName().Return("EBoolean").Once()
		assert.Panics(t, func() { f.CreateFromString(mockEDataType, literal) }, literal)
	}
}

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

// The whitespace around a float or a double is ignored, as EMF reads them with new Double(String)
// or Double.valueOf, which trim it: " 10" is in SWORD physical data. An integer keeps refusing it,
// as Integer does.
func TestEFactoryExt_FloatLiteralWhitespace(t *testing.T) {
	for _, test := range []struct {
		instanceTypeName string
		value            any
	}{
		{"float64", 10.0},
		{"double", 10.0},
		{"java.lang.Double", 10.0},
		{"float32", float32(10)},
		{"float", float32(10)},
		{"java.lang.Float", float32(10)},
	} {
		eFactory, eDataType := newConversionDataType(test.instanceTypeName)
		for _, literal := range []string{" 10", "10 ", "\t10\n", " 10 "} {
			assert.Equal(t, test.value, eFactory.CreateFromString(eDataType, literal), "%v %q", test.instanceTypeName, literal)
		}
		assert.Panics(t, func() { eFactory.CreateFromString(eDataType, " ") }, test.instanceTypeName)
	}
	eFactory, eDataType := newConversionDataType("int")
	assert.Panics(t, func() { eFactory.CreateFromString(eDataType, " 10") })
}

// The Ecore float data types ignore the whitespace around their literal, as EMF
// EcoreFactoryImpl (Double.valueOf, Float.valueOf); the integer and decimal ones keep refusing it,
// as Integer.valueOf and new BigDecimal.
func TestEcoreFactory_FloatLiteralWhitespace(t *testing.T) {
	f := GetFactory()
	p := GetPackage()
	assert.Equal(t, 10.0, f.CreateFromString(p.GetEDouble(), " 10"))
	assert.Equal(t, 10.0, f.CreateFromString(p.GetEDoubleObject(), "10\t"))
	assert.Equal(t, float32(10), f.CreateFromString(p.GetEFloat(), " 10 "))
	assert.Equal(t, float32(10), f.CreateFromString(p.GetEFloatObject(), "\n10"))
	assert.Panics(t, func() { f.CreateFromString(p.GetEInt(), " 10") })
	assert.Panics(t, func() { f.CreateFromString(p.GetELong(), " 10") })
	assert.Panics(t, func() { f.CreateFromString(p.GetEBigDecimal(), " 10") })
}

// The unsigned, byte, character, rune and date types of a dynamic package are converted both ways.
func TestEFactoryExt_MoreTypesRoundTrip(t *testing.T) {
	date := time.Date(2026, 12, 3, 10, 11, 12, 345000000, time.UTC)
	for _, test := range []struct {
		instanceTypeName string
		literal          string
		value            any
	}{
		{"uint", "7", uint(7)},
		{"uint32", "4294967295", uint32(4294967295)},
		{"uint16", "65535", uint16(65535)},
		{"uint8", "255", uint8(255)},
		{"byte", "-1", byte(255)},
		{"java.lang.Byte", "12", byte(12)},
		{"char", "65", byte('A')},
		{"java.lang.Character", "66", byte('B')},
		{"rune", "233", rune(233)},
		{"*time/time.Time", "2026-12-03T10:11:12.345Z", &date},
		{"java.util.Date", "2026-12-03T10:11:12.345Z", &date},
	} {
		eFactory, eDataType := newConversionDataType(test.instanceTypeName)
		assert.Equal(t, test.value, eFactory.CreateFromString(eDataType, test.literal), test.instanceTypeName)
		assert.Equal(t, test.literal, eFactory.ConvertToString(eDataType, test.value), test.instanceTypeName)
	}
	// a character literal, as EMF
	eFactory, eDataType := newConversionDataType("char")
	assert.Equal(t, byte('a'), eFactory.CreateFromString(eDataType, "a"))
	eFactory, eDataType = newConversionDataType("rune")
	assert.Equal(t, 'é', eFactory.CreateFromString(eDataType, "é"))
	// the date layouts of EcoreFactory EDate, an empty date is nil
	eFactory, eDataType = newConversionDataType("*time/time.Time")
	assert.Equal(t, time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC), *eFactory.CreateFromString(eDataType, "2026-12-03").(*time.Time))
	assert.Equal(t, (*time.Time)(nil), eFactory.CreateFromString(eDataType, ""))
	assert.Equal(t, "", eFactory.ConvertToString(eDataType, (*time.Time)(nil)))
	// invalid literals panic
	for instanceTypeName, literal := range map[string]string{
		"uint": "-1", "uint32": "4294967296", "uint16": "x", "uint8": "256", "byte": "256",
		"char": "256", "rune": "", "java.util.Date": "03/12/2026",
	} {
		eFactory, eDataType := newConversionDataType(instanceTypeName)
		assert.Panics(t, func() { eFactory.CreateFromString(eDataType, literal) }, instanceTypeName)
	}
}
