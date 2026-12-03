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

func TestAbstractNotifier(t *testing.T) {
	notifier := &AbstractENotifier{}
	notifier.SetInterfaces(notifier)
	assert.Equal(t, notifier, notifier.GetInterfaces())
	assert.Equal(t, notifier, notifier.AsENotifier())
	assert.Equal(t, notifier, notifier.AsENotifierInternal())
	assert.Nil(t, notifier.EBasicAdapters())
	assert.False(t, notifier.EBasicHasAdapters())
	assert.NotNil(t, notifier.EAdapters())
	assert.True(t, notifier.EAdapters().Empty())
	assert.False(t, notifier.EDeliver())
	assert.Panics(t, func() {
		notifier.ESetDeliver(false)
	})
}

func TestNotifierNotification(t *testing.T) {
	notifier := &AbstractENotifier{}
	notifier.SetInterfaces(notifier)
	notification := &notifierNotification{notifier: notifier}

	assert.Equal(t, notifier, notification.GetNotifier())
	assert.Equal(t, nil, notification.GetFeature())
	assert.Equal(t, -1, notification.GetFeatureID())
}

// EAdapters().Clear() tells each adapter it is removed and unsets its target, as EMF's didClear
// which calls didRemove for each old element: the adapters kept their target, and a content
// adapter stayed on every contained object (audit A09).
func TestNotifierAdaptersClear(t *testing.T) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	kids := GetFactory().CreateEReference()
	kids.SetName("kids")
	kids.SetEType(node)
	kids.SetUpperBound(-1)
	kids.SetContainment(true)
	node.GetEStructuralFeatures().Add(kids)
	root := NewDynamicEObjectImpl()
	root.SetEClass(node)
	child := NewDynamicEObjectImpl()
	child.SetEClass(node)
	root.EGet(kids).(EList).Add(child)

	plain := NewMockEAdapter(t)
	plain.EXPECT().SetTarget(root).Once()
	content := NewEContentAdapter()
	root.EAdapters().Add(plain)
	root.EAdapters().Add(content)
	require.True(t, child.EAdapters().Contains(content))

	plain.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetEventType() == REMOVING_ADAPTER && n.GetOldValue() == plain && n.GetNotifier() == root
	})).Once()
	plain.EXPECT().UnSetTarget(root).Once()
	root.EAdapters().Clear()
	assert.True(t, root.EAdapters().Empty())
	assert.False(t, child.EAdapters().Contains(content), "the content adapter is removed from the contents")
}
