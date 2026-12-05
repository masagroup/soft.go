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
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// EFactoryExt is the extension of the model object 'EFactory'
type EFactoryExt struct {
	EFactoryImpl
	sharedPackage EPackage
}

// newEFactoryExt ...
func newEFactoryExt() *EFactoryExt {
	eFactory := new(EFactoryExt)
	eFactory.SetInterfaces(eFactory)
	eFactory.Initialize()
	return eFactory
}

// SetSharedEPackage makes ePackage the package of the factory without making the factory the
// factory instance of ePackage: ePackage is shared by several implementations of its model, each
// with a factory of its own, and its factory instance only converts its data types. The objects a
// factory of a shared package creates are of the classes of that package (EClass is shared) and
// do not mix with the objects of the other implementations (see CheckSameImplementation).
func (eFactory *EFactoryExt) SetSharedEPackage(ePackage EPackage) {
	eFactory.sharedPackage = ePackage
}

// GetEPackage returns the package the factory is the factory instance of, or its shared package.
func (eFactory *EFactoryExt) GetEPackage() EPackage {
	if eFactory.sharedPackage != nil {
		return eFactory.sharedPackage
	}
	return eFactory.EFactoryImpl.GetEPackage()
}

// Create ...
func (eFactory *EFactoryExt) Create(eClass EClass) EObject {
	if eFactory.GetEPackage() != eClass.GetEPackage() || eClass.IsAbstract() {
		panic("The class '" + eClass.GetName() + "' is not a valid classifier")
	}
	if IsMapEntry(eClass) {
		eEntry := NewDynamicEMapEntryImpl()
		eEntry.SetEClass(eClass)
		return eEntry
	} else {
		eObject := NewDynamicEObjectImpl()
		eObject.SetEClass(eClass)
		return eObject
	}
}

// CreateFromString default implementation
func (eFactory *EFactoryExt) CreateFromString(eDataType EDataType, literalValue string) any {
	if eFactory.GetEPackage() != eDataType.GetEPackage() {
		panic(fmt.Sprintf("The datatype '%v' is not a valid classifier", eDataType.GetName()))
	}

	if eEnum, _ := eDataType.(EEnum); eEnum != nil {
		result := eEnum.GetEEnumLiteralByLiteral(literalValue)
		if result == nil {
			panic(fmt.Sprintf("The value '%v' is not a valid enumerator of '%v'", literalValue, eDataType.GetName()))

		}
		return result.GetValue()
	}

	// an invalid literal panics, as EMF throws: it does not become a zero value silently
	check := func(err error) {
		if err != nil {
			panic(fmt.Errorf("the value '%v' is not a valid literal of '%v': %w", literalValue, eDataType.GetName(), err))
		}
	}
	instanceTypeName := getInstanceTypeName(eDataType)
	switch instanceTypeName {
	case "float64", "java.lang.Double", "double":
		value, err := strconv.ParseFloat(trimJavaWhitespace(literalValue), 64)
		check(err)
		return value
	case "float32", "java.lang.Float", "float":
		value, err := strconv.ParseFloat(trimJavaWhitespace(literalValue), 32)
		check(err)
		return float32(value)
	case "int", "java.lang.Integer":
		value, err := strconv.Atoi(literalValue)
		check(err)
		return value
	case "uint64", "com.google.common.primitives.UnsignedLong":
		value, err := strconv.ParseUint(literalValue, 10, 64)
		check(err)
		return value
	case "int64", "java.lang.Long", "java.math.BigInteger", "long":
		value, err := strconv.ParseInt(literalValue, 10, 64)
		check(err)
		return value
	case "int32":
		value, err := strconv.ParseInt(literalValue, 10, 32)
		check(err)
		return int32(value)
	case "int16", "java.lang.Short", "short":
		value, err := strconv.ParseInt(literalValue, 10, 16)
		check(err)
		return int16(value)
	case "int8":
		value, err := strconv.ParseInt(literalValue, 10, 8)
		check(err)
		return int8(value)
	case "bool", "java.lang.Boolean", "boolean":
		// true or false in any case, as EMF booleanValueOf (strconv.ParseBool takes 1, t, T...)
		switch {
		case strings.EqualFold(literalValue, "true"):
			return true
		case strings.EqualFold(literalValue, "false"):
			return false
		}
		check(errors.New("expecting true or false"))
	case "string", "java.lang.String":
		return literalValue
	case "byte[]", "[]byte":
		// hexadecimal, as EMF hexStringToBytes: the last digit of an odd length is a byte
		if n := len(literalValue); n%2 != 0 {
			literalValue = literalValue[:n-1] + "0" + literalValue[n-1:]
		}
		value, err := hex.DecodeString(literalValue)
		check(err)
		return value
	case "uint":
		value, err := strconv.ParseUint(literalValue, 10, strconv.IntSize)
		check(err)
		return uint(value)
	case "uint32":
		value, err := strconv.ParseUint(literalValue, 10, 32)
		check(err)
		return uint32(value)
	case "uint16":
		value, err := strconv.ParseUint(literalValue, 10, 16)
		check(err)
		return uint16(value)
	case "uint8":
		value, err := strconv.ParseUint(literalValue, 10, 8)
		check(err)
		return uint8(value)
	case "byte", "java.lang.Byte":
		// a signed or an unsigned byte, as EcoreFactory EByte
		value, err := strconv.ParseInt(literalValue, 10, 16)
		if err == nil && (value < -128 || value > 255) {
			err = fmt.Errorf("%v is out of the range of a byte", value)
		}
		check(err)
		return byte(value)
	case "char", "java.lang.Character":
		// a code or a character, as EMF and EcoreFactory EChar
		value, err := strconv.ParseInt(literalValue, 10, 32)
		if err != nil {
			if r, size := utf8.DecodeRuneInString(literalValue); size > 0 && r < 256 {
				return byte(r)
			}
		} else if value < 0 || value > 255 {
			err = fmt.Errorf("%v is out of the range of a byte", value)
		} else {
			return byte(value)
		}
		check(err)
	case "rune":
		// a code or a character
		value, err := strconv.ParseInt(literalValue, 10, 32)
		if err != nil {
			if r, size := utf8.DecodeRuneInString(literalValue); size > 0 && r != utf8.RuneError {
				return r
			}
		}
		check(err)
		return rune(value)
	case "*time/time.Time", "*time.Time", "java.util.Date":
		// the layouts of EcoreFactory EDate
		if literalValue == "" {
			return (*time.Time)(nil)
		}
		var err error
		for _, layout := range dateLayouts {
			var t time.Time
			if t, err = time.Parse(layout, literalValue); err == nil {
				return &t
			}
		}
		check(err)
	}

	panic(fmt.Sprintf("data type '%v' (instance type '%v') is not supported", eDataType.GetName(), instanceTypeName))
}

// dateLayouts are the layouts EcoreFactory EDate reads.
var dateLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.000-0700",
	"2006-01-02T15:04:05",
	"2006-01-02T15:04",
	"2006-01-02",
}

// trimJavaWhitespace removes the characters up to U+0020 around literalValue, as Java String.trim:
// EMF reads a float or a double with new Double(String) or Double.valueOf (Float the same), which
// ignore them, and an integer with Integer, which does not.
func trimJavaWhitespace(literalValue string) string {
	return strings.TrimFunc(literalValue, func(r rune) bool { return r <= ' ' })
}

func (eFactory *EFactoryExt) ConvertToString(eDataType EDataType, instanceValue any) string {
	if eFactory.GetEPackage() != eDataType.GetEPackage() {
		panic(fmt.Sprintf("The datatype '%v' is not a valid classifier", eDataType.GetName()))
	}

	// nil is the empty string, as EMF null; a value of another type than the one of the data type
	// is printed, as EMF toString: it does not become a zero value silently
	if instanceValue == nil {
		return ""
	}
	if eEnum, _ := eDataType.(EEnum); eEnum != nil {
		value, ok := instanceValue.(int)
		if !ok {
			return fmt.Sprint(instanceValue)
		}
		result := eEnum.GetEEnumLiteralByValue(value)
		if result == nil {
			panic(fmt.Sprintf("The value '%v' is not a valid enumerator of '%v'", instanceValue, eDataType.GetName()))
		}
		return result.GetLiteral()
	}

	switch getInstanceTypeName(eDataType) {
	case "float64", "java.lang.Double", "double":
		if v, ok := instanceValue.(float64); ok {
			return strconv.FormatFloat(v, 'f', -1, 64)
		}
	case "float32", "java.lang.Float", "float":
		if v, ok := instanceValue.(float32); ok {
			return strconv.FormatFloat(float64(v), 'f', -1, 32)
		}
	case "int", "java.lang.Integer":
		if v, ok := instanceValue.(int); ok {
			return strconv.Itoa(v)
		}
	case "uint64", "com.google.common.primitives.UnsignedLong":
		if v, ok := instanceValue.(uint64); ok {
			return strconv.FormatUint(v, 10)
		}
	case "int64", "java.lang.Long", "java.math.BigInteger", "long":
		if v, ok := instanceValue.(int64); ok {
			return strconv.FormatInt(v, 10)
		}
	case "int32":
		if v, ok := instanceValue.(int32); ok {
			return strconv.FormatInt(int64(v), 10)
		}
	case "int16", "java.lang.Short", "short":
		if v, ok := instanceValue.(int16); ok {
			return strconv.FormatInt(int64(v), 10)
		}
	case "int8":
		if v, ok := instanceValue.(int8); ok {
			return strconv.FormatInt(int64(v), 10)
		}
	case "bool", "java.lang.Boolean", "boolean":
		if v, ok := instanceValue.(bool); ok {
			return strconv.FormatBool(v)
		}
	case "string", "java.lang.String":
	case "byte[]", "[]byte":
		// hexadecimal, as EMF bytesToHexString
		if v, ok := instanceValue.([]byte); ok {
			return strings.ToUpper(hex.EncodeToString(v))
		}
	case "byte", "java.lang.Byte":
		// signed, as EcoreFactory EByte
		if v, ok := instanceValue.(byte); ok {
			return strconv.FormatInt(int64(int8(v)), 10)
		}
	case "char", "java.lang.Character":
		// the code, as EMF
		if v, ok := instanceValue.(byte); ok {
			return strconv.FormatInt(int64(v), 10)
		}
	case "*time/time.Time", "*time.Time", "java.util.Date":
		// as EcoreFactory EDate
		switch v := instanceValue.(type) {
		case *time.Time:
			if v == nil {
				return ""
			}
			return v.UTC().Format("2006-01-02T15:04:05.000Z")
		case time.Time:
			return v.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	}
	// any other value is printed, as EMF toString
	return fmt.Sprint(instanceValue)
}
