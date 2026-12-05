// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import "sync/atomic"

// notifierAdapterList is the adapters of a notifier, a copy on write list as EMF's
// BasicNotifierImpl.EAdapterList: ToArray gives the data of the list, which is copied when changed
// in place after it was given. The notifications are sent to it.
type notifierAdapterList struct {
	BasicEList
	notifier *AbstractENotifier
	// safe is true when data was given by ToArray: a change in place copies it first. Atomic and
	// set once: notifications sent to an object by several goroutines at the same time only read
	// the list, as before the copy on write.
	safe atomic.Bool
}

type notifierNotification struct {
	AbstractNotification
	notifier *AbstractENotifier
}

func (n *notifierNotification) GetNotifier() ENotifier {
	return n.notifier.interfaces.(ENotifier)
}

func (n *notifierNotification) GetFeature() EStructuralFeature {
	return nil
}

func (n *notifierNotification) GetFeatureID() int {
	return -1
}

func newNotifierNotification(notifier *AbstractENotifier, eventType EventType, oldValue any, newValue any, position int) *notifierNotification {
	n := new(notifierNotification)
	n.interfaces = n
	n.eventType = eventType
	n.oldValue = oldValue
	n.newValue = newValue
	n.position = position
	n.notifier = notifier
	return n
}

func newNotifierAdapterList(notifier *AbstractENotifier) *notifierAdapterList {
	l := new(notifierAdapterList)
	l.data = []any{}
	l.isUnique = false
	l.interfaces = l
	l.notifier = notifier
	return l
}

// ToArray returns the adapters of the list, unchanged by the changes of the list, as EMF's
// EAdapterList.data: a change in place copies the data first.
func (l *notifierAdapterList) ToArray() []any {
	if !l.safe.Load() {
		l.safe.Store(true)
	}
	return l.data
}

// ensureSafety copies the data given by ToArray before it is changed in place. An add
// appends after the given length and a clear replaces the data: neither changes the given data.
func (l *notifierAdapterList) ensureSafety() {
	if l.safe.Load() {
		l.data = append(make([]any, 0, cap(l.data)), l.data...)
		l.safe.Store(false)
	}
}

func (l *notifierAdapterList) DoInsert(index int, e any) {
	l.ensureSafety()
	l.BasicEList.DoInsert(index, e)
}

func (l *notifierAdapterList) DoInsertAll(index int, collection Collection) bool {
	l.ensureSafety()
	return l.BasicEList.DoInsertAll(index, collection)
}

func (l *notifierAdapterList) DoMove(oldIndex, newIndex int) any {
	l.ensureSafety()
	return l.BasicEList.DoMove(oldIndex, newIndex)
}

func (l *notifierAdapterList) DoRemove(index int) any {
	l.ensureSafety()
	return l.BasicEList.DoRemove(index)
}

func (l *notifierAdapterList) DoRemoveRange(fromIndex int, toIndex int) []any {
	l.ensureSafety()
	return l.BasicEList.DoRemoveRange(fromIndex, toIndex)
}

func (l *notifierAdapterList) DoSet(index int, elem any) any {
	l.ensureSafety()
	return l.BasicEList.DoSet(index, elem)
}

func (l *notifierAdapterList) DidAdd(index int, elem any) {
	notifier := l.notifier.interfaces.(ENotifier)
	elem.(EAdapter).SetTarget(notifier)
}

func (l *notifierAdapterList) DidRemove(index int, elem any) {
	notifier := l.notifier.interfaces.(ENotifier)
	adapter := elem.(EAdapter)
	if notifier.EDeliver() {
		adapter.NotifyChanged(newNotifierNotification(l.notifier, REMOVING_ADAPTER, elem, nil, index))
	}
	adapter.UnSetTarget(notifier)
}

// DidSet removes the replaced adapter from the notifier and adds the new one: the replaced one kept
// its target, without REMOVING_ADAPTER, and the new one got none, so a content adapter put in place
// by Set did not spread (soft.ts audit A11; EMF's EAdapterList has the same defect).
func (l *notifierAdapterList) DidSet(index int, newElem any, oldElem any) {
	if newElem != oldElem {
		l.DidRemove(index, oldElem)
		l.DidAdd(index, newElem)
	}
}

// DidClear removes each old adapter as DidRemove, as EMF's AbstractEList.didClear: the adapters
// were neither told nor unset (audit A09).
func (l *notifierAdapterList) DidClear(oldObjects []any) {
	for i, elem := range oldObjects {
		l.DidRemove(i, elem)
	}
}

type AbstractENotifier struct {
	interfaces any
}

type ENotifierInternal interface {
	ENotifier
	EBasicHasAdapters() bool
	EBasicAdapters() EList
}

func (notifier *AbstractENotifier) AsENotifier() ENotifier {
	return notifier.interfaces.(ENotifier)
}

func (notifier *AbstractENotifier) AsENotifierInternal() ENotifierInternal {
	return notifier.interfaces.(ENotifierInternal)
}

// SetInterfaces ...
func (notifier *AbstractENotifier) SetInterfaces(interfaces any) {
	notifier.interfaces = interfaces
}

// GetInterfaces ...
func (notifier *AbstractENotifier) GetInterfaces() any {
	return notifier.interfaces
}

func (notifier *AbstractENotifier) EBasicAdapters() EList {
	return nil
}

func (notifier *AbstractENotifier) EBasicHasAdapters() bool {
	adapters := notifier.AsENotifierInternal().EBasicAdapters()
	return adapters != nil && !adapters.Empty()
}

func (notifier *AbstractENotifier) EAdapters() EList {
	return NewEmptyImmutableEList()
}

func (notifier *AbstractENotifier) EDeliver() bool {
	return false
}

func (notifier *AbstractENotifier) ESetDeliver(value bool) {
	panic("operation not supported")
}

func (notifier *AbstractENotifier) ENotify(notification ENotification) {
	n := notifier.AsENotifier()
	if adapters := n.EAdapters(); adapters != nil && n.EDeliver() {
		// the adapters of the notifier when the notification is sent, as EMF: an adapter removing
		// itself in NotifyChanged made the next one miss the notification, an adapter added received
		// it (audit A03). ToArray of the adapters list is unchanged by the changes of the list.
		for _, adapter := range adapters.ToArray() {
			adapter.(EAdapter).NotifyChanged(notification)
		}
	}
}

func (notifier *AbstractENotifier) ENotificationRequired() bool {
	n := notifier.interfaces.(ENotifierInternal)
	return n.EBasicHasAdapters() && n.EDeliver()
}
