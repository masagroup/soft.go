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
	"github.com/stretchr/testify/mock"
)

func TestEReferenceExt_GetEReferenceType(t *testing.T) {
	r := newEReferenceExt()
	mockType := NewMockEClass(t)
	mockType.EXPECT().EIsProxy().Return(false).Once()
	r.SetEType(mockType)
	assert.Equal(t, mockType, r.GetEReferenceType())
	mock.AssertExpectationsForObjects(t, mockType)
}

func TestEReferenceExt_basicGetEReferenceType(t *testing.T) {
	r := newEReferenceExt()
	mockType := NewMockEClass(t)
	r.SetEType(mockType)
	assert.Equal(t, mockType, r.basicGetEReferenceType())
	mock.AssertExpectationsForObjects(t, mockType)
}

func TestEReferenceExt_GetEReferenceTypeConcurrent(t *testing.T) {
	r := newEReferenceExt()
	want := newEClassExt()
	r.SetEType(want)

	var group sync.WaitGroup
	for range 100 {
		group.Add(1)
		go func() {
			defer group.Done()
			assert.Same(t, want, r.GetEReferenceType())
		}()
	}
	group.Wait()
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
