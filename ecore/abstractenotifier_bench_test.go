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
	"strconv"
	"testing"
)

type benchNotifyAdapter struct {
	AbstractEAdapter
	count int
}

func (a *benchNotifyAdapter) NotifyChanged(notification ENotification) {
	a.count++
}

// BenchmarkENotify sets an attribute of an object with a few adapters: a notification each
func BenchmarkENotify(b *testing.B) {
	eClass := GetFactory().CreateEClass()
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)
	values := []any{"a", "b"}
	for _, adapters := range []int{1, 3, 10, 20} {
		b.Run(strconv.Itoa(adapters), func(b *testing.B) {
			o := NewDynamicEObjectImpl()
			o.SetEClass(eClass)
			for range adapters {
				o.EAdapters().Add(&benchNotifyAdapter{})
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				o.ESet(name, values[i&1])
				i++
			}
		})
	}
}
