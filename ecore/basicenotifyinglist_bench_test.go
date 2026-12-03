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
)

// BenchmarkBasicNotifyingList_WriteWithoutAdapters writes a list then an attribute of a new object
// without adapters: neither requires a notification.
func BenchmarkBasicNotifyingList_WriteWithoutAdapters(b *testing.B) {
	c := GetFactory().CreateEClass()
	many := GetFactory().CreateEAttribute()
	many.SetUpperBound(-1)
	many.SetEType(GetPackage().GetEInt())
	single := GetFactory().CreateEAttribute()
	single.SetEType(GetPackage().GetEInt())
	c.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{many, single}))
	b.ReportAllocs()
	for b.Loop() {
		o := NewDynamicEObjectImpl()
		o.SetEClass(c)
		o.EGet(many).(EList).Add(1)
		o.ESet(single, 1000)
		o.ESet(single, 1001)
	}
}
