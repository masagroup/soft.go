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

func TestNotificationConstructor(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	{
		notification := NewNotificationByFeature(mockObject, ADD, mockFeature, 1, 2, NO_INDEX)
		assert.Equal(t, mockObject, notification.GetNotifier())
		assert.Equal(t, ADD, notification.GetEventType())
		assert.Equal(t, mockFeature, notification.GetFeature())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 2, notification.GetNewValue())
		assert.Equal(t, NO_INDEX, notification.GetPosition())
	}
	{
		notification := NewNotificationByFeature(mockObject, REMOVE, mockFeature, 1, 2, 3)
		assert.Equal(t, mockObject, notification.GetNotifier())
		assert.Equal(t, REMOVE, notification.GetEventType())
		assert.Equal(t, mockFeature, notification.GetFeature())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 2, notification.GetNewValue())
		assert.Equal(t, 3, notification.GetPosition())
	}
	{
		notification := NewNotificationByFeatureID(mockObject, ADD_MANY, 10, 1, 2, NO_INDEX)
		assert.Equal(t, mockObject, notification.GetNotifier())
		assert.Equal(t, ADD_MANY, notification.GetEventType())
		assert.Equal(t, 10, notification.GetFeatureID())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 2, notification.GetNewValue())
		assert.Equal(t, NO_INDEX, notification.GetPosition())
	}
	{
		notification := NewNotificationByFeatureID(mockObject, REMOVE_MANY, 10, 1, 2, 3)
		assert.Equal(t, mockObject, notification.GetNotifier())
		assert.Equal(t, REMOVE_MANY, notification.GetEventType())
		assert.Equal(t, 10, notification.GetFeatureID())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 2, notification.GetNewValue())
		assert.Equal(t, 3, notification.GetPosition())
	}
}

func TestNotificationGetFeatureID(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	{
		notification := NewNotificationByFeatureID(mockObject, REMOVE, 10, 1, 2, 3)
		assert.Equal(t, 10, notification.GetFeatureID())
	}
	{
		notification := NewNotificationByFeature(mockObject, ADD, mockFeature, 1, 2, NO_INDEX)
		// the ID in the class of the notifier
		mockObject.EXPECT().EClass().Return(newFeatureIDClass(t, mockFeature, 5)).Once()
		assert.Equal(t, 5, notification.GetFeatureID())
		mockFeature.AssertExpectations(t)
	}
	{
		notification := NewNotificationByFeature(mockObject, ADD, nil, 1, 2, NO_INDEX)
		assert.Equal(t, -1, notification.GetFeatureID())
	}
}

func TestNotificationGetFeature(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockClass := NewMockEClass(t)
	{
		notification := NewNotificationByFeature(mockObject, ADD_MANY, mockFeature, 1, 2, NO_INDEX)
		assert.Equal(t, mockFeature, notification.GetFeature())
	}
	{
		notification := NewNotificationByFeatureID(mockObject, REMOVE_MANY, 10, 1, 2, 3)
		mockObject.EXPECT().EClass().Return(mockClass)
		mockClass.EXPECT().GetEStructuralFeature(10).Return(mockFeature)
		assert.Equal(t, mockFeature, notification.GetFeature())
		mockObject.AssertExpectations(t)
		mockClass.AssertExpectations(t)
	}
}

func TestNotificationDispatch(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	notification := NewNotificationByFeature(mockObject, ADD, mockFeature, 1, 2, NO_INDEX)
	mockObject.EXPECT().ENotify(notification).Once()
	notification.Dispatch()
	mockObject.AssertExpectations(t)
}

func TestNotificationMerge(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockObject.EXPECT().EClass().Return(newFeatureIDClass(t, mockFeature, 1))
	{
		notification := NewNotificationByFeatureID(mockObject, SET, 1, 1, 2, NO_INDEX)
		other := NewNotificationByFeatureID(mockObject, SET, 1, 2, 3, NO_INDEX)
		assert.True(t, notification.Merge(other))
		assert.Equal(t, SET, notification.GetEventType())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 3, notification.GetNewValue())
	}
	{
		notification := NewNotificationByFeature(mockObject, SET, mockFeature, 1, 2, NO_INDEX)
		other := NewNotificationByFeature(mockObject, UNSET, mockFeature, 2, 0, NO_INDEX)
		assert.True(t, notification.Merge(other))
		assert.Equal(t, SET, notification.GetEventType())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 0, notification.GetNewValue())
	}
	{
		notification := NewNotificationByFeature(mockObject, UNSET, mockFeature, 1, 0, NO_INDEX)
		other := NewNotificationByFeature(mockObject, SET, mockFeature, 0, 2, NO_INDEX)
		assert.True(t, notification.Merge(other))
		assert.Equal(t, SET, notification.GetEventType())
		assert.Equal(t, 1, notification.GetOldValue())
		assert.Equal(t, 2, notification.GetNewValue())
	}
	{
		obj1 := NewMockEObject(t)
		obj2 := NewMockEObject(t)
		notification := NewNotificationByFeature(mockObject, REMOVE, mockFeature, obj1, nil, 2)
		other := NewNotificationByFeature(mockObject, REMOVE, mockFeature, obj2, nil, 2)
		assert.True(t, notification.Merge(other))
		assert.Equal(t, REMOVE_MANY, notification.GetEventType())
		assert.Equal(t, []any{obj1, obj2}, notification.GetOldValue())
		assert.Equal(t, []any{2, 3}, notification.GetNewValue())
	}
	{
		obj1 := NewMockEObject(t)
		obj2 := NewMockEObject(t)
		obj3 := NewMockEObject(t)
		notification := NewNotificationByFeature(mockObject, REMOVE_MANY, mockFeature, []any{obj1, obj2}, []any{2, 3}, NO_INDEX)
		other := NewNotificationByFeature(mockObject, REMOVE, mockFeature, obj3, nil, 2)
		assert.True(t, notification.Merge(other))
		assert.Equal(t, REMOVE_MANY, notification.GetEventType())
		assert.Equal(t, []any{obj1, obj2, obj3}, notification.GetOldValue())
		assert.Equal(t, []any{2, 3, 4}, notification.GetNewValue())
	}
	mockFeature.AssertExpectations(t)
}

func TestNotificationAdd(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockObject.EXPECT().EClass().Return(newFeatureIDClass(t, mockFeature, 1)).Maybe()
	{
		notification := NewNotificationByFeature(mockObject, SET, mockFeature, 1, 2, NO_INDEX)
		assert.False(t, notification.Add(nil))
	}
	{
		notification := NewNotificationByFeature(mockObject, SET, mockFeature, 1, 2, NO_INDEX)
		other := NewNotificationByFeature(mockObject, SET, mockFeature, 1, 2, NO_INDEX)
		assert.False(t, notification.Add(other))
	}
	{
		obj1 := NewMockEObject(t)
		obj2 := NewMockEObject(t)
		notification := NewNotificationByFeature(mockObject, ADD, mockFeature, nil, obj1, NO_INDEX)
		other := NewNotificationByFeature(mockObject, ADD, mockFeature, nil, obj2, NO_INDEX)
		assert.True(t, notification.Add(other))
		mockObject.EXPECT().ENotify(notification).Once()
		mockObject.EXPECT().ENotify(other).Once()
		notification.Dispatch()
		mockObject.AssertExpectations(t)
	}
	{
		mockObj := NewMockEObject(t)
		notification := NewNotificationByFeature(mockObject, ADD, mockFeature, nil, mockObj, NO_INDEX)
		mockOther := &MockENotification{}
		mockNotifier := NewMockENotifier(t)
		mockOther.EXPECT().GetEventType().Return(SET)
		mockOther.EXPECT().GetNotifier().Return(mockNotifier)
		assert.True(t, notification.Add(mockOther))
		mockObject.EXPECT().ENotify(notification).Once()
		mockNotifier.EXPECT().ENotify(mockOther).Once()
		notification.Dispatch()
		mockObject.AssertExpectations(t)
		mockOther.AssertExpectations(t)
		mockNotifier.AssertExpectations(t)
	}
	mockFeature.AssertExpectations(t)
}

// newFeatureIDClass returns a class whose ID of feature is featureID: the ID of a feature in the
// class of an object, which differs from its ID in the class declaring it under multiple inheritance
func newFeatureIDClass(t *testing.T, feature EStructuralFeature, featureID int) *MockEClass {
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureID(feature).Return(featureID)
	return mockClass
}

// a REMOVE before the removals of a REMOVE_MANY keeps all their positions
func TestNotification_MergeRemoveBeforeRemoveMany(t *testing.T) {
	o := NewMockEObject(t)
	n := NewNotificationByFeatureID(o, REMOVE_MANY, 1, []any{"b", "c"}, []any{5, 6}, NO_INDEX)
	assert.True(t, n.Merge(NewNotificationByFeatureID(o, REMOVE, 1, "a", nil, 0)))
	assert.Equal(t, []any{"a", "b", "c"}, n.GetOldValue())
	assert.Equal(t, []any{0, 5, 6}, n.GetNewValue())
}
