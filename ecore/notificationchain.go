// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

// notificationChainIndexSize is the number of notifications past which a chain indexes them by
// notifier and feature ID.
const notificationChainIndexSize = 16

// notificationKey is the notifier and the feature ID of a notification.
type notificationKey struct {
	notifier  ENotifier
	featureID int
}

// keyPositions are the positions of the first and the last notification of a key in a chain.
type keyPositions struct {
	first int
	last  int
}

// notificationChain is an implementation of ENotificationChain interface
type notificationChain struct {
	notifications *BasicEList
	// past notificationChainIndexSize notifications, while they are all of the types of this
	// package (see Add): the first and the last notification of each notifier and feature ID, nil
	// before
	index map[notificationKey]keyPositions
	// the position of the next notification of the same key of each notification, -1 for none
	next []int
	// a notification of another type is in the chain: the index is no longer used
	others bool
}

// NewNotificationChain ...
func NewNotificationChain() *notificationChain {
	return &notificationChain{notifications: NewEmptyBasicEList()}
}

// keyOf returns the notifier and the feature ID of n, false when its notifier is of a type that
// cannot be a key.
func keyOf(n ENotification) (notificationKey, bool) {
	notifier := n.GetNotifier()
	if isUncomparable(notifier) {
		return notificationKey{}, false
	}
	return notificationKey{notifier: notifier, featureID: n.GetFeatureID()}, true
}

// isIndexable tells whether n is of a type of this package: its Merge is AbstractNotification's,
// which merges only a notification of the same notifier and feature ID.
func isIndexable(n ENotification) bool {
	switch n.(type) {
	case *notification, *notifyingListNotification, *notifierNotification, *resourceNotification:
		return true
	}
	return false
}

// Add Adds a notification to the chain: the first notification of the chain that merges it, if
// any, does, else it is appended. A chain of n notifications would call n Merge, n^2/2 to build
// it: past notificationChainIndexSize notifications, while they are all of the types of this
// package, it calls Merge on the notifications of the same notifier and feature ID only, in
// order, the only ones whose Merge can return true.
func (chain *notificationChain) Add(newNotif ENotification) bool {
	if newNotif == nil {
		return false
	}
	if chain.index == nil && !chain.others && chain.notifications.Size() >= notificationChainIndexSize {
		chain.buildIndex()
	}
	if chain.index != nil {
		if isIndexable(newNotif) {
			if key, ok := keyOf(newNotif); ok {
				data := chain.notifications.data
				positions, found := chain.index[key]
				if found {
					for i := positions.first; i != -1; i = chain.next[i] {
						if data[i].(ENotification).Merge(newNotif) {
							return false
						}
					}
				}
				chain.indexAt(key, positions, found, len(data))
				chain.notifications.Add(newNotif)
				return true
			}
		}
		// another notification: Merge is called on each notification from now
		chain.index = nil
		chain.next = nil
		chain.others = true
	}
	for it := chain.notifications.Iterator(); it.HasNext(); {
		if it.Next().(ENotification).Merge(newNotif) {
			return false
		}
	}
	chain.notifications.Add(newNotif)
	return true
}

// indexAt indexes at position the notification of key, whose positions are found in the index.
func (chain *notificationChain) indexAt(key notificationKey, positions keyPositions, found bool, position int) {
	if found {
		chain.next[positions.last] = position
		positions.last = position
	} else {
		positions = keyPositions{first: position, last: position}
	}
	chain.index[key] = positions
	chain.next = append(chain.next, -1)
}

// buildIndex indexes the notifications of the chain, or marks it as holding a notification of
// another type.
func (chain *notificationChain) buildIndex() {
	data := chain.notifications.data
	chain.index = make(map[notificationKey]keyPositions, len(data))
	chain.next = make([]int, 0, len(data))
	for i, value := range data {
		n := value.(ENotification)
		key, ok := notificationKey{}, isIndexable(n)
		if ok {
			key, ok = keyOf(n)
		}
		if !ok {
			chain.index = nil
			chain.next = nil
			chain.others = true
			return
		}
		positions, found := chain.index[key]
		chain.indexAt(key, positions, found, i)
	}
}

// Dispatch Dispatches each notification to the appropriate notifier via notifier.ENotify method
func (chain *notificationChain) Dispatch() {
	for it := chain.notifications.Iterator(); it.HasNext(); {
		value := it.Next().(ENotification)
		notifier := value.GetNotifier()
		if notifier != nil && value.GetEventType() != -1 {
			notifier.ENotify(value)
		}
	}
}
