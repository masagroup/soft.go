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
	"fmt"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// packageWithClasses returns the values of an input: a package whose eClassifiers holds n new
// classes named c1 to cn, then eClassifiers again with the classes of ids again, if not nil
func packageWithClasses(n int, again ...int) []any {
	values := append([]any{1}, firstEPackage...)
	// feature 1 "eClassifiers": n new classes (id, package 0, class 1, "EClass" the first time),
	// with their feature 1 "name" (named the first time)
	values = append(values, 1, "eClassifiers", n)
	for i := 1; i <= n; i++ {
		values = append(values, i, 0, 1)
		if i == 1 {
			values = append(values, "EClass", 1, "name")
		} else {
			values = append(values, 1)
		}
		values = append(values, fmt.Sprintf("c%d", i), 0)
	}
	// feature 1 again, with the classes decoded before
	if again != nil {
		values = append(values, 1, len(again))
		for _, id := range again {
			values = append(values, id)
		}
	}
	// end of the features of the package
	return append(values, 0)
}

func decodeValues(t *testing.T, values []any) ecore.EResource {
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///list.bin"))
	NewDecoder(eResource, bytes.NewReader(encodeValues(t, values...)), nil).DecodeResource()
	return eResource
}

// a list feature given again with values the list does not hold all is refused: it panicked in
// list.Move with a negative index (audit G04)
func TestBinaryDecoder_ListAgainWithOtherValues(t *testing.T) {
	for name, again := range map[string][]int{
		"fewer":  {1},
		"none":   {},
		"others": {2, 3},
	} {
		t.Run(name, func(t *testing.T) {
			eResource := decodeValues(t, packageWithClasses(3, again...))
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "invalid list")
		})
	}
}

// classNames returns the names of the classes of the package of eResource
func classNames(eResource ecore.EResource) []string {
	names := []string{}
	for eClassifier := range eResource.GetContents().Get(0).(ecore.EPackage).GetEClassifiers().All() {
		names = append(names, eClassifier.(ecore.EClassifier).GetName())
	}
	return names
}

// a list feature given again with the same values in another order takes that order
func TestBinaryDecoder_ListAgainInAnotherOrder(t *testing.T) {
	eResource := decodeValues(t, packageWithClasses(4, 3, 1, 4, 2))
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, []string{"c3", "c1", "c4", "c2"}, classNames(eResource))
}
