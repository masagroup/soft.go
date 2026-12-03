// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package binary

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// firstEcoreObject returns the values of the first object of an input, of the Ecore class name: id 0,
// package 0 (ns uri, no uri), class 0
func firstEcoreObject(name string) []any {
	return []any{0, 0, ecore.NS_URI, -1, 0, name}
}

// newEcoreObject returns the values of a new object of the Ecore class name, of id and class id,
// without features
func newEcoreObject(id int, classID int, name string) []any {
	return []any{id, 0, classID, name, 0}
}

func concat(parts ...[]any) []any {
	values := []any{}
	for _, part := range parts {
		values = append(values, part...)
	}
	return values
}

// an input the metamodel does not allow is an error of DecodeResource and DecodeObject: each one
// panicked (audit G05)
func TestBinaryDecoder_InvalidInput(t *testing.T) {
	for name, test := range map[string]struct {
		object  []any // the values of one object
		message string
	}{
		"abstract class": {
			concat(firstEcoreObject("EClassifier"), []any{0}),
			"is abstract",
		},
		"derived list": {
			concat(firstEcoreObject("EClass"), []any{1, "eAllAttributes", 1}, newEcoreObject(1, 1, "EAttribute"), []any{0}),
			"it is not saved",
		},
		"derived attribute": {
			concat(firstEcoreObject("EAttribute"), []any{1, "many", true, 0}),
			"it is not saved",
		},
		"container without its containment": {
			concat(firstEcoreObject("EClass"), []any{1, "ePackage"}, newEcoreObject(1, 1, "EAnnotation"), []any{0}),
			"it is not saved",
		},
		"object of another class in a list": {
			concat(firstEcoreObject("EPackage"), []any{1, "eClassifiers", 1}, newEcoreObject(1, 1, "EAnnotation"), []any{0}),
			"is not a 'EClassifier'",
		},
		// a class found valid for a feature is not checked again: the next one still is
		"object of another class after a valid one in a list": {
			concat(firstEcoreObject("EPackage"), []any{1, "eClassifiers", 2}, newEcoreObject(1, 1, "EClass"), newEcoreObject(2, 2, "EAnnotation"), []any{0}),
			"is not a 'EClassifier'",
		},
		"object of another class in a map": {
			concat(firstEcoreObject("EAnnotation"), []any{1, "details", 1}, newEcoreObject(1, 1, "EClass"), []any{0}),
			"is not a 'EStringToStringMapEntry'",
		},
		"object of another class in super types": {
			concat(firstEcoreObject("EClass"), []any{1, "eSuperTypes", 1}, newEcoreObject(1, 1, "EPackage"), []any{0}),
			"is not a 'EClass'",
		},
		"nil in a map": {
			concat(firstEcoreObject("EAnnotation"), []any{1, "details", 1, -1, 0}),
			"a list holds no nil",
		},
		"unknown package without uri": {
			[]any{0, 0, "i", -1},
			"unable to find package 'i'",
		},
		"invalid proxy uri": {
			concat(firstEcoreObject("EClass"), []any{-2, 0, "%zz://[::1:bad uri", "", 0}),
			"invalid uri",
		},
	} {
		t.Run(name, func(t *testing.T) {
			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///invalid.bin"))
			require.NotPanics(t, func() {
				NewDecoder(eResource, bytes.NewReader(encodeValues(t, append([]any{1}, test.object...)...)), nil).DecodeResource()
			})
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), test.message)

			eResource = ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///invalid.bin"))
			var err error
			require.NotPanics(t, func() {
				_, err = NewDecoder(eResource, bytes.NewReader(encodeValues(t, test.object...)), nil).DecodeObject()
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.message)
		})
	}
}

// the roots of a resource are not nil, and each one is given once: a nil root was added to the
// contents, a root given twice was added once (audit G08)
func TestBinaryDecoder_InvalidRoots(t *testing.T) {
	for name, test := range map[string]struct {
		values  []any
		message string
	}{
		"nil root": {
			[]any{1, -1},
			"invalid root 0: a resource holds no nil",
		},
		"nil root after a root": {
			concat([]any{2}, firstEcoreObject("EPackage"), []any{0, -1}),
			"invalid root 1: a resource holds no nil",
		},
		"root twice": {
			concat([]any{2}, firstEcoreObject("EPackage"), []any{0, 0}),
			"invalid root 1: an object of class 'EPackage' is already a root",
		},
	} {
		t.Run(name, func(t *testing.T) {
			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///invalid.bin"))
			NewDecoder(eResource, bytes.NewReader(encodeValues(t, test.values...)), nil).DecodeResource()
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Equal(t, test.message, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage())
			assert.True(t, eResource.GetContents().Empty())
		})
	}

	// a root referenced by a root before it is decoded inside that root, and given by its id in the
	// roots: the super type of the class is a new object (id 1) of the known class 0, EClass
	values := concat([]any{2}, firstEcoreObject("EClass"), []any{1, "eSuperTypes", 1, 1, 0, 0, 0, 0, 1})
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///valid.bin"))
	NewDecoder(eResource, bytes.NewReader(encodeValues(t, values...)), nil).DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.Equal(t, 2, eResource.GetContents().Size())
	eClass := eResource.GetContents().Get(0).(ecore.EClass)
	assert.Equal(t, eResource.GetContents().Get(1), eClass.GetESuperTypes().Get(0))
}
