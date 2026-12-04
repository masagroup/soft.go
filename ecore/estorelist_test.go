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
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestEStoreList_Constructors(t *testing.T) {
	{
		mockOwner := NewMockEObject(t)
		mockFeature := NewMockEStructuralFeature(t)
		mockStore := NewMockEStore(t)
		mockFeature.EXPECT().IsUnique().Return(true).Once()
		mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
		list := NewEStoreList(mockOwner, mockFeature, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 0, list.Size())
	}
	{
		mockOwner := NewMockEObject(t)
		mockReference := NewMockEReference(t)
		mockStore := NewMockEStore(t)
		mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
		mockReference.EXPECT().IsUnique().Return(false).Once()
		mockReference.EXPECT().IsContainment().Return(true).Once()
		mockReference.EXPECT().IsResolveProxies().Return(false).Once()
		mockReference.EXPECT().GetEOpposite().Return(nil).Once()
		list := NewEStoreList(mockOwner, mockReference, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 0, list.Size())
	}
	{
		mockOwner := NewMockEObject(t)
		mockReference := NewMockEReference(t)
		mockOpposite := NewMockEReference(t)
		mockStore := NewMockEStore(t)
		mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
		mockReference.EXPECT().IsUnique().Return(true).Once()
		mockReference.EXPECT().IsContainment().Return(true).Once()
		mockReference.EXPECT().IsResolveProxies().Return(false).Once()
		mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
		list := NewEStoreList(mockOwner, mockReference, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 0, list.Size())
	}
	{
		mockOwner := NewMockEObject(t)
		mockReference := NewMockEReference(t)
		mockStore := NewMockEStore(t)
		mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
		mockReference.EXPECT().IsUnique().Return(true).Once()
		mockReference.EXPECT().IsContainment().Return(false).Once()
		mockReference.EXPECT().IsResolveProxies().Return(false).Once()
		mockReference.EXPECT().GetEOpposite().Return(nil).Once()
		list := NewEStoreList(mockOwner, mockReference, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 0, list.Size())
	}
	{
		mockOwner := NewMockEObject(t)
		mockReference := NewMockEReference(t)
		mockOpposite := NewMockEReference(t)
		mockStore := NewMockEStore(t)
		mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
		mockReference.EXPECT().IsUnique().Return(true).Once()
		mockReference.EXPECT().IsContainment().Return(false).Once()
		mockReference.EXPECT().IsResolveProxies().Return(false).Once()
		mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
		list := NewEStoreList(mockOwner, mockReference, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 0, list.Size())
	}
}

func TestEStoreList_Accessors(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())
	assert.Equal(t, mockOwner, list.GetOwner())
	assert.Equal(t, mockOwner, list.GetNotifier())
	assert.Equal(t, mockFeature, list.GetFeature())
	assert.Equal(t, mockStore, list.GetEStore())
	assert.Equal(t, false, list.IsCache())

	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureID(mockFeature).Return(0).Once()
	mockOwner.EXPECT().EClass().Return(mockClass).Once()
	assert.Equal(t, 0, list.GetFeatureID())
	mock.AssertExpectationsForObjects(t, mockOwner, mockClass, mockFeature, mockStore)
}

func TestEStoreList_Add(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())

	// already present
	mockStore.EXPECT().Contains(mockOwner, mockFeature, 1).Return(true).Once()
	assert.False(t, list.Add(1))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// add 1 to the list
	mockStore.EXPECT().Contains(mockOwner, mockFeature, 1).Return(false).Once()
	mockStore.EXPECT().Add(mockOwner, mockFeature, 0, 1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Add(1))
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// add 2 to the list
	mockStore.EXPECT().Contains(mockOwner, mockFeature, 2).Return(false).Once()
	mockStore.EXPECT().Add(mockOwner, mockFeature, 1, 2).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == ADD && n.GetNewValue() == 2
	})).Once()
	assert.True(t, list.Add(2))
	assert.Equal(t, 2, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_AddWithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{}).Once()
	list.SetCache(true)
	assert.Equal(t, 0, list.Size())

	mockStore.EXPECT().Add(mockOwner, mockFeature, 0, 1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Add(1))
	assert.Equal(t, 1, list.Size())
}

func TestEStoreList_AddReferenceContainmentNoOpposite(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())

	mockObject := NewMockEObjectInternal(t)
	mockStore.EXPECT().Contains(mockOwner, mockReference, mockObject).Return(false).Once()
	mockStore.EXPECT().Add(mockOwner, mockReference, 0, mockObject).Once()
	mockOwner.EXPECT().EClass().Return(newFeatureIDClass(t, mockReference, 0)).Once()
	mockObject.EXPECT().EInverseAdd(mockOwner, EOPPOSITE_FEATURE_BASE-0, nil, nil).Return(nil).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Add(mockObject))
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject)

}

func TestEStoreList_AddReferenceContainmentOpposite(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())

	mockObject := NewMockEObjectInternal(t)
	mockClass := NewMockEClass(t)
	mockStore.EXPECT().Contains(mockOwner, mockReference, mockObject).Return(false).Once()
	mockStore.EXPECT().Add(mockOwner, mockReference, 0, mockObject).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(1).Once()
	mockObject.EXPECT().EInverseAdd(mockOwner, 1, nil, nil).Return(nil).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Add(mockObject))
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockClass, mockOpposite)
}

func TestEStoreList_AddWithNotification(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockNotifications := NewMockENotificationChain(t)
	mockClass := NewMockEClass(t)
	mockAdapter := NewMockEAdapter(t)
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())

	// add 1
	mockStore.EXPECT().Add(mockOwner, mockFeature, 0, 2).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().EClass().Return(mockClass)
	mockClass.EXPECT().GetFeatureID(mockFeature).Return(1)
	mockNotifications.EXPECT().Add(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetFeatureID() == 1 && n.GetEventType() == ADD && n.GetNewValue() == 2
	})).Return(true).Once()
	assert.Equal(t, mockNotifications, list.AddWithNotification(2, mockNotifications))
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockClass, mockFeature, mockStore, mockAdapter, mockNotifications)
}

func TestEStoreList_Insert(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())

	assert.Panics(t, func() {
		list.Insert(-1, 0)
	})
	mock.AssertExpectationsForObjects(t, mockStore)

	assert.Panics(t, func() {
		list.Insert(2, 0)
	})
	mock.AssertExpectationsForObjects(t, mockStore)

	mockStore.EXPECT().Contains(mockOwner, mockFeature, 1).Return(false).Once()
	mockStore.EXPECT().Add(mockOwner, mockFeature, 0, 1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	list.Insert(0, 1)
}

func TestEStoreList_Insert_WithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	list.SetCache(true)
	assert.Equal(t, 0, list.Size())

	mockStore.EXPECT().Add(mockOwner, mockFeature, 0, 1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Insert(0, 1))
	assert.Equal(t, 1, list.Size())
}

func TestEStoreList_AddAll(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())

	mockStore.EXPECT().AddAll(mockOwner, mockFeature, 0, mock.Anything).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.AddAll(NewImmutableEList([]any{1})))
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_InsertAll(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())

	// invalid index
	assert.Panics(t, func() {
		list.InsertAll(-1, NewImmutableEList([]any{}))
	})
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// single element inserted
	mockStore.EXPECT().AddAll(mockOwner, mockFeature, 0, mock.Anything).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == ADD && n.GetNewValue() == 1
	})).Once()
	assert.True(t, list.InsertAll(0, NewImmutableEList([]any{1})))
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// already present element
	mockStore.EXPECT().Get(mockOwner, mockFeature, 0).Return(1).Once()
	assert.False(t, list.InsertAll(0, NewImmutableEList([]any{1})))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// already present and new one
	mockStore.EXPECT().Get(mockOwner, mockFeature, 0).Return(1).Once()
	mockStore.EXPECT().AddAll(mockOwner, mockFeature, 0, mock.Anything).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == ADD
	})).Once()
	assert.True(t, list.InsertAll(0, NewImmutableEList([]any{1, 2})))
	assert.Equal(t, 2, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_MoveObject(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObjectInternal(t)
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 2, list.Size())

	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(-1).Once()
	assert.Panics(t, func() {
		list.MoveObject(1, 1)
	})
	// an index out of bounds is refused before the store is changed (audit B09)
	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(0).Once()
	assert.Panics(t, func() {
		list.MoveObject(2, 1)
	})
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockObject)

	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(0).Once()
	mockStore.EXPECT().Move(mockOwner, mockFeature, 0, 1, true).Return(mockObject).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == MOVE
	})).Once()
	list.MoveObject(1, 1)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockObject)
}

func TestEStoreList_Move(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObjectInternal(t)
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 2, list.Size())

	assert.Panics(t, func() {
		list.Move(-1, 1)
	})
	assert.Panics(t, func() {
		list.Move(0, 2)
	})
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockObject)

	mockStore.EXPECT().Move(mockOwner, mockFeature, 0, 1, true).Return(mockObject).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == MOVE
	})).Once()
	list.Move(0, 1)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockObject)
}

func TestEStoreList_Move_WithCache(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	list.SetCache(true)
	assert.Equal(t, 1, list.Size())

	mockStore.EXPECT().Move(mockOwner, mockFeature, 0, 0, false).Return(mockObject).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	list.Move(0, 0)
}

func TestEStoreList_Get_WithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{2}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	list.SetCache(true)
	assert.Equal(t, 1, list.Size())
	assert.Equal(t, 2, list.Get(0))
}

func TestEStoreList_Get_NoProxy(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObject(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())

	mockStore.EXPECT().Get(list.owner, list.feature, 0).Return(mockObject).Once()
	assert.Equal(t, mockObject, list.Get(0))
}

func TestEStoreList_Get_Proxy(t *testing.T) {
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObjectInternal(t)
	mockResolved := NewMockEObjectInternal(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockOpposite)

	// no proxy object
	mockStore.EXPECT().Get(list.owner, list.feature, 0).Return(mockObject).Once()
	mockObject.EXPECT().EIsProxy().Return(false).Once()
	assert.Equal(t, mockObject, list.Get(0))
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockOpposite, mockResolved)

	// proxy object
	mockClass := NewMockEClass(t)
	mockStore.EXPECT().Get(list.owner, list.feature, 0).Return(mockObject).Once()
	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockObject.EXPECT().EInverseRemove(mockOwner, 0, nil, nil).Return(nil).Once()
	mockResolved.EXPECT().EInternalContainer().Return(nil).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	mockResolved.EXPECT().EClass().Return(mockClass).Once()
	mockResolved.EXPECT().EInverseAdd(mockOwner, 0, nil, nil).Return(nil).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, mockResolved, list.Get(0))
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockOpposite, mockResolved, mockClass)
}

func TestEStoreList_Get_Proxy_WithCache(t *testing.T) {
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObjectInternal(t)
	mockResolved := NewMockEObjectInternal(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	list.SetCache(true)
	require.NotNil(t, list)
	require.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockOpposite)

	mockClass := NewMockEClass(t)
	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockObject.EXPECT().EInverseRemove(mockOwner, 0, nil, nil).Return(nil).Once()
	mockResolved.EXPECT().EInternalContainer().Return(nil).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(0).Once()
	mockResolved.EXPECT().EClass().Return(mockClass).Once()
	mockResolved.EXPECT().EInverseAdd(mockOwner, 0, nil, nil).Return(nil).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	require.Equal(t, mockResolved, list.Get(0))

}

func TestEStoreList_Set(t *testing.T) {
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockNewObject := NewMockEObjectInternal(t)
	mockOldObject := NewMockEObjectInternal(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsResolveProxies().Return(false).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(2).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 2, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)

	assert.Panics(t, func() {
		list.Set(-1, mockNewObject)
	})
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockNewObject)

	// the element at another index: checked with the build tag ecore_check only
	if Checks {
		mockStore.EXPECT().IndexOf(list.owner, list.feature, mockNewObject).Return(1).Once()
		assert.Panics(t, func() {
			list.Set(0, mockNewObject)
		})
		mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockNewObject)

		mockStore.EXPECT().IndexOf(list.owner, list.feature, mockNewObject).Return(-1).Once()
	}
	mockStore.EXPECT().Set(list.owner, list.feature, 0, mockNewObject, true).Return(mockOldObject).Once()
	mockOwner.EXPECT().EClass().Return(newFeatureIDClass(t, mockReference, 0)).Once()
	mockOldObject.EXPECT().EInverseRemove(mockOwner, EOPPOSITE_FEATURE_BASE-0, nil, nil).Return(nil).Once()
	mockOwner.EXPECT().EClass().Return(newFeatureIDClass(t, mockReference, 0)).Once()
	mockNewObject.EXPECT().EInverseAdd(mockOwner, EOPPOSITE_FEATURE_BASE-0, nil, nil).Return(nil).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, mockOldObject, list.Set(0, mockNewObject))
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockNewObject, mockOldObject)

}

func TestEStoreList_Set_WithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{1}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	list.SetCache(true)
	assert.Equal(t, 1, list.Size())

	mockStore.EXPECT().Set(mockOwner, mockFeature, 0, 2, false).Return(4).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, 1, list.Set(0, 2))
	assert.Equal(t, 1, list.Size())
}

func TestEStoreList_SetWithNotification(t *testing.T) {
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockNewObject := NewMockEObjectInternal(t)
	mockOldObject := NewMockEObjectInternal(t)
	mockAdapter := NewMockEAdapter(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(true).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockOpposite)

	mockStore.EXPECT().Set(list.owner, list.feature, 0, mockNewObject, true).Return(mockOldObject).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	assert.NotNil(t, list.SetWithNotification(0, mockNewObject, nil))
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockOpposite, mockNewObject, mockOldObject)
}

func TestEStoreList_RemoveAt(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())

	assert.Panics(t, func() {
		list.RemoveAt(-1)
	})
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, 1, list.RemoveAt(0))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_Remove(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())

	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(-1).Once()
	assert.False(t, list.Remove(1))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(0).Once()
	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Remove(1))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_RemoveWithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{1}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	require.Equal(t, 1, list.Size())
	list.SetCache(true)

	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, false).Return(1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Remove(1))
}

func TestEStoreList_RemoveWithNotification(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	mockNotifications := NewMockENotificationChain(t)
	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(-1).Once()
	assert.Equal(t, mockNotifications, list.RemoveWithNotification(1, mockNotifications))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockNotifications)

	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, 1).Return(0).Once()
	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, mockNotifications, list.RemoveWithNotification(1, mockNotifications))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockNotifications)
}

func TestEStoreList_RemoveAll(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	mockStore.EXPECT().Get(mockOwner, mockFeature, 0).Return(1).Once()
	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(1).Once()
	mockOwner.EXPECT().EDeliver().Return(false)
	list.RemoveAll(NewImmutableEList([]any{1}))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

}

func TestEStoreList_Size(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_Clear(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// empty list
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{}).Once()
	mockStore.EXPECT().Clear(mockOwner, mockFeature).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == REMOVE_MANY && n.GetNewValue() == nil && len(n.GetOldValue().([]any)) == 0
	}))
	list.Clear()
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockAdapter)

	// single element list
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{1}).Once()
	mockStore.EXPECT().Clear(mockOwner, mockFeature).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == REMOVE && n.GetNewValue() == nil && n.GetOldValue() == 1
	}))
	list.Clear()
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockAdapter)

	// multi element list
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{1, 2}).Once()
	mockStore.EXPECT().Clear(mockOwner, mockFeature).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner && n.GetFeature() == mockFeature && n.GetEventType() == REMOVE_MANY && n.GetNewValue() == nil && reflect.DeepEqual(n.GetOldValue(), []any{1, 2})
	}))
	list.Clear()
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockAdapter)
}

func TestEStoreList_ClearWithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	list.SetCache(true)

	mockStore.EXPECT().Clear(mockOwner, mockFeature).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, 0, list.Size())
	list.Clear()
}

func TestEStoreList_Empty(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())
	assert.True(t, list.Empty())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

func TestEStoreList_Contains(t *testing.T) {
	{
		mockOwner := NewMockEObject(t)
		mockFeature := NewMockEStructuralFeature(t)
		mockStore := NewMockEStore(t)
		mockObject := NewMockEObject(t)
		mockFeature.EXPECT().IsUnique().Return(true).Once()
		mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
		list := NewEStoreList(mockOwner, mockFeature, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 1, list.Size())
		mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

		mockStore.EXPECT().Contains(mockOwner, mockFeature, mockObject).Return(true).Once()
		assert.True(t, list.Contains(mockObject))
		mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockObject)
	}
	{
		mockOwner := NewMockEObjectInternal(t)
		mockReference := NewMockEReference(t)
		mockOpposite := NewMockEReference(t)
		mockStore := NewMockEStore(t)
		mockObject := NewMockEObjectInternal(t)
		mockResolved := NewMockEObjectInternal(t)
		mockReference.EXPECT().IsUnique().Return(true).Once()
		mockReference.EXPECT().IsContainment().Return(false).Once()
		mockReference.EXPECT().IsResolveProxies().Return(true).Once()
		mockReference.EXPECT().GetEOpposite().Return(nil).Once()
		mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
		list := NewEStoreList(mockOwner, mockReference, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 1, list.Size())
		mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockOpposite)

		mockStore.EXPECT().Contains(mockOwner, mockReference, mockResolved).Return(false).Once()
		mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
		mockObject.EXPECT().EIsProxy().Return(true).Once()
		mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Once()
		assert.True(t, list.Contains(mockResolved))
	}
}

func TestEStoreList_IndexOf(t *testing.T) {
	{
		mockOwner := NewMockEObject(t)
		mockFeature := NewMockEStructuralFeature(t)
		mockStore := NewMockEStore(t)
		mockObject := NewMockEObject(t)
		mockFeature.EXPECT().IsUnique().Return(true).Once()
		mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
		list := NewEStoreList(mockOwner, mockFeature, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 1, list.Size())
		mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

		mockStore.EXPECT().IndexOf(mockOwner, mockFeature, mockObject).Return(1).Once()
		assert.Equal(t, 1, list.IndexOf(mockObject))
		mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockObject)
	}
	{
		mockOwner := NewMockEObjectInternal(t)
		mockReference := NewMockEReference(t)
		mockOpposite := NewMockEReference(t)
		mockStore := NewMockEStore(t)
		mockObject := NewMockEObjectInternal(t)
		mockResolved := NewMockEObjectInternal(t)
		mockReference.EXPECT().IsUnique().Return(true).Once()
		mockReference.EXPECT().IsContainment().Return(false).Once()
		mockReference.EXPECT().IsResolveProxies().Return(true).Once()
		mockReference.EXPECT().GetEOpposite().Return(nil).Once()
		mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
		list := NewEStoreList(mockOwner, mockReference, mockStore)
		require.NotNil(t, list)
		assert.Equal(t, 1, list.Size())
		mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore, mockObject, mockOpposite)

		mockStore.EXPECT().IndexOf(mockOwner, mockReference, mockResolved).Return(-1).Once()
		mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
		mockObject.EXPECT().EIsProxy().Return(true).Once()
		mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Once()
		assert.Equal(t, 0, list.IndexOf(mockResolved))

		// an element which is not an object cannot be a resolution: no read of the values
		mockStore.EXPECT().IndexOf(mockOwner, mockReference, "a").Return(-1).Once()
		assert.Equal(t, -1, list.IndexOf("a"))
		mockStore.EXPECT().Contains(mockOwner, mockReference, "a").Return(false).Once()
		assert.False(t, list.Contains("a"))
	}
}

func TestEStoreList_Iterator(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 0, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
	assert.NotNil(t, list.Iterator())
}

func TestEStoreList_ToArray(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockResolved := NewMockEObjectInternal(t)
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)

	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject})
	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, []any{mockResolved}, list.ToArray())
}

func TestEStoreList_ToArray_WithCache(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockResolved := NewMockEObjectInternal(t)
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	list.SetCache(true)
	require.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)

	mockObject.EXPECT().EIsProxy().Return(true).Once()
	mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, []any{mockResolved}, list.ToArray())
}

func TestEStoreList_All_Data(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	list := NewEStoreList(mockOwner, mockFeature, nil)
	require.NotNil(t, list)
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	list.AddAll(NewImmutableEList([]any{1, 2}))
	assert.Equal(t, []any{1, 2}, slices.Collect(list.All()))
}

func TestEStoreList_All_Store(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	mockStore.EXPECT().All(mockOwner, mockFeature).Return(func(yield func(any) bool) {
		for _, v := range []int{1, 2} {
			if !yield(v) {
				return
			}
		}
	}).Once()
	assert.Equal(t, []any{1, 2}, slices.Collect(list.All()))
}

func TestEStoreList_RemoveRange(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockObject := &mock.Mock{}
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(mockObject).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner &&
			n.GetFeature() == mockFeature &&
			n.GetEventType() == REMOVE &&
			n.GetNewValue() == nil &&
			n.GetOldValue() == mockObject
	}))
	list.RemoveRange(0, 1)
	assert.Equal(t, 1, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockAdapter)
}

func TestEStoreList_RemoveRange_WithCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{1, 2}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	require.Equal(t, 2, list.Size())
	list.SetCache(true)

	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, false).Return(1).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	list.RemoveRange(0, 1)
	assert.Equal(t, 1, list.Size())
}

func TestEStoreList_RemoveRange_Many(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockObject := &mock.Mock{}
	mockObject2 := &mock.Mock{}
	mockAdapter := NewMockEAdapter(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(mockObject).Once()
	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).Return(mockObject2).Once()
	mockOwner.EXPECT().EDeliver().Return(true).Once()
	mockOwner.EXPECT().EAdapters().Return(NewImmutableEList([]any{mockAdapter})).Once()
	mockOwner.EXPECT().ENotify(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == mockOwner &&
			n.GetFeature() == mockFeature &&
			n.GetEventType() == REMOVE_MANY &&
			reflect.DeepEqual(n.GetNewValue(), []any{0, 1}) &&
			reflect.DeepEqual(n.GetOldValue(), []any{mockObject, mockObject2})
	}))
	list.RemoveRange(0, 2)
	assert.Equal(t, 0, list.Size())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore, mockAdapter)
}

func TestEStoreList_GetUnResolvedList(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(0).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
	assert.NotNil(t, list.GetUnResolvedList())
}

func TestEStoreList_GetUnResolvedList_Proxies(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(0).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	assert.NotNil(t, list.GetUnResolvedList())
}

func TestEStoreList_UnResolvedList_Get(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	list.SetCache(true)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	unresolved := list.GetUnResolvedList()
	assert.NotNil(t, unresolved)
	require.Equal(t, mockObject, unresolved.Get(0))
}

func TestEStoreList_UnResolvedList_GetUnResolvedList(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	list.SetCache(true)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	unresolved := list.GetUnResolvedList().(EObjectList)
	assert.NotNil(t, unresolved)
	require.Equal(t, unresolved, unresolved.GetUnResolvedList())
}

func TestEStoreList_UnResolvedList_IndexOf(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	list.SetCache(true)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	unresolved := list.GetUnResolvedList()
	assert.NotNil(t, unresolved)
	require.Equal(t, 0, unresolved.IndexOf(mockObject))
}

func TestEStoreList_UnResolvedList_All_Cache(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	list.SetCache(true)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	unresolved := list.GetUnResolvedList()
	assert.NotNil(t, unresolved)
	require.Equal(t, []any{mockObject}, slices.Collect(unresolved.All()))
}

func TestEStoreList_UnResolvedList_All_NoCache(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	unresolved := list.GetUnResolvedList()
	assert.NotNil(t, unresolved)
	mockStore.EXPECT().All(mockOwner, mockReference).Return(slices.Values([]any{mockObject})).Once()
	require.Equal(t, []any{mockObject}, slices.Collect(unresolved.All()))
}

func TestEStoreList_UnResolvedList_ToArray_NoCache(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)

	unresolved := list.GetUnResolvedList()
	assert.NotNil(t, unresolved)
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	require.Equal(t, []any{mockObject}, unresolved.ToArray())
}

func TestEStoreList_UnResolvedList_ToArray_Cache(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockOwner := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	require.NotNil(t, list)
	list.SetCache(true)
	mock.AssertExpectationsForObjects(t, mockOwner, mockReference, mockStore)
	unresolved := list.GetUnResolvedList()
	assert.NotNil(t, unresolved)
	require.Equal(t, []any{mockObject}, unresolved.ToArray())
}

func TestEStoreLisy_SetCache_EmptyData(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return(nil).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	require.Equal(t, 2, list.Size())
	list.SetCache(true)
	list.SetCache(false)
}

type MockEObjectWithCache struct {
	mock.Mock
	MockEObjectWithCache_Prototype
}

type MockEObjectWithCache_Prototype struct {
	mock *mock.Mock
	MockEObjectInternal_Prototype
	MockECacheProvider_Prototype
}

func (_mp *MockEObjectWithCache_Prototype) SetMock(mock *mock.Mock) {
	_mp.mock = mock
	_mp.MockEObjectInternal_Prototype.SetMock(mock)
	_mp.MockECacheProvider_Prototype.SetMock(mock)
}

type MockEObjectWithCache_Expecter struct {
	MockEObjectInternal_Expecter
	MockECacheProvider_Expecter
}

func (_me *MockEObjectWithCache_Expecter) SetMock(mock *mock.Mock) {
	_me.MockEObject_Expecter.SetMock(mock)
	_me.MockECacheProvider_Expecter.SetMock(mock)
}

func (eMapEntry *MockEObjectWithCache_Prototype) EXPECT() *MockEObjectWithCache_Expecter {
	e := &MockEObjectWithCache_Expecter{}
	e.SetMock(eMapEntry.mock)
	return e
}

type mockConstructorTestingTNewMockEObjectWithCache interface {
	mock.TestingT
	Cleanup(func())
}

// NewMockENotifier creates a new instance of MockENotifier_Prototype. It also registers a testing interface on the mock and a cleanup function to assert the mocks expectations.
func NewMockEObjectWithCache(t mockConstructorTestingTNewMockEObjectWithCache) *MockEObjectWithCache {
	mock := &MockEObjectWithCache{}
	mock.SetMock(&mock.Mock)
	mock.Test(t)
	t.Cleanup(func() { mock.AssertExpectations(t) })
	return mock
}

func TestEStoreList_SetCache_WithData(t *testing.T) {
	mockObject := NewMockEObjectWithCache(t)
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockFeature, mockStore)
	require.NotNil(t, list)
	require.Equal(t, 1, list.Size())
	mockObject.EXPECT().SetCache(true).Once()
	list.SetCache(true)
	mockObject.EXPECT().SetCache(false).Once()
	list.SetCache(false)
}

// The size of a list and of its state on 64-bit platforms: a store-backed object holds a list per
// many-valued feature read, and a write replaces the state.
func TestEStoreList_Sizes(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("64-bit platforms only")
	}
	assert.Equal(t, uintptr(112), unsafe.Sizeof(EStoreList{}))
	assert.Equal(t, uintptr(48), unsafe.Sizeof(eStoreListState{}))
}

func TestEStoreList_Unsettable(t *testing.T) {
	m := newUnsetTestModel()
	owner := NewDynamicEObjectImpl()
	owner.SetEClass(m.c)

	// without store: the list records its set state
	l := NewEStoreList(owner, m.unsettableMany, nil)
	assert.False(t, l.IsSet())
	l.Clear()
	assert.True(t, l.IsSet())
	l.Unset()
	assert.False(t, l.IsSet())

	// with store: the store tells, and unset unsets the feature in the store
	mockStore := NewMockEStore(t)
	mockStore.EXPECT().Size(owner, m.unsettableMany).Return(0).Once()
	l = NewEStoreList(owner, m.unsettableMany, mockStore)
	mockStore.EXPECT().IsSet(owner, m.unsettableMany).Return(true).Once()
	assert.True(t, l.IsSet())
	mockStore.EXPECT().ToArray(owner, m.unsettableMany).Return([]any{}).Once()
	mockStore.EXPECT().Clear(owner, m.unsettableMany).Once()
	mockStore.EXPECT().IsSet(owner, m.unsettableMany).Return(true).Once()
	mockStore.EXPECT().UnSet(owner, m.unsettableMany).Once()
	l.Unset()
	mock.AssertExpectationsForObjects(t, mockStore)
}

func newLockFreeTestList(t *testing.T) *EStoreList {
	attribute := GetFactory().CreateEAttribute()
	attribute.SetName("values")
	attribute.SetEType(GetPackage().GetEString())
	attribute.SetUpperBound(-1)
	attribute.SetUnique(false)
	owner := newTestCompactEStoreEObject(nil)
	list := NewEStoreList(owner, attribute, nil)
	list.SetCache(true)
	require.True(t, list.IsCache())
	return list
}

// Readers read a list without lock while it is changed: each iteration sees a consistent state,
// whose elements are distinct, and never fewer elements than a state seen before.
func TestEStoreList_ConcurrentReadsDuringWrites(t *testing.T) {
	list := newLockFreeTestList(t)
	const count = 2000
	var done atomic.Bool
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			seen := 0
			for !done.Load() {
				values := map[any]bool{}
				for v := range list.All() {
					if values[v] {
						t.Errorf("%v seen twice", v)
						return
					}
					values[v] = true
				}
				if len(values) < seen {
					t.Errorf("%d elements, %d before", len(values), seen)
					return
				}
				seen = len(values)
				if size := list.Size(); size > 0 {
					if v := list.Get(size - 1); v == nil {
						t.Error("nil element")
						return
					}
					if index := list.IndexOf("v0"); index < 0 {
						t.Error("v0 not found")
						return
					}
				}
			}
		})
	}
	for i := range count {
		list.Add(fmt.Sprintf("v%d", i))
		switch i % 100 {
		case 50:
			list.Move(0, i)
			list.Move(i, 0)
		case 75:
			list.Set(i, list.Get(i))
		}
	}
	done.Store(true)
	group.Wait()
	require.Equal(t, count, list.Size())
	for i, v := range list.ToArray() {
		require.Equal(t, fmt.Sprintf("v%d", i), v)
	}
}

// An element is appended past the length of the published cache, without copying it; the other
// changes copy it, so that an append never writes an element a reader of an older state reads.
func TestEStoreList_AppendWithoutCopy(t *testing.T) {
	list := newLockFreeTestList(t)
	for i := range 100 {
		list.Add(i)
	}
	before := list.state.Load()
	list.Add(100)
	after := list.state.Load()
	require.Len(t, before.data, 100)
	require.Len(t, after.data, 101)
	if cap(before.data) > 100 {
		// same array
		assert.Same(t, &before.data[0], &after.data[0])
	}

	// a removal copies: the next append does not write the element of index 100 of after
	list.RemoveAt(100)
	list.Add(-1)
	assert.Equal(t, 100, after.data[100])
	assert.Equal(t, -1, list.Get(100))

	// appends cost amortized O(1): a state and, from time to time, a larger array
	allocs := testing.AllocsPerRun(1000, func() {
		list.Add(0)
	})
	assert.LessOrEqual(t, allocs, 2.0)
}

// The goroutine holding the lock of a list reads it.
func TestEStoreList_ReadsWhileLocked(t *testing.T) {
	list := newLockFreeTestList(t)
	list.Add("a")
	list.Add("b")
	list.Lock()
	runWithin(t, func() {
		assert.Equal(t, 2, list.Size())
		assert.Equal(t, "b", list.Get(1))
		assert.Equal(t, 1, list.IndexOf("b"))
		assert.True(t, list.Contains("a"))
		assert.Equal(t, []any{"a", "b"}, list.ToArray())
		assert.Equal(t, []any{"a", "b"}, list.GetUnResolvedList().ToArray())
		n := 0
		for range list.All() {
			n++
		}
		assert.Equal(t, 2, n)
	})
	list.Unlock()
}

func newSharedStoreList(t *testing.T, owner EObject, feature EStructuralFeature, shared *EStoreListSharedState) *EStoreList {
	t.Helper()
	list := &EStoreList{}
	list.InitializeShared(owner, feature, shared)
	list.SetInterfaces(list)
	return list
}

func TestEStoreListSharedState_NilStore(t *testing.T) {
	assert.Panics(t, func() { NewEStoreListSharedState(nil) })
}

// A list initialized with a shared state does not ask its store for its size when it is made,
// asks it at each Size, and reads its elements from its store.
func TestEStoreList_Shared_Read(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	shared := NewEStoreListSharedState(mockStore)
	list := newSharedStoreList(t, mockOwner, mockFeature, shared)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	assert.Same(t, mockStore, list.GetEStore())
	assert.False(t, list.IsCache())

	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(2) // Size, Empty and the index check of Get
	assert.Equal(t, 2, list.Size())
	assert.False(t, list.Empty())

	mockStore.EXPECT().Get(mockOwner, mockFeature, 1).Return("b").Once()
	assert.Equal(t, "b", list.Get(1))

	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{"a", "b"}).Once()
	assert.Equal(t, []any{"a", "b"}, list.ToArray())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

// The first change of a list sharing a state gives it a state of its own, whose size its store
// still gives, as the content of the store may change by another way (audit E13): the other
// lists sharing the state, and the state, are unchanged.
func TestEStoreList_Shared_AddOwnState(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockOther := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(false).Twice()
	shared := NewEStoreListSharedState(mockStore)
	list := newSharedStoreList(t, mockOwner, mockFeature, shared)
	other := newSharedStoreList(t, mockOther, mockFeature, shared)

	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(3).Twice() // Add checks the size, then adds at it
	mockStore.EXPECT().Add(mockOwner, mockFeature, 3, "d").Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Add("d"))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)

	// its own state asks its store its size, grown by another way meanwhile
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(5).Once()
	assert.Equal(t, 5, list.Size())
	// and appends after the elements added by another way
	mockStore.EXPECT().Size(mockOwner, mockFeature).Return(5).Twice()
	mockStore.EXPECT().Add(mockOwner, mockFeature, 5, "e").Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.True(t, list.Add("e"))
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
	assert.NotSame(t, &shared.state, list.state.Load())
	assert.Equal(t, int32(-1), shared.state.size)

	// the other list still shares the state
	assert.Same(t, &shared.state, other.state.Load())
	mockStore.EXPECT().Size(mockOther, mockFeature).Return(1).Once()
	assert.Equal(t, 1, other.Size())
	mock.AssertExpectationsForObjects(t, mockOther, mockFeature, mockStore)
}

// SetCache on a list sharing a state caches the elements of its store in a state of its own.
func TestEStoreList_Shared_SetCache(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	shared := NewEStoreListSharedState(mockStore)
	list := newSharedStoreList(t, mockOwner, mockFeature, shared)

	// no cache already: nothing to do
	list.SetCache(false)
	assert.Same(t, &shared.state, list.state.Load())

	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{"a", "b"}).Once()
	list.SetCache(true)
	assert.True(t, list.IsCache())
	assert.Equal(t, 2, list.Size())
	assert.Equal(t, "b", list.Get(1))
	assert.Equal(t, int32(-1), shared.state.size)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

// SetEStore on a list sharing a state gives it a state of its own, with the elements of the
// former store when the new one is nil.
func TestEStoreList_Shared_SetEStoreNil(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	shared := NewEStoreListSharedState(mockStore)
	list := newSharedStoreList(t, mockOwner, mockFeature, shared)

	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{"a"}).Once()
	list.SetEStore(nil)
	require.Nil(t, list.GetEStore())
	assert.Equal(t, 1, list.Size())
	assert.Equal(t, "a", list.Get(0))
	assert.Same(t, mockStore, shared.state.store)
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

// Remove, Clear and the loops on the size of IndexOf and Contains work on a list sharing a state.
func TestEStoreList_Shared_RemoveClearIndexOf(t *testing.T) {
	mockOwner := NewMockEObject(t)
	mockFeature := NewMockEStructuralFeature(t)
	mockStore := NewMockEStore(t)
	mockFeature.EXPECT().IsUnique().Return(true).Once()
	shared := NewEStoreListSharedState(mockStore)
	list := newSharedStoreList(t, mockOwner, mockFeature, shared)

	mockStore.EXPECT().IndexOf(mockOwner, mockFeature, "b").Return(1).Once()
	assert.Equal(t, 1, list.IndexOf("b"))

	size := 2
	mockStore.EXPECT().Size(mockOwner, mockFeature).RunAndReturn(func(EObject, EStructuralFeature) int { return size })
	mockStore.EXPECT().Remove(mockOwner, mockFeature, 0, true).RunAndReturn(func(EObject, EStructuralFeature, int, bool) any {
		size--
		return "a"
	}).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	assert.Equal(t, "a", list.RemoveAt(0))
	assert.Equal(t, 1, list.Size())

	mockStore.EXPECT().ToArray(mockOwner, mockFeature).Return([]any{"b"}).Once()
	mockStore.EXPECT().Clear(mockOwner, mockFeature).Run(func(EObject, EStructuralFeature) { size = 0 }).Once()
	mockOwner.EXPECT().EDeliver().Return(false).Once()
	list.Clear()
	assert.Equal(t, 0, list.Size())
	assert.True(t, list.Empty())
	mock.AssertExpectationsForObjects(t, mockOwner, mockFeature, mockStore)
}

// the store gets the elements of AddAll, not the collection of the caller, which may change
// before an asynchronous store writes them
func TestEStoreList_AddAllCopiesTheCollection(t *testing.T) {
	eFactory, eClass, _, names := newStoreObjectsModel()
	owner := eFactory.Create(eClass)
	store := NewMockEStore(t)
	store.EXPECT().Size(owner, names).Return(0).Once()
	var received Collection
	store.EXPECT().AddAll(owner, names, 0, mock.Anything).Run(func(_ EObject, _ EStructuralFeature, _ int, c Collection) { received = c }).Once()
	l := NewEStoreList(owner, names, store)
	source := NewBasicEList([]any{"a", "b"})
	l.AddAll(source)
	source.Clear()
	assert.Equal(t, []any{"a", "b"}, received.ToArray())
}

// as the object lists, a scan of a cached list of proxies compares their resolutions without
// resolving the list: no inverse, no RESOLVE, the proxy stays (audit B08)
func TestEStoreList_IndexOf_Proxy_WithCache(t *testing.T) {
	mockOwner := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObjectInternal(t)
	mockResolved := NewMockEObjectInternal(t)
	mockOther := NewMockEObjectInternal(t)
	mockReference.EXPECT().IsUnique().Return(true).Once()
	mockReference.EXPECT().IsContainment().Return(false).Once()
	mockReference.EXPECT().IsResolveProxies().Return(true).Once()
	mockReference.EXPECT().GetEOpposite().Return(nil).Once()
	mockStore.EXPECT().Size(mockOwner, mockReference).Return(1).Once()
	mockStore.EXPECT().ToArray(mockOwner, mockReference).Return([]any{mockObject}).Once()
	list := NewEStoreList(mockOwner, mockReference, mockStore)
	list.SetCache(true)

	mockObject.EXPECT().EIsProxy().Return(true).Twice()
	mockOwner.EXPECT().EResolveProxy(mockObject).Return(mockResolved).Twice()
	assert.Equal(t, 0, list.IndexOf(mockResolved))
	assert.False(t, list.Contains(mockOther))
	assert.Equal(t, mockObject, list.GetUnResolvedList().Get(0))
}
