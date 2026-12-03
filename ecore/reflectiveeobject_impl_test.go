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
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestReflectiveEObjectImpl_EClass(t *testing.T) {
	o := NewReflectiveEObjectImpl()
	assert.Equal(t, GetPackage().GetEObject(), o.EClass())

	mockClass := NewMockEClass(t)
	o.SetEClass(mockClass)
	assert.Equal(t, mockClass, o.EClass())

}

func TestReflectiveEObjectImpl_EContainer(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockContainer := NewMockEObjectInternal(t)
	mockResource := NewMockEResource(t)
	mockResourceSet := NewMockEResourceSet(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)
	o.ESetInternalContainer(mockContainer, 0)
	o.ESetInternalResource(mockResource)

	mockAdapter := NewMockEAdapter(t)
	mockAdapter.EXPECT().SetTarget(o).Once()
	o.EAdapters().Add(mockAdapter)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// non proxy
	mockContainer.EXPECT().EIsProxy().Return(false).Once()
	assert.Equal(t, mockContainer, o.EContainer())
	mock.AssertExpectationsForObjects(t, mockClass, mockContainer, mockAdapter)

	// proxy
	mockURI, _ := ParseURI("test://file.t")
	mockResolved := NewMockEObjectInternal(t)
	mockResolved.EXPECT().EProxyURI().Return(nil).Once()
	mockResource.EXPECT().GetResourceSet().Return(mockResourceSet).Once()
	mockResourceSet.EXPECT().GetEObject(mockURI, true).Return(mockResolved).Once()
	mockContainer.EXPECT().EIsProxy().Return(true).Once()
	mockContainer.EXPECT().EProxyURI().Return(mockURI).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(nil).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == RESOLVE
	})).Once()
	assert.Equal(t, mockResolved, o.EContainer())
	mock.AssertExpectationsForObjects(t, mockClass, mockContainer, mockResolved, mockResource, mockResourceSet, mockAdapter)
}

func TestReflectiveEObjectImpl_EContainmentFeature(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockContainer := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	//
	o.ESetInternalContainer(mockContainer, -2)
	mockContainer.EXPECT().EClass().Return(mockClass)
	mockClass.EXPECT().GetEStructuralFeature(1).Return(mockReference).Once()
	assert.Equal(t, mockReference, o.EContainmentFeature())
	mock.AssertExpectationsForObjects(t, mockClass, mockContainer, mockReference)

	// container reference of the object: its opposite
	mockContainerReference := NewMockEReference(t)
	o.ESetInternalContainer(mockContainer, 1)
	mockClass.EXPECT().GetEStructuralFeature(1).Return(mockContainerReference).Once()
	mockContainerReference.EXPECT().GetEOpposite().Return(mockReference).Once()
	assert.Equal(t, mockReference, o.EContainmentFeature())
	mock.AssertExpectationsForObjects(t, mockClass, mockContainer, mockReference, mockContainerReference)

	// container reference without opposite
	o.ESetInternalContainer(mockContainer, 1)
	mockClass.EXPECT().GetEStructuralFeature(1).Return(mockContainerReference).Once()
	mockContainerReference.EXPECT().GetEOpposite().Return(nil).Once()
	assert.Panics(t, func() { o.EContainmentFeature() })

	//
	o.ESetInternalContainer(mockContainer, 1)
	mockClass.EXPECT().GetEStructuralFeature(1).Return(nil).Once()
	assert.Panics(t, func() { o.EContainmentFeature() })

	o.ESetInternalContainer(nil, -1)
	assert.Nil(t, o.EContainmentFeature())
}

func TestReflectiveEObjectImpl_ESetResource(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockContainerClass := NewMockEClass(t)
	mockContainer := NewMockEObjectInternal(t)
	mockResource := NewMockEResource(t)
	mockNotifications := NewMockENotificationChain(t)
	mockReference := NewMockEReference(t)
	mockContainerReference := NewMockEReference(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)
	o.ESetInternalContainer(mockContainer, 0)

	// set resource with container feature which is a reference proxy
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockContainerReference).Once()
	mockContainerReference.EXPECT().GetEOpposite().Return(mockReference).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockContainer.EXPECT().EResource().Return(mockResource).Once()
	mockResource.EXPECT().Detached(o).Once()
	assert.Equal(t, mockNotifications, o.ESetResource(mockResource, mockNotifications))
	mock.AssertExpectationsForObjects(t, mockResource, mockContainer, mockReference, mockContainerReference, mockClass, mockNotifications)

	// reset resource with container feature as a reference proxy
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockContainerReference).Once()
	mockContainerReference.EXPECT().GetEOpposite().Return(mockReference).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockContainer.EXPECT().EResource().Return(mockResource).Once()
	mockResource.EXPECT().Attached(o).Once()
	assert.Equal(t, mockNotifications, o.ESetResource(nil, mockNotifications))
	mock.AssertExpectationsForObjects(t, mockResource, mockContainer, mockReference, mockContainerReference, mockClass, mockNotifications)

	// set new resource with a container as a non proxy reference
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockContainerReference).Twice()
	mockContainerReference.EXPECT().GetEOpposite().Return(mockReference).Twice()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockContainer.EXPECT().EClass().Return(mockContainerClass).Once()
	mockContainerClass.EXPECT().GetFeatureID(mockReference).Return(1).Once()
	mockContainer.EXPECT().EInverseRemove(o, 1, nil, mockNotifications).Return(mockNotifications).Once()
	mockContainer.EXPECT().EResource().Return(mockResource).Once()
	mockResource.EXPECT().Detached(o).Once()
	assert.Equal(t, mockNotifications, o.ESetResource(mockResource, mockNotifications))
	mock.AssertExpectationsForObjects(t, mockResource, mockContainer, mockContainerClass, mockReference, mockContainerReference, mockClass, mockNotifications)
}

func TestReflectiveEObjectImpl_EGetFromID(t *testing.T) {
	mockClass := NewMockEClass(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	mockClass.EXPECT().GetEStructuralFeature(0).Return(nil).Once()
	assert.Panics(t, func() { o.EGetFromID(0, false) })
	mock.AssertExpectationsForObjects(t, mockClass)
}

func TestReflectiveEObjectImpl_ESetFromID(t *testing.T) {
	mockClass := NewMockEClass(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	mockClass.EXPECT().GetEStructuralFeature(0).Return(nil).Once()
	assert.Panics(t, func() { o.ESetFromID(0, false) })
	mock.AssertExpectationsForObjects(t, mockClass)
}

func TestReflectiveEObjectImpl_EUnSetFromID(t *testing.T) {
	mockClass := NewMockEClass(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	mockClass.EXPECT().GetEStructuralFeature(0).Return(nil).Once()
	assert.Panics(t, func() { o.EUnsetFromID(0) })
	mock.AssertExpectationsForObjects(t, mockClass)
}

func TestReflectiveEObjectImpl_GetAttribute(t *testing.T) {
	mockAttribute := NewMockEAttribute(t)
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetDefaultValue().Return(nil).Once()

	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Once()

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// get unitialized value
	assert.Nil(t, o.EGetFromID(0, true))

	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute)
}

func TestReflectiveEObjectImpl_GetAttribute_Default(t *testing.T) {
	mockDefault := NewMockEObject(t)

	mockAttribute := NewMockEAttribute(t)
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetDefaultValue().Return(mockDefault).Once()

	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Once()

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// get default value
	assert.Equal(t, mockDefault, o.EGetFromID(0, true))
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute)
}

func TestReflectiveEObjectImpl_GetAttribute_Many(t *testing.T) {
	mockAttribute := NewMockEAttribute(t)
	mockClass := NewMockEClass(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// get unitialized value
	mockClass.EXPECT().GetFeatureCount().Return(2).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Once()
	mockAttribute.EXPECT().IsMany().Return(true).Once()
	mockClass.EXPECT().GetFeatureID(mockAttribute).Return(2).Once()
	mockAttribute.EXPECT().IsUnique().Return(true).Once()
	mockAttribute.EXPECT().IsUnsettable().Return(false).Once()
	mockAttribute.EXPECT().GetEType().Return(nil).Once()
	val := o.EGetFromID(0, false)
	assert.NotNil(t, val)
	l, _ := val.(EList)
	assert.NotNil(t, l)

	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute)
}

func TestReflectiveEObjectImpl_GetReference_Many(t *testing.T) {
	mockReference := NewMockEReference(t)
	mockClass := NewMockEClass(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// get unitialized value
	mockClass.EXPECT().GetFeatureCount().Return(2).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockReference.EXPECT().IsMany().Return(true).Once()
	mockReference.EXPECT().GetEType().Return(nil).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Twice()
	mockReference.EXPECT().IsContainment().Return(false)
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().IsUnsettable().Return(false).Once()
	val := o.EGetFromID(0, false)
	assert.NotNil(t, val)

	// check its is an object list
	l, _ := val.(EObjectList)
	assert.NotNil(t, l)

	mock.AssertExpectationsForObjects(t, mockClass, mockReference)
}

func TestReflectiveEObjectImpl_SetAttribute(t *testing.T) {
	mockAttribute := NewMockEAttribute(t)

	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(5)

	mockObject := NewMockEObject(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// set
	assert.False(t, o.EIsSetFromID(0))
	o.ESetFromID(0, mockObject)

	// check that value is well set
	assert.Equal(t, mockObject, o.EGetFromID(0, true))
	mockAttribute.EXPECT().IsMany().Return(false).Maybe() // a set many feature is checked for emptiness
	// a set value is set when it is not the default of the attribute
	mockAttribute.EXPECT().IsUnsettable().Return(false).Maybe()
	mockAttribute.EXPECT().GetDefaultValue().Return(nil).Maybe()
	assert.True(t, o.EIsSetFromID(0))

	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute)
}

func TestReflectiveEObjectImpl_UnsetAttribute(t *testing.T) {
	mockAttribute := NewMockEAttribute(t)
	// unset checks the feature is single-valued, get too
	mockAttribute.EXPECT().IsMany().Return(false).Twice()
	mockAttribute.EXPECT().GetDefaultValue().Return(nil).Once()

	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(3)

	mockObject := NewMockEObject(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// set - unset
	o.ESetFromID(0, mockObject)
	o.EUnsetFromID(0)

	// check that value is unset
	assert.Nil(t, o.EGetFromID(0, true))

	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute)
}

func TestReflectiveEObjectImpl_GetContainer(t *testing.T) {
	mockOpposite := NewMockEReference(t)
	mockReference := NewMockEReference(t)
	// a container reference is not a containment
	mockReference.EXPECT().IsContainment().Return(false)
	mockClass := NewMockEClass(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// get non initialized container
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	assert.Nil(t, o.EGetFromID(0, true))
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite)
}

func TestReflectiveEObjectImpl_SetContainer(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockObjectClass := NewMockEClass(t)
	mockOpposite := NewMockEReference(t)
	mockReference := NewMockEReference(t)
	// a container reference is not a containment
	mockReference.EXPECT().IsContainment().Return(false)
	mockClass := NewMockEClass(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// set reference as mockObject
	// the recursive containment check walks up the containers of the new container
	mockObject.EXPECT().EContainer().Return(nil).Once()
	mockObject.EXPECT().EResource().Return(nil).Once()
	mockObject.EXPECT().EInverseAdd(o, 0, nil, nil).Return(nil).Once()
	mockObject.EXPECT().EClass().Return(mockObjectClass).Once()
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	mockObjectClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	o.ESetFromID(0, mockObject)
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject, mockObjectClass)

	// get unresolved
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	assert.Equal(t, mockObject, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject)

	// get resolved
	mockObject.EXPECT().EIsProxy().Return(false).Once()
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	assert.Equal(t, mockObject, o.EGetFromID(0, true))
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject, mockObjectClass)

	// set reference as nil
	mockObject.EXPECT().EInverseRemove(o.GetInterfaces(), 0, nil, nil).Return(nil).Once()
	mockObject.EXPECT().EResource().Return(nil).Once()
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockObject.EXPECT().EClass().Return(mockObjectClass).Once()
	mockObjectClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Twice()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	o.ESetFromID(0, nil)
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject, mockObjectClass)

	// get unresolved
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	assert.Nil(t, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject, mockObjectClass)
}

func TestReflectiveEObjectImpl_UnSetContainer(t *testing.T) {

	mockObject := NewMockEObjectInternal(t)
	mockObjectClass := NewMockEClass(t)
	mockOpposite := NewMockEReference(t)
	mockReference := NewMockEReference(t)
	// a container reference is not a containment
	mockReference.EXPECT().IsContainment().Return(false)
	mockClass := NewMockEClass(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)

	// set reference as mockObject
	// the recursive containment check walks up the containers of the new container
	mockObject.EXPECT().EContainer().Return(nil).Once()
	mockObject.EXPECT().EResource().Return(nil).Once()
	mockObject.EXPECT().EInverseAdd(o, 0, nil, nil).Return(nil).Once()
	mockObject.EXPECT().EClass().Return(mockObjectClass).Once()
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	mockObjectClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	o.ESetFromID(0, mockObject)
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject, mockObjectClass)

	// unset
	mockObject.EXPECT().EInverseRemove(o.GetInterfaces(), 0, nil, nil).Return(nil).Once()
	mockObject.EXPECT().EResource().Return(nil).Once()
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockObject.EXPECT().EClass().Return(mockObjectClass).Once()
	mockObjectClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Twice()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	o.EUnsetFromID(0)

	// get unresolved
	mockOpposite.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	assert.Nil(t, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockReference, mockOpposite, mockObject)
}

func TestReflectiveEObjectImpl_GetReferenceProxy(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockClass := NewMockEClass(t)
	mockReference := NewMockEReference(t)
	mockResource := NewMockEResource(t)
	mockResourceSet := NewMockEResourceSet(t)
	mockURI, _ := ParseURI("test://file.t")
	mockResolved := NewMockEObjectInternal(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)
	o.ESetInternalResource(mockResource)

	// add listener
	mockAdapter := NewMockEAdapter(t)
	mockAdapter.EXPECT().SetTarget(o).Once()
	o.EAdapters().Add(mockAdapter)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// simple set
	mockClass.EXPECT().GetFeatureCount().Return(1).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Twice()
	mockReference.EXPECT().IsContainment().Return(false)
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == SET && notification.GetOldValue() == nil && notification.GetNewValue() == mockObject
	})).Once()
	o.ESetFromID(0, mockObject)
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockReference, mockAdapter)

	// get with resolution - no contains
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsContainment().Return(false)
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockResolved.EXPECT().EProxyURI().Return(nil).Once()
	mockResource.EXPECT().GetResourceSet().Return(mockResourceSet).Once()
	mockResourceSet.EXPECT().GetEObject(mockURI, true).Return(mockResolved).Once()
	mockObject.EXPECT().EProxyURI().Return(mockURI).Twice()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == RESOLVE
	})).Once()
	assert.Equal(t, mockResolved, o.EGetFromID(0, true))
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockReference, mockAdapter, mockResource, mockResourceSet)
}

func TestReflectiveEObjectImpl_GetReferenceProxyContainment(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockClass := NewMockEClass(t)
	mockReference := NewMockEReference(t)
	mockResource := NewMockEResource(t)
	mockResourceSet := NewMockEResourceSet(t)
	mockURI, _ := ParseURI("test://file.t")
	mockResolved := NewMockEObjectInternal(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)
	o.ESetInternalResource(mockResource)

	// add listener
	mockAdapter := NewMockEAdapter(t)
	mockAdapter.EXPECT().SetTarget(o).Once()
	o.EAdapters().Add(mockAdapter)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// simple set
	mockClass.EXPECT().GetFeatureCount().Return(1).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Twice()
	mockReference.EXPECT().IsContainment().Return(false)
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == SET && notification.GetOldValue() == nil && notification.GetNewValue() == mockObject
	})).Once()
	o.ESetFromID(0, mockObject)
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockReference, mockAdapter)
	mockReference.ExpectedCalls = nil // the feature becomes a containment

	// get with resolution and containment
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockClass.EXPECT().GetFeatureID(mockReference).Return(0).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockReference.EXPECT().IsContainment().Return(true)
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockResolved.EXPECT().EProxyURI().Return(nil).Once()
	mockResource.EXPECT().GetResourceSet().Return(mockResourceSet).Once()
	mockResourceSet.EXPECT().GetEObject(mockURI, true).Return(mockResolved).Once()
	mockObject.EXPECT().EProxyURI().Return(mockURI).Twice()
	mockObject.EXPECT().EInverseRemove(o, -1, nil, nil).Return(nil).Once()
	mockResolved.EXPECT().EInverseAdd(o, -1, nil, nil).Return(nil).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == RESOLVE
	})).Once()
	assert.Equal(t, mockResolved, o.EGetFromID(0, true))
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockReference, mockAdapter, mockResource, mockResourceSet)
}

func TestReflectiveEObjectImpl_GetReferenceProxyContainmentBidirectional(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockObject := NewMockEObjectInternal(t)
	mockObjectClass := NewMockEClass(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)
	mockResource := NewMockEResource(t)
	mockResourceSet := NewMockEResourceSet(t)
	mockURI, _ := ParseURI("test://file.t")
	mockResolved := NewMockEObjectInternal(t)
	mockResolvedClass := NewMockEClass(t)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(mockClass)
	o.ESetInternalResource(mockResource)

	// add listener
	mockAdapter := NewMockEAdapter(t)
	mockAdapter.EXPECT().SetTarget(o).Once()
	o.EAdapters().Add(mockAdapter)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// simple set
	mockClass.EXPECT().GetFeatureCount().Return(1).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Twice()
	mockReference.EXPECT().IsContainment().Return(false)
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == SET && notification.GetOldValue() == nil && notification.GetNewValue() == mockObject
	})).Once()
	o.ESetFromID(0, mockObject)
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockReference, mockAdapter)
	mockReference.ExpectedCalls = nil // the feature becomes a containment

	// get with resolution and containment
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockReference).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Twice()
	mockReference.EXPECT().IsContainment().Return(true)
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockResolved.EXPECT().EProxyURI().Return(nil).Once()
	mockResource.EXPECT().GetResourceSet().Return(mockResourceSet).Once()
	mockResourceSet.EXPECT().GetEObject(mockURI, true).Return(mockResolved).Once()
	mockObject.EXPECT().EProxyURI().Return(mockURI).Twice()
	mockObject.EXPECT().EClass().Return(mockObjectClass).Once()
	mockObjectClass.EXPECT().GetFeatureID(mockOpposite).Return(1).Once()
	mockResolved.EXPECT().EClass().Return(mockResolvedClass).Once()
	mockResolvedClass.EXPECT().GetFeatureID(mockOpposite).Return(2).Once()
	mockObject.EXPECT().EInverseRemove(o, 1, nil, nil).Return(nil).Once()
	mockResolved.EXPECT().EInverseAdd(o, 2, nil, nil).Return(nil).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(notification ENotification) bool {
		return notification.GetEventType() == RESOLVE
	})).Once()
	assert.Equal(t, mockResolved, o.EGetFromID(0, true))
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockReference, mockAdapter, mockResource, mockResourceSet)
}

func TestReflectiveEObjectImpl_EContents(t *testing.T) {
	o := NewReflectiveEObjectImpl()
	assert.NotNil(t, o.EContents())
}

func TestReflectiveEObjectImpl_EAllContents(t *testing.T) {
	o := NewReflectiveEObjectImpl()
	assert.NotNil(t, o.EAllContents())
}

func TestReflectiveEObjectImpl_ECrossReferences(t *testing.T) {
	o := NewReflectiveEObjectImpl()
	assert.NotNil(t, o.ECrossReferences())
}

// The values share the packed storage with the adapters, the resource and the proxy URI: each
// keeps its value while the others are added and removed.
func TestReflectiveEObjectImpl_PackedStorage(t *testing.T) {
	m := newReadBenchModel()
	o := NewReflectiveEObjectImpl()
	o.SetEClass(m.class)
	o.ESet(m.attributes[0], "a")

	adapter := NewMockEAdapter(t)
	adapter.EXPECT().SetTarget(o).Once()
	adapter.EXPECT().NotifyChanged(mock.Anything).Maybe()
	o.EAdapters().Add(adapter)
	resource := NewEResourceImpl()
	o.ESetInternalResource(resource)
	uri := NewURI("test://proxy#//a")
	o.ESetProxyURI(uri)
	container := NewReflectiveEObjectImpl()
	o.ESetInternalContainer(container, 3)
	o.ESet(m.attributes[1], "b")

	assert.Equal(t, "a", o.EGet(m.attributes[0]))
	assert.Equal(t, "b", o.EGet(m.attributes[1]))
	assert.Equal(t, resource, o.EInternalResource())
	assert.Equal(t, uri, o.EProxyURI())
	assert.Equal(t, container, o.EInternalContainer())
	assert.Equal(t, 3, o.EInternalContainerFeatureID())
	assert.Equal(t, []any{adapter}, o.EAdapters().ToArray())

	o.ESetProxyURI(nil)
	adapter.EXPECT().UnSetTarget(o).Once()
	o.EAdapters().Remove(adapter)
	o.ESetInternalResource(nil)
	assert.Equal(t, "a", o.EGet(m.attributes[0]))
	assert.Equal(t, "b", o.EGet(m.attributes[1]))
	o.EUnset(m.attributes[0])
	assert.False(t, o.EIsSet(m.attributes[0]))
	assert.Equal(t, "b", o.EGet(m.attributes[1]))
	assert.Nil(t, o.EProxyURI())
	assert.Nil(t, o.EInternalResource())
}

// The operations of EObject are invoked as on EObjectImpl.
func TestReflectiveEObjectImpl_EInvokeEObjectOperations(t *testing.T) {
	m := newReadBenchModel()
	o := NewReflectiveEObjectImpl()
	o.SetEClass(m.class)
	o.ESet(m.attributes[0], "a")
	assert.Equal(t, m.class, o.EInvokeFromID(EOBJECT__ECLASS, nil))
	assert.Equal(t, "a", o.EInvokeFromID(EOBJECT__EGET_ESTRUCTURALFEATURE, NewImmutableEList([]any{m.attributes[0]})))
	assert.Equal(t, false, o.EInvokeFromID(EOBJECT__EIS_PROXY, nil))
}

// an empty many feature is not set, even once its list was read
func TestEmptyManyFeatureIsNotSet(t *testing.T) {
	m := newFeaturesRegressionsModel()
	reflective := NewReflectiveEObjectImpl()
	reflective.SetEClass(m.eClass)
	store := NewEStoreEObjectImpl(false)
	store.SetEClass(m.eClass)
	for name, o := range map[string]EObject{
		"dynamic":    m.ePackage.GetEFactoryInstance().Create(m.eClass),
		"reflective": reflective,
		"store":      store,
	} {
		_ = o.EGet(m.items)
		assert.False(t, o.EIsSet(m.items), name)
		assert.True(t, Equals(o, m.ePackage.GetEFactoryInstance().Create(m.eClass)), name)
		o.EGet(m.items).(EList).Add("a")
		assert.True(t, o.EIsSet(m.items), name)
	}
}

// the values of a reflective object follow the features of its new class
func TestReflectiveEObjectImpl_SetEClassResizes(t *testing.T) {
	f := GetFactory()
	m := newFeaturesRegressionsModel()
	big := f.CreateEClass()
	big.SetName("Big")
	m.ePackage.GetEClassifiers().Add(big)
	big.GetESuperTypes().Add(m.eClass)
	extra := f.CreateEAttribute()
	extra.SetName("extra")
	extra.SetEType(GetPackage().GetEString())
	big.GetEStructuralFeatures().Add(extra)

	o := NewReflectiveEObjectImpl()
	o.SetEClass(m.eClass)
	o.EGet(m.items).(EList).Add("a")
	o.SetEClass(big)
	require.NotPanics(t, func() { o.ESet(extra, "x") })
	assert.Equal(t, "x", o.EGet(extra))
	assert.Equal(t, []any{"a"}, o.EGet(m.items).(EList).ToArray())
}

func TestMultipleInheritance_ReflectiveObject(t *testing.T) {
	m := newMultipleInheritanceModel(t)
	o := NewReflectiveEObjectImpl()
	o.SetEClass(m.c)
	assert.Equal(t, m.c.GetFeatureID(m.fb), o.EFeatureID(m.fb))
	o.ESet(m.fb, "b")
	o.ESet(m.fa, "a")
	assert.Equal(t, "b", o.EGet(m.fb))
	assert.Equal(t, "a", o.EGet(m.fa))
}
