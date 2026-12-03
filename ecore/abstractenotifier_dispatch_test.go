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

// dispatchTestAdapter records its name in calls at each SET, then runs onSet
type dispatchTestAdapter struct {
	AbstractEAdapter
	name  string
	calls *[]string
	onSet func()
}

func (a *dispatchTestAdapter) NotifyChanged(notification ENotification) {
	if notification.GetEventType() == SET {
		*a.calls = append(*a.calls, a.name)
		if a.onSet != nil {
			a.onSet()
		}
	}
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
