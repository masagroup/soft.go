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

func TestEObjectEContents(t *testing.T) {
	factory := GetFactory()
	c := factory.CreateEClass()
	f1 := factory.CreateEAttribute()
	f2 := factory.CreateEAttribute()
	o1 := factory.CreateEOperation()
	c.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{f1, f2}))
	c.GetEOperations().Add(o1)
	assert.Equal(t, []any{f1, f2, o1}, c.EContents().ToArray())
}

func TestEObjectEContainingFeature(t *testing.T) {
	factory := GetFactory()
	c := factory.CreateEClass()
	f := factory.CreateEAttribute()
	o := factory.CreateEOperation()
	c.GetEStructuralFeatures().Add(f)
	c.GetEOperations().Add(o)
	assert.Equal(t, GetPackage().GetEClass_EStructuralFeatures(), f.EContainingFeature())
	assert.Equal(t, GetPackage().GetEClass_EOperations(), o.EContainingFeature())
}

func TestEObjectEInvokeFromID(t *testing.T) {
	o := newEObjectImpl()
	assert.Panics(t, func() { o.EInvokeFromID(-1, nil) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__EALL_CONTENTS, NewImmutableEList([]any{})) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ECLASS, NewImmutableEList([]any{})) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ECONTAINER, NewImmutableEList([]any{})) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ECONTAINING_FEATURE, NewImmutableEList([]any{})) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ECONTAINMENT_FEATURE, NewImmutableEList([]any{})) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ECONTENTS, NewImmutableEList([]any{})) })
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ECROSS_REFERENCES, NewImmutableEList([]any{})) })
	assert.Panics(t, func() {
		mockFeature := NewMockEStructuralFeature(t)
		mockFeature.EXPECT().GetFeatureID().Return(-1).Maybe()
		mockFeature.EXPECT().GetName().Return("name")
		o.EInvokeFromID(EOBJECT__EGET_ESTRUCTURALFEATURE, NewImmutableEList([]any{mockFeature}))
	})
	assert.Panics(t, func() {
		mockFeature := NewMockEStructuralFeature(t)
		mockFeature.EXPECT().GetFeatureID().Return(-1).Maybe()
		mockFeature.EXPECT().GetName().Return("name")
		o.EInvokeFromID(EOBJECT__EGET_ESTRUCTURALFEATURE_EBOOLEAN, NewImmutableEList([]any{mockFeature, true}))
	})
	assert.Panics(t, func() {
		mockOperation := NewMockEOperation(t)
		mockOperation.EXPECT().GetOperationID().Return(-1).Maybe()
		mockOperation.EXPECT().GetName().Return("name")
		o.EInvokeFromID(EOBJECT__EINVOKE_EOPERATION_EELIST, NewImmutableEList([]any{mockOperation, NewEmptyBasicEList()}))
	})
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__EIS_PROXY, NewImmutableEList([]any{})) })
	assert.Panics(t, func() {
		mockFeature := NewMockEStructuralFeature(t)
		mockFeature.EXPECT().GetFeatureID().Return(-1).Maybe()
		mockFeature.EXPECT().GetName().Return("name")
		o.EInvokeFromID(EOBJECT__EIS_SET_ESTRUCTURALFEATURE, NewImmutableEList([]any{mockFeature}))
	})
	assert.NotPanics(t, func() { o.EInvokeFromID(EOBJECT__ERESOURCE, NewImmutableEList([]any{})) })
	assert.Panics(t, func() {
		mockFeature := NewMockEStructuralFeature(t)
		mockFeature.EXPECT().GetFeatureID().Return(-1).Maybe()
		mockFeature.EXPECT().GetName().Return("name")
		o.EInvokeFromID(EOBJECT__ESET_ESTRUCTURALFEATURE_EJAVAOBJECT, NewImmutableEList([]any{mockFeature, any(nil)}))
	})
	assert.Panics(t, func() {
		mockFeature := NewMockEStructuralFeature(t)
		mockFeature.EXPECT().GetFeatureID().Return(-1).Maybe()
		mockFeature.EXPECT().GetName().Return("name")
		o.EInvokeFromID(EOBJECT__EUNSET_ESTRUCTURALFEATURE, NewImmutableEList([]any{mockFeature}))
	})
}

// a fragment that designates no object finds none, and a proxy with such a fragment stays a proxy:
// each one panicked in the getter that resolved the proxy, far from the load (audit A04/D03)
func TestEObject_MalformedFragment(t *testing.T) {
	eClass, children, refs := newDynamicManyClasses()
	tags := GetFactory().CreateEAttribute()
	tags.SetName("tags")
	tags.SetEType(GetPackage().GetEString())
	tags.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(tags)
	eFactory := eClass.GetEPackage().GetEFactoryInstance()

	rs := NewEResourceSetImpl()
	target := eFactory.Create(eClass)
	target.EGet(children).(EList).Add(eFactory.Create(eClass))
	target.EGet(tags).(EList).Add("x")
	targetResource := rs.CreateResource(NewURI("target.xml"))
	targetResource.GetContents().Add(target)
	require.NotNil(t, targetResource.GetEObject("//@children.0"))

	for _, fragment := range []string{
		"//@nofeature",
		"//@nofeature.0",
		"//@children.-1",
		"//@children.x",
		"//@children.١", // a Unicode digit: Atoi refuses it, it read position 0
		"//@tags.0",     // a many attribute: its values are not objects
		"//children.0",  // no '@'
		"//",
		"/0/@children.0/",
	} {
		t.Run(fragment, func(t *testing.T) {
			require.NotPanics(t, func() { assert.Nil(t, targetResource.GetEObject(fragment)) })

			source := eFactory.Create(eClass)
			proxy := eFactory.Create(eClass).(EObjectInternal)
			proxy.ESetProxyURI(NewURI("target.xml#" + fragment))
			source.EGet(refs).(EList).Add(proxy)
			rs.CreateResource(NewURI("source.xml")).GetContents().Add(source)
			require.NotPanics(t, func() { assert.Same(t, proxy, source.EGet(refs).(EList).Get(0)) })
		})
	}
}

type unsetTestObject interface {
	EObjectInternal
	SetEClass(EClass)
}

type unsetTestKind struct {
	name string
	new  func() unsetTestObject
	// keepsNil is true when the object tells a feature set to nil from an unset one
	keepsNil bool
}

var unsetTestKinds = []unsetTestKind{
	{"Dynamic", func() unsetTestObject { return NewDynamicEObjectImpl() }, true},
	{"Reflective", func() unsetTestObject { return NewReflectiveEObjectImpl() }, true},
	{"EStore", func() unsetTestObject { return NewEStoreEObjectImpl(true) }, false},
}

// unsetTestAdapter records the notifications of its target
type unsetTestAdapter struct {
	AbstractEAdapter
	notifications []ENotification
}

func (a *unsetTestAdapter) NotifyChanged(notification ENotification) {
	a.notifications = append(a.notifications, notification)
}

func runUnsetTest(t *testing.T, test func(t *testing.T, kind unsetTestKind, m *unsetTestModel, newC, newChild func() unsetTestObject)) {
	for _, kind := range unsetTestKinds {
		t.Run(kind.name, func(t *testing.T) {
			m := newUnsetTestModel()
			newObject := func(class EClass) func() unsetTestObject {
				return func() unsetTestObject {
					o := kind.new()
					o.SetEClass(class)
					return o
				}
			}
			test(t, kind, m, newObject(m.c), newObject(m.child))
		})
	}
}

func TestEObjectUnset_ManyContainment(t *testing.T) {
	runUnsetTest(t, func(t *testing.T, kind unsetTestKind, m *unsetTestModel, newC, newChild func() unsetTestObject) {
		o := newC()
		child := newChild()
		list := o.EGet(m.contents).(EList)
		list.Add(child)
		assert.Equal(t, o, child.EContainer())
		assert.True(t, o.EIsSet(m.contents))

		o.EUnset(m.contents)
		assert.False(t, o.EIsSet(m.contents))
		assert.Nil(t, child.EContainer())
		// the list is kept, cleared
		assert.Equal(t, 0, list.Size())
		assert.Same(t, list, o.EGet(m.contents))
	})
}

func TestEObjectUnset_ManyBidirectional(t *testing.T) {
	runUnsetTest(t, func(t *testing.T, kind unsetTestKind, m *unsetTestModel, newC, newChild func() unsetTestObject) {
		o := newC()
		child := newChild()
		o.EGet(m.friends).(EList).Add(child)
		assert.Equal(t, 1, child.EGet(m.friendOf).(EList).Size())

		o.EUnset(m.friends)
		assert.False(t, o.EIsSet(m.friends))
		assert.Equal(t, 0, child.EGet(m.friendOf).(EList).Size())
	})
}

func TestEObjectUnset_ManyUnsettable(t *testing.T) {
	runUnsetTest(t, func(t *testing.T, kind unsetTestKind, m *unsetTestModel, newC, newChild func() unsetTestObject) {
		o := newC()
		// read: not set
		list := o.EGet(m.unsettableMany).(EList)
		assert.False(t, o.EIsSet(m.unsettableMany))

		// changed, even to empty: set
		list.Add("a")
		list.Clear()
		assert.True(t, o.EIsSet(m.unsettableMany))

		// unset: not set, the list notifies UNSET
		adapter := &unsetTestAdapter{}
		o.EAdapters().Add(adapter)
		o.EUnset(m.unsettableMany)
		assert.False(t, o.EIsSet(m.unsettableMany))
		if assert.NotEmpty(t, adapter.notifications) {
			last := adapter.notifications[len(adapter.notifications)-1]
			assert.Equal(t, UNSET, last.GetEventType())
			assert.Equal(t, m.unsettableMany, last.GetFeature())
			assert.Equal(t, true, last.GetOldValue())
			assert.Equal(t, false, last.GetNewValue())
		}

		// set again by a change
		list.Add("b")
		assert.True(t, o.EIsSet(m.unsettableMany))
	})
}

func TestEObjectUnset_SetNil(t *testing.T) {
	runUnsetTest(t, func(t *testing.T, kind unsetTestKind, m *unsetTestModel, newC, newChild func() unsetTestObject) {
		// an unsettable attribute whose type has no default value set to nil is set when the object
		// keeps NIL, else unset
		o := newC()
		o.ESet(m.unsettableDate, nil)
		assert.Equal(t, kind.keepsNil, o.EIsSet(m.unsettableDate))
		assert.Nil(t, o.EGet(m.unsettableDate))
		o.EUnset(m.unsettableDate)
		assert.False(t, o.EIsSet(m.unsettableDate))

		// a string has a default value, "": a string attribute set to nil is unset, unsettable or not
		for _, attribute := range []EAttribute{m.unsettableAttribute, m.attribute} {
			o := newC()
			o.ESet(attribute, "a")
			o.ESet(attribute, nil)
			assert.False(t, o.EIsSet(attribute), attribute.GetName())
			assert.Equal(t, "default", o.EGet(attribute), attribute.GetName())
		}

		// an unsettable reference set to nil
		o = newC()
		o.ESet(m.unsettableReference, nil)
		assert.Equal(t, kind.keepsNil, o.EIsSet(m.unsettableReference))
		assert.Nil(t, o.EGet(m.unsettableReference))
		child := newChild()
		o.ESet(m.unsettableReference, child)
		assert.Equal(t, child, o.EGet(m.unsettableReference))
		o.ESet(m.unsettableReference, nil)
		assert.Equal(t, kind.keepsNil, o.EIsSet(m.unsettableReference))
		o.EUnset(m.unsettableReference)
		assert.False(t, o.EIsSet(m.unsettableReference))

		// an attribute whose type has a default value set to nil is unset
		o = newC()
		o.ESet(m.intAttribute, 2)
		o.ESet(m.intAttribute, nil)
		assert.False(t, o.EIsSet(m.intAttribute))
		assert.Equal(t, 0, o.EGet(m.intAttribute))
	})
}

func TestEObjectUnset_Notifications(t *testing.T) {
	runUnsetTest(t, func(t *testing.T, kind unsetTestKind, m *unsetTestModel, newC, newChild func() unsetTestObject) {
		o := newC()
		adapter := &unsetTestAdapter{}
		o.EAdapters().Add(adapter)
		last := func() ENotification {
			return adapter.notifications[len(adapter.notifications)-1]
		}

		// an attribute is unset to its default value: SET, UNSET when unsettable
		o.ESet(m.attribute, "a")
		o.EUnset(m.attribute)
		assert.Equal(t, SET, last().GetEventType())
		assert.Equal(t, "a", last().GetOldValue())
		assert.Equal(t, "default", last().GetNewValue())

		o.ESet(m.unsettableAttribute, "a")
		o.EUnset(m.unsettableAttribute)
		assert.Equal(t, UNSET, last().GetEventType())
		assert.Equal(t, "a", last().GetOldValue())
		assert.Equal(t, "default", last().GetNewValue())

		// the old value of an unset attribute is its default value
		o.ESet(m.attribute, "b")
		assert.Equal(t, SET, last().GetEventType())
		assert.Equal(t, "default", last().GetOldValue())
		assert.Equal(t, "b", last().GetNewValue())

		// an attribute whose type has a default value set to nil notifies the default value
		o.ESet(m.intAttribute, 2)
		o.ESet(m.intAttribute, nil)
		assert.Equal(t, 2, last().GetOldValue())
		assert.Equal(t, 0, last().GetNewValue())

		// a reference unset without value still notifies
		count := len(adapter.notifications)
		o.EUnset(m.unsettableReference)
		assert.Equal(t, count+1, len(adapter.notifications))
		assert.Equal(t, UNSET, last().GetEventType())
	})
}
