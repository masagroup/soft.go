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
)

func newReadBenchList(m *readBenchModel, size int) (EList, []EObject) {
	owner := newTestCompactEStoreEObject(nil)
	owner.SetEClass(m.class)
	list := owner.EGet(m.refs).(EList)
	targets := make([]EObject, size)
	for i := range targets {
		target := newTestCompactEStoreEObject(nil)
		target.SetEClass(m.class)
		targets[i] = target
		list.Add(target)
	}
	return list, targets
}

func BenchmarkReadLocks_EStoreListGet(b *testing.B) {
	m := newReadBenchModel()
	list, _ := newReadBenchList(m, 100)
	var sink int
	runSerialAndParallel(b, func() {
		for i := 0; i < list.Size(); i++ {
			if list.Get(i) != nil {
				sink++
			}
		}
	})
	_ = sink
}

func BenchmarkReadLocks_EStoreListAll(b *testing.B) {
	m := newReadBenchModel()
	list, targets := newReadBenchList(m, 100)
	last := targets[len(targets)-1]
	var sink int
	runSerialAndParallel(b, func() {
		for v := range list.All() {
			if v != nil {
				sink++
			}
		}
		sink += list.IndexOf(last)
	})
	_ = sink
}

// Appends to a list: the cost per element must not grow with the size of the list.
func BenchmarkReadLocks_EStoreListAdd(b *testing.B) {
	m := newReadBenchModel()
	attribute := GetFactory().CreateEAttribute()
	attribute.SetName("values")
	attribute.SetEType(GetPackage().GetEString())
	attribute.SetUpperBound(-1)
	attribute.SetUnique(false)
	m.class.GetEStructuralFeatures().Add(attribute)
	for _, size := range []int{100, 10000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			for b.Loop() {
				list := NewEStoreList(newTestCompactEStoreEObject(nil), attribute, nil)
				list.SetCache(true)
				for range size {
					list.Add("v")
				}
			}
		})
	}
}
