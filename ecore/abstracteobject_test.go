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

// A static feature that the generated ESetFromID or EUnsetFromID of a class does not handle, an
// unchangeable feature such as the package of a classifier or the derived attributes of a class,
// panics: it recursed between ESet and ESetFromID until the stack overflowed, a fatal error no
// recover catches. A malformed XMI document setting such a feature crashed the process decoding it.
func TestAbstractEObject_UnhandledStaticFeature(t *testing.T) {
	ePackage := GetPackage()
	for name, feature := range map[string]EStructuralFeature{
		"ePackage":       ePackage.GetEClassifier_EPackage(),
		"eAllAttributes": ePackage.GetEClass_EAllAttributes(),
	} {
		t.Run(name, func(t *testing.T) {
			eClass := GetFactory().CreateEClass()
			assert.PanicsWithValue(t, "The feature '"+feature.GetName()+"' cannot be set", func() {
				eClass.ESet(feature, nil)
			})
			assert.PanicsWithValue(t, "The feature '"+feature.GetName()+"' cannot be unset", func() {
				eClass.EUnset(feature)
			})
		})
	}
}

func TestMultipleInheritance_DerivedFeatureID(t *testing.T) {
	m := newMultipleInheritanceModel(t)
	o := m.eFactory.Create(m.c).(EObjectInternal)
	// the ID in a super type other than the first one is converted into the ID in C
	assert.Equal(t, m.cLinksID, o.EDerivedFeatureID(m.b, m.bLinksID))
	assert.Equal(t, m.c.GetFeatureID(m.fa), o.EDerivedFeatureID(m.a, m.a.GetFeatureID(m.fa)))
	assert.Equal(t, m.cLinksID, o.EDerivedFeatureID(m.c, m.cLinksID))
	// a class which is not a super type: unchanged
	assert.Equal(t, 0, o.EDerivedFeatureID(m.item, 0))
}

func TestMultipleInheritance_ContainerWithOpposite(t *testing.T) {
	m := newMultipleInheritanceModel(t)
	o := m.eFactory.Create(m.c)
	part := m.eFactory.Create(m.item)
	o.EGet(m.parts).(EList).Add(part)
	assert.Equal(t, o, part.EContainer())
	assert.Equal(t, o, part.EGet(m.whole))

	// moving the part removes it from the containment of its container, through the opposite of
	// its container feature: the ID of parts in C is not its ID in B
	other := m.eFactory.Create(m.c)
	other.EGet(m.parts).(EList).Add(part)
	assert.Equal(t, other, part.EContainer())
	assert.False(t, o.EGet(m.parts).(EList).Contains(part))
	assert.True(t, other.EGet(m.parts).(EList).Contains(part))

	// from the side of the part
	part.ESet(m.whole, o)
	assert.Equal(t, o, part.EContainer())
	assert.False(t, other.EGet(m.parts).(EList).Contains(part))
	assert.True(t, o.EGet(m.parts).(EList).Contains(part))
}

func TestContainmentFeature_ContainerWithOpposite(t *testing.T) {
	m := newMultipleInheritanceModel(t)
	for _, eClass := range []EClass{m.b, m.c} {
		o := m.eFactory.Create(eClass)
		part := m.eFactory.Create(m.item)
		o.EGet(m.parts).(EList).Add(part)
		// the containment feature is on the side of the container, the containing feature too
		assert.Equal(t, m.parts, part.EContainmentFeature())
		assert.Equal(t, m.parts, part.EContainingFeature())

		other := m.eFactory.Create(eClass)
		part.ESet(m.whole, other)
		assert.Equal(t, m.parts, part.EContainmentFeature())
		assert.Equal(t, m.parts, part.EContainingFeature())
	}
}

// A generated container setter refuses the object itself or one of its contents as container, as
// EMF ("Recursive containment not allowed"): the containment hierarchy keeps no cycle.
func TestEAnnotationSetEModelElementRecursiveContainment(t *testing.T) {
	factory := GetFactory()
	annotation := factory.CreateEAnnotation()
	eClass := factory.CreateEClass()
	annotation.GetContents().Add(eClass)

	assert.PanicsWithValue(t, "recursive containment not allowed: the new container is contained by the object", func() {
		annotation.SetEModelElement(eClass)
	})
	assert.Nil(t, annotation.GetEModelElement())
	assert.Equal(t, annotation, eClass.EContainer())

	// another model element is a valid container
	other := factory.CreateEClass()
	annotation.SetEModelElement(other)
	assert.Equal(t, other, annotation.GetEModelElement())
	assert.True(t, other.GetEAnnotations().Contains(annotation))
}

// Resolving a proxy container notifies a RESOLVE only for a container reference of the object (a
// containment with an opposite), as EMF: a containment without opposite has no feature of the
// object to notify (audit A11).
func TestEContainer_ResolveProxyNotification(t *testing.T) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	for _, name := range []string{"first", "second"} {
		kids := GetFactory().CreateEReference()
		kids.SetName(name)
		kids.SetEType(node)
		kids.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		kids.SetContainment(true)
		node.GetEStructuralFeatures().Add(kids)
	}
	resourceSet := NewEResourceSetImpl()
	resource := resourceSet.CreateResource(NewURI("file:///container.xml"))
	container := NewDynamicEObjectImpl()
	container.SetEClass(node)
	resource.GetContents().Add(container)

	for _, featureID := range []int{0, 1} {
		proxy := NewDynamicEObjectImpl()
		proxy.SetEClass(node)
		proxy.ESetProxyURI(NewURI("file:///container.xml#/"))
		o := NewDynamicEObjectImpl()
		o.SetEClass(node)
		o.ESetInternalResource(resource)
		o.ESetInternalContainer(proxy, EOPPOSITE_FEATURE_BASE-featureID)
		adapter := &recordingTestAdapter{}
		o.EAdapters().Add(adapter)

		assert.Equal(t, container, o.EContainer())
		assert.Empty(t, adapter.notifications, "containment feature %d", featureID)
	}
}

// A dynamic single reference with an inverse set to its current value notifies the "touch" SET,
// as EMF's InternalSettingDelegateSingleEObject.dynamicSet and the dynamic attributes (audit A14).
func TestESet_DynamicSingleReferenceSameValue(t *testing.T) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	child := GetFactory().CreateEReference()
	child.SetName("child")
	child.SetEType(node)
	child.SetContainment(true)
	node.GetEStructuralFeatures().Add(child)
	friend := GetFactory().CreateEReference()
	friend.SetName("friend")
	friend.SetEType(node)
	friend.SetEOpposite(friend)
	node.GetEStructuralFeatures().Add(friend)

	for _, reference := range []EReference{child, friend} {
		o := NewDynamicEObjectImpl()
		o.SetEClass(node)
		value := NewDynamicEObjectImpl()
		value.SetEClass(node)
		o.ESet(reference, value)
		adapter := &recordingTestAdapter{}
		o.EAdapters().Add(adapter)

		o.ESet(reference, value)
		if assert.Len(t, adapter.notifications, 1, reference.GetName()) {
			n := adapter.notifications[0]
			assert.Equal(t, SET, n.GetEventType())
			assert.Equal(t, reference, n.GetFeature())
			assert.Equal(t, value, n.GetOldValue())
			assert.Equal(t, value, n.GetNewValue())
		}
		assert.Equal(t, value, o.EGet(reference))
	}
}
