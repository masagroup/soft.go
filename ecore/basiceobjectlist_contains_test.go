// *****************************************************************************
// Copyright(c) 2026 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// containsModel is a dynamic model: an Owner holds Items in a containment without opposite
// (items), in a containment with an opposite (children / parent), and refers to Items in a
// reference with a single valued opposite (followers / followed) and in a reference without
// opposite (refs). All the references resolve proxies, the default.
type containsModel struct {
	ownerClass EClass
	itemClass  EClass
	items      EReference
	children   EReference
	followers  EReference
	refs       EReference
}

func newContainsModel() *containsModel {
	factory := GetFactory()
	m := &containsModel{}
	ePackage := factory.CreateEPackage()
	ePackage.SetName("contains")
	ePackage.SetNsURI("http://contains")
	m.itemClass = factory.CreateEClass()
	m.itemClass.SetName("Item")
	m.ownerClass = factory.CreateEClass()
	m.ownerClass.SetName("Owner")
	newReference := func(eClass EClass, name string, eType EClass, many, containment bool) EReference {
		reference := factory.CreateEReference()
		reference.SetName(name)
		reference.SetEType(eType)
		reference.SetContainment(containment)
		if many {
			reference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(reference)
		return reference
	}
	m.items = newReference(m.ownerClass, "items", m.itemClass, true, true)
	m.children = newReference(m.ownerClass, "children", m.itemClass, true, true)
	parent := newReference(m.itemClass, "parent", m.ownerClass, false, false)
	m.children.SetEOpposite(parent)
	parent.SetEOpposite(m.children)
	m.followers = newReference(m.ownerClass, "followers", m.itemClass, true, false)
	followed := newReference(m.itemClass, "followed", m.ownerClass, false, false)
	m.followers.SetEOpposite(followed)
	followed.SetEOpposite(m.followers)
	m.refs = newReference(m.ownerClass, "refs", m.itemClass, true, false)
	ePackage.GetEClassifiers().AddAll(NewImmutableEList([]any{m.itemClass, m.ownerClass}))
	ePackage.SetEFactoryInstance(factory.CreateEFactory())
	return m
}

func (m *containsModel) newOwner() EObject {
	return m.ownerClass.GetEPackage().GetEFactoryInstance().Create(m.ownerClass)
}

func (m *containsModel) newItems(n int) []EObject {
	factory := m.itemClass.GetEPackage().GetEFactoryInstance()
	items := make([]EObject, n)
	for i := range items {
		items[i] = factory.Create(m.itemClass)
	}
	return items
}

// BenchmarkBasicEObjectListAdd adds n new objects one by one with Add to a list of each kind: Add
// first checks the object is not in the list (Contains).
func BenchmarkBasicEObjectListAdd(b *testing.B) {
	m := newContainsModel()
	for _, reference := range []EReference{m.items, m.children, m.followers, m.refs} {
		for _, n := range []int{10000} {
			b.Run(fmt.Sprintf("%s/n=%d", reference.GetName(), n), func(b *testing.B) {
				for range b.N {
					b.StopTimer()
					owner := m.newOwner()
					items := m.newItems(n)
					list := owner.EGet(reference).(EList)
					b.StartTimer()
					for _, item := range items {
						list.Add(item)
					}
				}
			})
		}
	}
}

// newScannedObjects returns n objects to fill a list with AddUnique: a scan of the list calls
// EIsProxy on them, which they do not expect.
func newScannedObjects(t *testing.T, owner EObject, inverseFeatureID int, n int) []any {
	objects := make([]any, n)
	for i := range objects {
		object := NewMockEObjectInternal(t)
		object.EXPECT().EInverseAdd(owner, inverseFeatureID, nil, nil).Return(nil).Once()
		objects[i] = object
	}
	return objects
}

func TestBasicEObjectListContainsContainmentWithoutScan(t *testing.T) {
	GetPackage()
	mockOwner := NewMockEObjectInternal(t)
	mockOwner.EXPECT().EDeliver().Return(false)
	// containment without opposite of feature 1, with proxies: the objects have the container
	// feature ID EOPPOSITE_FEATURE_BASE - 1
	list := NewBasicEObjectList(mockOwner, 1, -1, true, true, false, true, false)
	for _, object := range newScannedObjects(t, mockOwner, EOPPOSITE_FEATURE_BASE-1, 5) {
		list.AddUnique(object)
	}

	contained := NewMockEObjectInternal(t)
	contained.EXPECT().EInternalContainer().Return(mockOwner)
	contained.EXPECT().EInternalContainerFeatureID().Return(EOPPOSITE_FEATURE_BASE - 1)
	assert.True(t, list.Contains(contained))
	assert.False(t, list.Add(contained))

	inOtherFeature := NewMockEObjectInternal(t)
	inOtherFeature.EXPECT().EInternalContainer().Return(mockOwner)
	inOtherFeature.EXPECT().EInternalContainerFeatureID().Return(EOPPOSITE_FEATURE_BASE - 2)
	assert.False(t, list.Contains(inOtherFeature))

	otherContainer := NewMockEObjectInternal(t)
	otherContainer.EXPECT().EIsProxy().Return(false)
	inOtherContainer := NewMockEObjectInternal(t)
	inOtherContainer.EXPECT().EInternalContainer().Return(otherContainer)
	assert.False(t, list.Contains(inOtherContainer))

	notContained := NewMockEObjectInternal(t)
	notContained.EXPECT().EInternalContainer().Return(nil)
	notContained.EXPECT().EInternalResource().Return(nil)
	assert.False(t, list.Contains(notContained))
}

func TestBasicEObjectListContainsSingleOppositeWithoutScan(t *testing.T) {
	GetPackage()
	mockOwner := NewMockEObjectInternal(t)
	mockOwner.EXPECT().EDeliver().Return(false)
	// reference of feature 1 whose single valued opposite has the ID 2, with proxies
	mockOpposite := NewMockEReference(t)
	mockOpposite.EXPECT().IsMany().Return(false)
	list := NewBasicEObjectList(mockOwner, 1, 2, false, true, true, true, false)
	list.oppositeReference = mockOpposite
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(2)
	for _, object := range newScannedObjects(t, mockOwner, 2, 5) {
		object.(*MockEObjectInternal).EXPECT().EClass().Return(mockClass).Maybe()
		list.AddUnique(object)
	}

	newObject := func(opposite any) *MockEObjectInternal {
		object := NewMockEObjectInternal(t)
		object.EXPECT().EClass().Return(mockClass)
		object.EXPECT().EGetFromID(2, false).Return(opposite)
		return object
	}
	referencing := newObject(mockOwner)
	assert.True(t, list.Contains(referencing))
	assert.False(t, list.Add(referencing))

	assert.False(t, list.Contains(newObject(nil)))

	other := NewMockEObjectInternal(t)
	other.EXPECT().EIsProxy().Return(false)
	assert.False(t, list.Contains(newObject(other)))
}

// TestBasicEObjectListAddContainsDynamic checks Add and Contains of each kind of list of a dynamic
// model past 4 elements: an element is found, an element of another owner is not and is added.
func TestBasicEObjectListAddContainsDynamic(t *testing.T) {
	m := newContainsModel()
	for _, reference := range []EReference{m.items, m.children, m.followers, m.refs} {
		t.Run(reference.GetName(), func(t *testing.T) {
			owner := m.newOwner()
			other := m.newOwner()
			list := owner.EGet(reference).(EList)
			otherList := other.EGet(reference).(EList)
			items := m.newItems(10)
			for _, item := range items {
				assert.True(t, list.Add(item))
			}
			otherItems := m.newItems(10)
			for _, item := range otherItems {
				assert.True(t, otherList.Add(item))
			}
			for _, item := range items {
				assert.True(t, list.Contains(item))
				assert.False(t, list.Add(item))
				assert.False(t, otherList.Contains(item))
			}
			assert.Equal(t, 10, list.Size())

			// an item of the other owner is added: it moves when the list is a containment or
			// has a single valued opposite
			moved := otherItems[3]
			assert.False(t, list.Contains(moved))
			assert.True(t, list.Add(moved))
			assert.True(t, list.Contains(moved))
			assert.Equal(t, 11, list.Size())
			if reference != m.refs {
				assert.False(t, otherList.Contains(moved))
				assert.Equal(t, 9, otherList.Size())
			}
			// an item of the other feature of the owner is not in the list
			if reference == m.items || reference == m.children {
				otherFeature := m.items
				if reference == m.items {
					otherFeature = m.children
				}
				inOtherFeature := m.newItems(1)[0]
				owner.EGet(otherFeature).(EList).Add(inOtherFeature)
				assert.False(t, list.Contains(inOtherFeature))
			}
		})
	}
}

// TestBasicEObjectListAddContainsGenerated checks Contains of the containment lists with opposite of
// the generated ecore classes past 4 elements.
func TestBasicEObjectListAddContainsGenerated(t *testing.T) {
	factory := GetFactory()
	ePackage := factory.CreateEPackage()
	otherPackage := factory.CreateEPackage()
	classes := make([]EClass, 6)
	for i := range classes {
		classes[i] = factory.CreateEClass()
		assert.True(t, ePackage.GetEClassifiers().Add(classes[i]))
		attribute := factory.CreateEAttribute()
		classes[i].GetEStructuralFeatures().Add(attribute)
	}
	otherClass := factory.CreateEClass()
	otherPackage.GetEClassifiers().Add(otherClass)
	for _, eClass := range classes {
		assert.True(t, ePackage.GetEClassifiers().Contains(eClass))
		assert.False(t, ePackage.GetEClassifiers().Add(eClass))
		assert.False(t, otherPackage.GetEClassifiers().Contains(eClass))
	}
	assert.False(t, ePackage.GetEClassifiers().Contains(otherClass))
	assert.True(t, ePackage.GetEClassifiers().Add(otherClass))
	assert.True(t, ePackage.GetEClassifiers().Contains(otherClass))
	assert.False(t, otherPackage.GetEClassifiers().Contains(otherClass))
	assert.Equal(t, 7, ePackage.GetEClassifiers().Size())
}
