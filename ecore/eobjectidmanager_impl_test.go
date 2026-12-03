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

	"github.com/stretchr/testify/assert"
)

func createMockEObjectWithID(t *testing.T, id string) *MockEObject {
	mockObject := NewMockEObject(t)
	mockClass := NewMockEClass(t)
	mockAttribute := NewMockEAttribute(t)
	mockObject.EXPECT().EClass().Return(mockClass)
	mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute)
	if len(id) > 0 {
		mockObject.EXPECT().EIsSet(mockAttribute).Return(true)

		mockDataType := NewMockEDataType(t)
		mockPackage := NewMockEPackage(t)
		mockFactory := NewMockEFactory(t)
		mockObject.EXPECT().EGet(mockAttribute).Return(id)
		mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType)
		mockDataType.EXPECT().GetEPackage().Return(mockPackage)
		mockPackage.EXPECT().GetEFactoryInstance().Return(mockFactory)
		mockFactory.EXPECT().ConvertToString(mockDataType, id).Return(id)

	} else {
		mockObject.EXPECT().EIsSet(mockAttribute).Return(false)
	}
	return mockObject
}

func TestEObjectIDManagerImplRegisterNoID(t *testing.T) {
	m := NewEObjectIDManagerImpl()
	mockObject := createMockEObjectWithID(t, "")
	m.Register(mockObject)
	assert.Nil(t, m.GetID(mockObject))
}

func TestEObjectIDManagerImplRegisterWithID(t *testing.T) {
	m := NewEObjectIDManagerImpl()
	mockObject := createMockEObjectWithID(t, "id")
	m.Register(mockObject)
	assert.Equal(t, "id", m.GetID(mockObject))
}

func TestEObjectIDManagerImplUnRegisterWithID(t *testing.T) {
	m := NewEObjectIDManagerImpl()
	mockObject := createMockEObjectWithID(t, "id")
	m.Register(mockObject)
	assert.Equal(t, "id", m.GetID(mockObject))
	m.UnRegister(mockObject)
	assert.Nil(t, m.GetID(mockObject))
	assert.Equal(t, "id", m.GetDetachedID(mockObject))
}

func TestEObjectIDManagerSetID(t *testing.T) {
	m := NewEObjectIDManagerImpl()
	ids := newIDModel(0)
	o := ids.pkg.GetEFactoryInstance().Create(ids.item)

	// set object id
	assert.Nil(t, m.SetID(o, "id1"))
	assert.Equal(t, "id1", o.EGet(ids.id))
	assert.Equal(t, "id1", m.GetID(o))
	assert.Equal(t, o, m.GetEObject("id1"))

	// reset object id
	assert.Nil(t, m.SetID(o, nil))
	assert.False(t, o.EIsSet(ids.id))
	assert.Nil(t, m.GetID(o))
	assert.Nil(t, m.GetEObject("id1"))

	// error
	assert.NotNil(t, m.SetID(o, 1))
}

func TestEObjectIDManagerGetEObjectInvalidID(t *testing.T) {
	m := NewEObjectIDManagerImpl()
	assert.Nil(t, m.GetEObject(1))
}

func TestEObjectIDManagerClear(t *testing.T) {
	m := NewEObjectIDManagerImpl()
	o := NewMockEObject(t)
	m.Clear()
	assert.Nil(t, m.GetID(o))
}

// A resource with an EObjectIDManagerImpl finds its objects by their current intrinsic ids, as a
// resource without manager, and as EMF's XMLResourceImpl.getEObjectByID, which falls back to the
// id attributes when its map misses: the manager read the id at attach only, so an object given
// its id after its attach was not found, a renamed one was found by its old id only, and removing
// one of two objects of the same id lost the other. SetID on an object without id attribute
// returns an error instead of panicking (audit D08).
func TestEObjectIDManagerImplFollowsTheIDs(t *testing.T) {
	m := newIDModel(0)
	manager := NewEObjectIDManagerImpl()
	m.resource.SetObjectIDManager(manager)

	a := m.pkg.GetEFactoryInstance().Create(m.item)
	m.resource.GetContents().Add(a)
	a.ESet(m.id, "a")
	assert.Same(t, a, m.resource.GetEObject("a"), "id set after the attach")
	assert.Same(t, a, m.resource.GetEObject(m.resource.GetURIFragment(a)))

	b := m.add("b")
	b.ESet(m.id, "b2")
	assert.Same(t, b, m.resource.GetEObject("b2"), "new id")
	assert.Nil(t, m.resource.GetEObject("b"), "old id")
	assert.Equal(t, "b2", manager.GetID(b))
	assert.Nil(t, manager.GetEObject("b"))

	c1 := m.add("c")
	c2 := m.add("c")
	m.resource.GetContents().Remove(c2)
	assert.Same(t, c1, m.resource.GetEObject("c"), "the other object of the id")
	c3 := m.add("c")
	m.resource.GetContents().Remove(c1)
	assert.Same(t, c3, m.resource.GetEObject("c"), "the other object of the id")

	named := GetFactory().CreateEClass()
	named.SetName("Named")
	o := NewDynamicEObjectImpl()
	o.SetEClass(named)
	assert.NotPanics(t, func() {
		assert.Error(t, manager.SetID(o, "x"))
	})
}
