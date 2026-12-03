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
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// the proxy classifier of a generic type is resolved by concurrent readers, as the type of a typed
// element
func TestEGenericType_GetEClassifierResolvedConcurrently(t *testing.T) {
	for range 20 {
		proxy := GetFactory().CreateEDataType()
		proxy.(EObjectInternal).ESetProxyURI(NewURI("http://www.eclipse.org/emf/2002/Ecore#//EString"))
		genericType := GetFactory().CreateEGenericType()
		genericType.SetEClassifier(proxy)

		classifiers := make([]EClassifier, 8)
		var group sync.WaitGroup
		for g := range classifiers {
			group.Go(func() {
				classifiers[g] = genericType.GetEClassifier()
				_ = genericType.(EObjectInternal).EGetFromID(EGENERIC_TYPE__ECLASSIFIER, false)
				_ = genericType.(EObjectInternal).EIsSetFromID(EGENERIC_TYPE__ECLASSIFIER)
			})
		}
		group.Wait()
		for _, eClassifier := range classifiers {
			assert.Same(t, GetPackage().GetEString(), eClassifier)
		}
		assert.Same(t, GetPackage().GetEString(), genericType.(EObjectInternal).EGetFromID(EGENERIC_TYPE__ECLASSIFIER, false))
		genericType.SetEClassifier(nil)
		assert.False(t, genericType.(EObjectInternal).EIsSetFromID(EGENERIC_TYPE__ECLASSIFIER))
	}
}
