// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

type notifierAdapterList struct {
	BasicEList
	notifier *AbstractENotifier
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
		// it (audit A03). ToArray is the data of the list, which a removal shifts: it is copied.
		switch adapters.Size() {
		case 0:
		case 1:
			adapters.Get(0).(EAdapter).NotifyChanged(notification)
		default:
			// copied in a buffer of the stack for a few adapters: no allocation per notification
			var buffer [8]any
			for _, adapter := range append(buffer[:0], adapters.ToArray()...) {
				adapter.(EAdapter).NotifyChanged(notification)
			}
		}
	}
}

func (notifier *AbstractENotifier) ENotificationRequired() bool {
	n := notifier.interfaces.(ENotifierInternal)
	return n.EBasicHasAdapters() && n.EDeliver()
}
