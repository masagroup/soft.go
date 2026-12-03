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
	"github.com/stretchr/testify/require"
)

func TestDynamicEObjectConstructor(t *testing.T) {
	o := NewDynamicEObjectImpl()
	assert.NotNil(t, o)
	assert.Equal(t, GetPackage().GetEObject(), o.EClass())
}

func TestDynamicEObject_EClass(t *testing.T) {
	o := NewDynamicEObjectImpl()
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(0).Once()
	o.SetEClass(mockClass)
	assert.Equal(t, mockClass, o.EClass())
}

func TestDynamicEObject_MockEClass(t *testing.T) {
	o := NewDynamicEObjectImpl()
	c1 := GetFactory().CreateEClass()
	c2 := GetFactory().CreateEClass()
	o.SetEClass(c1)
	assert.Equal(t, c1, o.EClass())

	o.SetEClass(c2)
	assert.Equal(t, c2, o.EClass())
}

func TestDynamicEObject_GetSet(t *testing.T) {
	o := NewDynamicEObjectImpl()
	c := GetFactory().CreateEClass()
	f := GetFactory().CreateEAttribute()
	c.GetEStructuralFeatures().Add(f)

	o.SetEClass(c)
	assert.Equal(t, c, o.EClass())
	assert.Nil(t, o.EGet(f))

	o.ESet(f, 1)
	assert.Equal(t, 1, o.EGet(f))
}

func TestDynamicEObject_Unset(t *testing.T) {
	o := NewDynamicEObjectImpl()
	c := GetFactory().CreateEClass()
	f := GetFactory().CreateEAttribute()
	c.GetEStructuralFeatures().Add(f)

	o.SetEClass(c)
	assert.Equal(t, c, o.EClass())
	assert.Nil(t, o.EGet(f))

	o.ESet(f, 1)
	assert.Equal(t, 1, o.EGet(f))

	o.EUnset(f)
	assert.Nil(t, o.EGet(f))
}

func TestDynamicEObject_Container(t *testing.T) {
	r1 := GetFactory().CreateEReference()
	r1.SetContainment(true)
	r1.SetName("ref")

	r2 := GetFactory().CreateEReference()
	r2.SetName("parent")
	r2.SetEOpposite(r1)

	c1 := GetFactory().CreateEClass()
	c1.GetEStructuralFeatures().Add(r1)

	c2 := GetFactory().CreateEClass()
	c2.GetEStructuralFeatures().Add(r2)

	o1 := NewDynamicEObjectImpl()
	o1.SetEClass(c1)

	o2 := NewDynamicEObjectImpl()
	o2.SetEClass(c2)

	assert.False(t, o2.EIsSet(r2))
	assert.False(t, o1.EIsSet(r1))

	o2.ESet(r2, o1)
	assert.Equal(t, o1, o2.EGet(r2))
	assert.Equal(t, o1, o2.EGetResolve(r2, false))
	assert.Equal(t, o2, o1.EGet(r1))
	assert.Equal(t, o2, o1.EGetResolve(r1, false))
	assert.True(t, o2.EIsSet(r2))
	assert.True(t, o1.EIsSet(r1))

	o2.EUnset(r2)
	assert.Equal(t, nil, o2.EGet(r2))
	assert.Equal(t, nil, o1.EGet(r1))
	assert.False(t, o2.EIsSet(r2))
	assert.False(t, o1.EIsSet(r1))
}

func TestDynamicEObject_Proxy(t *testing.T) {
	// meta model
	c1 := GetFactory().CreateEClass()
	c2 := GetFactory().CreateEClass()
	c3 := GetFactory().CreateEClass()

	r1 := GetFactory().CreateEReference()
	r1.SetContainment(true)
	r1.SetName("r1")
	r1.SetLowerBound(0)
	r1.SetUpperBound(-1)
	r1.SetEType(c2)

	r3 := GetFactory().CreateEReference()
	r3.SetName("r3")
	r3.SetEType(c2)
	r3.SetResolveProxies(true)

	c1.GetEStructuralFeatures().Add(r1)
	c1.SetName("c1")

	c2.SetName("c2")

	c3.GetEStructuralFeatures().Add(r3)
	c3.SetName("c3")

	// model - a container object with two children and another object
	// with one of these child reference
	o1 := NewDynamicEObjectImpl()
	o1.SetEClass(c1)

	o1c1 := NewDynamicEObjectImpl()
	o1c1.SetEClass(c2)

	o1c2 := NewDynamicEObjectImpl()
	o1c2.SetEClass(c2)

	o1cs, _ := o1.EGet(r1).(EList)
	assert.NotNil(t, o1cs)
	o1cs.AddAll(NewImmutableEList([]any{o1c1, o1c2}))

	o3 := NewDynamicEObjectImpl()
	o3.SetEClass(c3)

	// add to resource to enable proxy resolution
	resource := NewEResourceImpl()
	resource.SetURI(NewURIBuilder(nil).SetPath("r").URI())
	resource.GetContents().AddAll(NewImmutableEList([]any{o1, o3}))

	resourceSet := NewEResourceSetImpl()
	resourceSet.GetResources().Add(resource)

	oproxy := NewDynamicEObjectImpl()
	oproxy.ESetProxyURI(NewURIBuilder(nil).SetPath("r").SetFragment("//@r1.1").URI())
	assert.False(t, o3.EIsSet(r3))

	o3.ESet(r3, oproxy)
	assert.Equal(t, oproxy, o3.EGetResolve(r3, false))
	assert.Equal(t, o1c2, o3.EGetResolve(r3, true))
	assert.True(t, o3.EIsSet(r3))

	o3.EUnset(r3)
	assert.False(t, o3.EIsSet(r3))
	assert.Nil(t, o3.EGet(r3))
}

func TestDynamicEObject_Bidirectional(t *testing.T) {

	r1 := GetFactory().CreateEReference()
	r1.SetName("ref")

	r2 := GetFactory().CreateEReference()
	r2.SetName("parent")
	r2.SetEOpposite(r1)

	c1 := GetFactory().CreateEClass()
	c1.GetEStructuralFeatures().Add(r1)

	c2 := GetFactory().CreateEClass()
	c2.GetEStructuralFeatures().Add(r2)

	o1 := NewDynamicEObjectImpl()
	o1.SetEClass(c1)

	o2 := NewDynamicEObjectImpl()
	o2.SetEClass(c2)

	assert.False(t, o2.EIsSet(r2))
	assert.False(t, o1.EIsSet(r1))

	o2.ESet(r2, o1)
	assert.Equal(t, o1, o2.EGet(r2))
	assert.Equal(t, o1, o2.EGetResolve(r2, false))
	assert.Equal(t, o2, o1.EGet(r1))
	assert.Equal(t, o2, o1.EGetResolve(r1, false))
	assert.True(t, o2.EIsSet(r2))
	assert.True(t, o1.EIsSet(r1))

	o2.EUnset(r2)
	assert.Equal(t, nil, o2.EGet(r2))
	assert.Equal(t, nil, o1.EGet(r1))
	assert.False(t, o2.EIsSet(r2))
	assert.False(t, o1.EIsSet(r1))

}

func TestDynamicEObject_EOperationID(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(1).Once()
	o := NewDynamicEObjectImpl()
	o.SetEClass(mockClass)
	mockOperation := NewMockEOperation(t)
	mockClass.EXPECT().GetOperationID(mockOperation).Return(1).Once()
	require.Equal(t, 1, o.EOperationID(mockOperation))
}

// setting a many feature of a dynamic object replaces the elements of its list: the objects set
// in a containment are contained
func TestDynamicEObject_SetMany(t *testing.T) {
	eClass, children, refs := newDynamicManyClasses()
	eFactory := eClass.GetEPackage().GetEFactoryInstance()
	parent := eFactory.Create(eClass)
	list := parent.EGet(children).(EList)
	child1 := eFactory.Create(eClass)
	child2 := eFactory.Create(eClass)

	parent.ESet(children, NewImmutableEList([]any{child1, child2}))
	assert.Same(t, list, parent.EGet(children))
	assert.Equal(t, []any{child1, child2}, list.ToArray())
	assert.Same(t, parent, child1.EContainer())
	assert.Same(t, parent, child2.EContainer())

	parent.ESet(children, NewImmutableEList([]any{child2}))
	assert.Equal(t, []any{child2}, list.ToArray())
	assert.Nil(t, child1.EContainer())

	parent.ESet(refs, NewImmutableEList([]any{child1}))
	parent.EGet(refs).(EList).Add(child2)
	assert.Equal(t, []any{child1, child2}, parent.EGet(refs).(EList).ToArray())
}

// the copy of a dynamic object contains the copies of its children, its references refer to them
func TestDynamicEObject_Copy(t *testing.T) {
	eClass, children, refs := newDynamicManyClasses()
	eFactory := eClass.GetEPackage().GetEFactoryInstance()
	parent := eFactory.Create(eClass)
	child := eFactory.Create(eClass)
	parent.EGet(children).(EList).Add(child)
	parent.EGet(refs).(EList).Add(child)

	eCopy := Copy(parent)
	copyChildren := eCopy.EGet(children).(EList)
	require.Equal(t, 1, copyChildren.Size())
	copyChild := copyChildren.Get(0).(EObject)
	assert.NotSame(t, child, copyChild)
	assert.Same(t, eCopy, copyChild.EContainer())
	assert.Equal(t, []any{copyChild}, eCopy.EGet(refs).(EList).ToArray())
	assert.True(t, Equals(parent, eCopy))
}

// EGetResolve of a many reference without resolve does not resolve its proxies, as the generated
// getters
func TestDynamicEObject_GetManyWithoutResolve(t *testing.T) {
	eClass, _, refs := newDynamicManyClasses()
	eFactory := eClass.GetEPackage().GetEFactoryInstance()
	target := eFactory.Create(eClass)
	rs := NewEResourceSetImpl()
	eResource := rs.CreateResource(NewURI("target.xml"))
	eResource.GetContents().Add(target)

	eObject := eFactory.Create(eClass)
	proxy := eFactory.Create(eClass).(EObjectInternal)
	proxy.ESetProxyURI(NewURI("target.xml#/0"))
	eObject.EGet(refs).(EList).Add(proxy)
	rs.CreateResource(NewURI("source.xml")).GetContents().Add(eObject)

	unresolved := eObject.EGetResolve(refs, false).(EList)
	assert.Same(t, proxy, unresolved.Get(0))
	assert.Equal(t, 0, unresolved.IndexOf(proxy))
	assert.Same(t, target, eObject.EGet(refs).(EList).Get(0))
}

func TestDynamicModel(t *testing.T) {
	mm := createDynamicMetaModel()
	m := instanciateDynamicModel(mm)

	assert.Equal(t, 0, mm.bookStoreEClass.GetClassifierID())
	assert.Equal(t, 1, mm.bookEClass.GetClassifierID())

	assert.Equal(t, mm.bookStoreEClass, m.bookStoreObject.EClass())
	assert.Equal(t, mm.bookEClass, m.bookObject.EClass())

	/*
	 * Read/Get the values of bookStoreObject attributes
	 */
	assert.Equal(t, "David Brown", m.bookStoreObject.EGet(mm.bookStoreOwner).(string))
	assert.Equal(t, "Street#12, Top Town, NY", m.bookStoreObject.EGet(mm.bookStoreLocation).(string))

	/*
	 * Read/Get the values of bookObject attributes
	 */
	assert.Equal(t, "Harry Potter and the Deathly Hallows", m.bookObject.EGet(mm.bookName).(string))
	assert.Equal(t, 157221, m.bookObject.EGet(mm.bookISBN).(int))

}

func TestMultipleInheritance_DynamicObject(t *testing.T) {
	m := newMultipleInheritanceModel(t)
	o := m.eFactory.Create(m.c)

	// containment without opposite: the child is contained by the feature of B
	child := m.eFactory.Create(m.item)
	o.EGet(m.children).(EList).Add(child)
	assert.Equal(t, m.children, child.EContainingFeature())
	assert.Equal(t, o, child.EContainer())

	// opposites, from both sides
	other := m.eFactory.Create(m.item)
	o.EGet(m.links).(EList).Add(other)
	assert.True(t, other.EGet(m.owners).(EList).Contains(o))
	third := m.eFactory.Create(m.item)
	third.EGet(m.owners).(EList).Add(o)
	assert.True(t, o.EGet(m.links).(EList).Contains(third))
	assert.Equal(t, 1, o.EGet(m.children).(EList).Size())
	third.EGet(m.owners).(EList).Remove(o)
	assert.False(t, o.EGet(m.links).(EList).Contains(third))

	// notification
	assert.Equal(t, m.cLinksID, NewNotificationByFeature(o, SET, m.links, nil, nil, NO_INDEX).GetFeatureID())
}
