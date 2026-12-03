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

// BenchmarkNotificationChainClear clears the n children of an owner with a content adapter: the
// container of each child is unset, each with a notification added to the chain of the Clear.
func BenchmarkNotificationChainClear(b *testing.B) {
	m := newContainsModel()
	for _, n := range []int{1000, 4000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			for range b.N {
				b.StopTimer()
				owner := m.newOwner()
				owner.EAdapters().Add(NewEContentAdapter())
				children := owner.EGet(m.children).(EList)
				for _, item := range m.newItems(n) {
					children.Add(item)
				}
				b.StartTimer()
				children.Clear()
			}
		})
	}
}
