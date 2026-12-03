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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNotificationChainAdd(t *testing.T) {
	chain := NewNotificationChain()
	assert.False(t, chain.Add(nil))

	mockNotif1 := &MockENotification{}
	assert.True(t, chain.Add(mockNotif1))

	mockNotif2 := &MockENotification{}
	mockNotif1.EXPECT().Merge(mockNotif2).Return(true).Once()
	assert.False(t, chain.Add(mockNotif2))

	mockNotif3 := &MockENotification{}
	mockNotif1.EXPECT().Merge(mockNotif3).Return(false).Once()
	assert.True(t, chain.Add(mockNotif3))

	mockNotif1.AssertExpectations(t)
	mockNotif2.AssertExpectations(t)
	mockNotif3.AssertExpectations(t)
}

// BenchmarkNotificationChainClear clears the n children of an owner with a content adapter: the
// container of each child is unset, each with a notification added to the chain of the Clear.
func BenchmarkNotificationChainClear(b *testing.B) {
	m := newContainsModel()
	for _, n := range []int{1000, 4000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for range b.N {
				b.StopTimer()
				owner := m.newOwner()
				owner.EAdapters().Add(NewEContentAdapter())
				children := owner.EGet(m.children).(EList)
				for _, item := range m.newItems(n) {
					children.Add(item)
				}
				b.StartTimer()
				children.Clear()
			}
		})
	}
}

// TestNotificationChainAddMergesSameKeyOnly checks a long chain asks only the notifications of the
// notifier and the feature ID of a new notification to merge it.
func TestNotificationChainAddMergesSameKeyOnly(t *testing.T) {
	const n = 1000
	// n SET notifications of n features of one notifier
	notifier := NewMockEObject(t)
	chain := NewNotificationChain()
	notifications := make([]*notification, n)
	for i := range n {
		notifications[i] = NewNotificationByFeatureID(notifier, SET, i, nil, i, NO_INDEX)
		assert.True(t, chain.Add(notifications[i]))
	}
	// a notification of another feature of the notifier, given by feature: each Merge of a
	// notification of the chain reads its feature ID (the same notifier), from the class of the
	// notifier
	mockClass := NewMockEClass(t)
	notifier.EXPECT().EClass().Return(mockClass)
	otherFeature := NewMockEStructuralFeature(t)
	mockClass.EXPECT().GetFeatureID(otherFeature).Return(n).Once()
	assert.True(t, chain.Add(NewNotificationByFeature(notifier, SET, otherFeature, nil, "other", NO_INDEX)))

	// a notification of a feature of the chain is merged into its notification
	feature := NewMockEStructuralFeature(t)
	mockClass.EXPECT().GetFeatureID(feature).Return(500)
	assert.False(t, chain.Add(NewNotificationByFeature(notifier, SET, feature, nil, "same", NO_INDEX)))
	assert.Equal(t, "same", notifications[500].GetNewValue())
	assert.Equal(t, n+1, chain.notifications.Size())

	// REMOVE notifications of the same notifier and feature merge into a REMOVE_MANY
	remove := NewNotificationByFeatureID(notifier, REMOVE, n+1, "a", nil, 0)
	assert.True(t, chain.Add(remove))
	assert.False(t, chain.Add(NewNotificationByFeatureID(notifier, REMOVE, n+1, "b", nil, 1)))
	assert.Equal(t, REMOVE_MANY, remove.GetEventType())
	assert.Equal(t, []any{"a", "b"}, remove.GetOldValue())
}

// TestNotificationChainAddWithOtherNotifications checks a long chain holding a notification of
// another type asks all its notifications to merge a new one.
func TestNotificationChainAddWithOtherNotifications(t *testing.T) {
	chain := NewNotificationChain()
	notifiers := make([]EObject, 100)
	notifications := make([]*notification, 100)
	for i := range notifiers {
		notifiers[i] = NewMockEObject(t)
		notifications[i] = NewNotificationByFeatureID(notifiers[i], SET, 1, nil, i, NO_INDEX)
		assert.True(t, chain.Add(notifications[i]))
	}
	mockNotification := NewMockENotification(t)
	mockNotification.EXPECT().GetEventType().Return(ADD).Maybe()
	assert.True(t, chain.Add(mockNotification))

	merged := NewNotificationByFeatureID(NewMockEObject(t), SET, 1, nil, "merged", NO_INDEX)
	mockNotification.EXPECT().Merge(merged).Return(true).Once()
	assert.False(t, chain.Add(merged))

	same := NewNotificationByFeatureID(notifiers[50], SET, 1, nil, "same", NO_INDEX)
	assert.False(t, chain.Add(same))
	assert.Equal(t, "same", notifications[50].GetNewValue())
	assert.Equal(t, 101, chain.notifications.Size())
}
