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

// BenchmarkBasicEObjectListAdd adds n new objects one by one with Add to a list of each kind: Add
// first checks the object is not in the list (Contains).
func BenchmarkBasicEObjectListAdd(b *testing.B) {
	m := newContainsModel()
	for _, reference := range []EReference{m.items, m.children, m.followers, m.refs} {
		for _, n := range []int{10000} {
			b.Run(fmt.Sprintf("%s/n=%d", reference.GetName(), n), func(b *testing.B) {
				for range b.N {
					b.StopTimer()
					owner := m.newOwner()
					items := m.newItems(n)
					list := owner.EGet(reference).(EList)
					b.StartTimer()
					for _, item := range items {
						list.Add(item)
					}
				}
			})
		}
	}
}
