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
	"sync"
	"sync/atomic"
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

// EAdapters().Set removes the replaced adapter from the notifier and adds the new one: the replaced
// one kept its target, and the new one got none (soft.ts audit A11)
func TestNotifierAdaptersSet(t *testing.T) {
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
	root.EAdapters().Add(plain)

	plain.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetEventType() == REMOVING_ADAPTER && n.GetOldValue() == plain && n.GetNotifier() == root
	})).Once()
	plain.EXPECT().UnSetTarget(root).Once()
	content := NewEContentAdapter()
	root.EAdapters().Set(0, content)
	assert.True(t, child.EAdapters().Contains(content), "the content adapter spreads to the contents")

	// the same adapter set again stays in place
	root.EAdapters().Set(0, content)
	assert.True(t, root.EAdapters().Contains(content))
	assert.True(t, child.EAdapters().Contains(content))
}

type benchNotifyAdapter struct {
	AbstractEAdapter
	count int
}

func (a *benchNotifyAdapter) NotifyChanged(notification ENotification) {
	a.count++
}

// the adapters notified are the adapters of the object when the notification is sent, as EMF: an
// adapter removing itself made the next one miss the notification, and an adapter added received
// it (audit A03)
func TestENotify_AdaptersChangedDuringDispatch(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)
	o := NewDynamicEObjectImpl()
	o.SetEClass(eClass)

	calls := []string{}
	newAdapter := func(name string) *dispatchTestAdapter {
		return &dispatchTestAdapter{name: name, calls: &calls}
	}
	a1, a2, a3, added := newAdapter("a1"), newAdapter("a2"), newAdapter("a3"), newAdapter("added")
	// a1 is a one-shot adapter, a2 adds another one
	a1.onSet = func() { o.EAdapters().Remove(a1) }
	a2.onSet = func() {
		if !o.EAdapters().Contains(added) {
			o.EAdapters().Add(added)
		}
	}
	o.EAdapters().AddAll(NewImmutableEList([]any{a1, a2, a3}))

	o.ESet(name, "x")
	assert.Equal(t, []string{"a1", "a2", "a3"}, calls)

	calls = calls[:0]
	o.ESet(name, "y")
	assert.Equal(t, []string{"a2", "a3", "added"}, calls)
}

// the adapters notified are not changed by the changes of the list in place during the dispatch,
// a nested notification included: the list copies the adapters given to the notification first
func TestENotify_AdaptersChangedInPlaceDuringDispatch(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)
	o := NewDynamicEObjectImpl()
	o.SetEClass(eClass)

	calls := []string{}
	newAdapter := func(name string) *dispatchTestAdapter {
		return &dispatchTestAdapter{name: name, calls: &calls}
	}
	a1, a2, a3, a4, x, y := newAdapter("a1"), newAdapter("a2"), newAdapter("a3"), newAdapter("a4"), newAdapter("x"), newAdapter("y")
	done := false
	a1.onSet = func() {
		if done {
			return
		}
		done = true
		adapters := o.EAdapters()
		// in place first: an insert in a full list grows it in another array
		adapters.Set(adapters.IndexOf(a4), y) // [a1 a2 a3 y]
		adapters.Move(1, 2)                   // [a1 a3 a2 y]
		adapters.Insert(1, x)                 // [a1 x a3 a2 y]
		// a nested notification to the changed adapters, then a change in place after it
		o.ESet(name, "nested")
		adapters.RemoveRange(0, 2) // [a3 a2 y]
	}
	o.EAdapters().AddAll(NewImmutableEList([]any{a1, a2, a3, a4}))

	o.ESet(name, "x")
	// a1, then the nested notification to the changed adapters, then the rest of the adapters when
	// the outer notification was sent
	assert.Equal(t, []string{"a1", "a1", "x", "a3", "a2", "y", "a2", "a3", "a4"}, calls)
	assert.Equal(t, []any{a3, a2, y}, o.EAdapters().ToArray())

	calls = calls[:0]
	o.EAdapters().Clear()
	o.ESet(name, "y")
	assert.Empty(t, calls)
}

type countingTestAdapter struct {
	AbstractEAdapter
	count atomic.Int64
}

func (a *countingTestAdapter) NotifyChanged(notification ENotification) {
	a.count.Add(1)
}

// notifications sent to an object by several goroutines at the same time only read its adapters
// (go test -race)
func TestENotify_Concurrent(t *testing.T) {
	o := NewDynamicEObjectImpl()
	adapters := []*countingTestAdapter{{}, {}, {}}
	for _, a := range adapters {
		o.EAdapters().Add(a)
	}
	notification := NewNotificationByFeatureID(o, SET, -1, nil, nil, NO_INDEX)
	const goroutines, notifications = 4, 1000
	var wg sync.WaitGroup
	for range goroutines {
		wg.Go(func() {
			for range notifications {
				o.ENotify(notification)
			}
		})
	}
	wg.Wait()
	for _, a := range adapters {
		assert.Equal(t, int64(goroutines*notifications), a.count.Load())
	}
}
