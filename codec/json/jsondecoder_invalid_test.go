// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package json

import (
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a model the metamodel does not allow is an error of DecodeResource and DecodeObject: each one
// panicked (audit G07)
func TestJSONDecoder_InvalidModel(t *testing.T) {
	for name, test := range map[string]struct {
		data, message string
		objectMessage string // the error of DecodeObject, if not message
	}{
		"abstract class": {
			`{"eClass":"E EClassifier"}`,
			"Abstract class 'EClassifier'",
			"",
		},
		"object of another class in a list": {
			`{"eClass":"E EPackage","eClassifiers":[{"eClass":"E EAnnotation"}]}`,
			"Invalid type: an object of class 'EAnnotation' is not a 'EClassifier'",
			"",
		},
		"reference to an object of another class": {
			`{"eClass":"E EPackage","eClassifiers":[{"eClass":"E EClass","eSuperTypes":[{"eRef":"#/"}]}]}`,
			"Invalid type: an object of class 'EPackage' is not a 'EClass'",
			// the object decoded alone is in no resource: "#/" is not found
			"Unresolved reference '/'",
		},
		"proxy of another class": {
			`{"eClass":"E EClass","eSuperTypes":[{"eClass":"E EPackage","eRef":"x.json#/"}]}`,
			"Invalid type: an object of class 'EPackage' is not a 'EClass'",
			"",
		},
		"object of another class in a map": {
			`{"eClass":"E EAnnotation","details":[{"eClass":"E EClass"}]}`,
			"Invalid type: an object of class 'EClass' is not a 'EStringToStringMapEntry'",
			"",
		},
	} {
		data := strings.ReplaceAll(test.data, "E ", ecore.NS_URI+"#//")
		t.Run(name, func(t *testing.T) {
			eResource := newJSONResource(ecore.NewURI("invalid.json"), nil)
			require.NotPanics(t, func() { decode(eResource, data, nil) })
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Contains(t, diagnosticError(eResource.GetErrors()), test.message)

			eResource = newJSONResource(ecore.NewURI("invalid.json"), nil)
			var err error
			require.NotPanics(t, func() {
				_, err = NewDecoder(eResource, strings.NewReader(data), nil).DecodeObject()
			})
			require.Error(t, err)
			if test.objectMessage == "" {
				test.objectMessage = test.message
			}
			assert.Contains(t, err.Error(), test.objectMessage)
		})
	}
}
