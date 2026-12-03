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

// the proxy type of an attribute is resolved by concurrent readers: GetEType wrote the type it
// resolved while the others read it, a data race the race detector reports, on a metamodel read by
// many goroutines once loaded
func TestETypedElement_GetETypeResolvedConcurrently(t *testing.T) {
	for range 20 {
		proxy := GetFactory().CreateEDataType()
		proxy.(EObjectInternal).ESetProxyURI(NewURI("http://www.eclipse.org/emf/2002/Ecore#//EString"))
		attribute := GetFactory().CreateEAttribute()
		attribute.SetName("name")
		attribute.SetEType(proxy)

		types := make([]EClassifier, 8)
		var group sync.WaitGroup
		for g := range types {
			group.Go(func() {
				types[g] = attribute.GetEType()
				_ = attribute.(EObjectInternal).EGetFromID(ETYPED_ELEMENT__ETYPE, false)
				_ = attribute.(EObjectInternal).EIsSetFromID(ETYPED_ELEMENT__ETYPE)
			})
		}
		group.Wait()
		for _, eType := range types {
			assert.Same(t, GetPackage().GetEString(), eType)
		}
		assert.Same(t, GetPackage().GetEString(), attribute.(EObjectInternal).EGetFromID(ETYPED_ELEMENT__ETYPE, false))
		assert.True(t, attribute.IsSetEType())
	}
}

// the proxy opposite of a reference is resolved by concurrent readers, as the type of a typed element
func TestEReference_GetEOppositeResolvedConcurrently(t *testing.T) {
	opposite := GetPackage().GetEClass_EOperations()
	for range 20 {
		proxy := GetFactory().CreateEReference()
		proxy.(EObjectInternal).ESetProxyURI(NewURI("http://www.eclipse.org/emf/2002/Ecore#//EClass/eOperations"))
		reference := GetFactory().CreateEReference()
		reference.SetName("eContainingClass")
		reference.SetEOpposite(proxy)

		opposites := make([]EReference, 8)
		var group sync.WaitGroup
		for g := range opposites {
			group.Go(func() {
				opposites[g] = reference.GetEOpposite()
				_ = reference.(EObjectInternal).EGetFromID(EREFERENCE__EOPPOSITE, false)
				_ = reference.(EObjectInternal).EIsSetFromID(EREFERENCE__EOPPOSITE)
				_ = reference.IsContainer()
			})
		}
		group.Wait()
		for _, eOpposite := range opposites {
			assert.Same(t, opposite, eOpposite)
		}
		assert.Same(t, opposite, reference.(EObjectInternal).EGetFromID(EREFERENCE__EOPPOSITE, false))
		reference.SetEOpposite(nil)
		assert.False(t, reference.(EObjectInternal).EIsSetFromID(EREFERENCE__EOPPOSITE))
	}
}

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
