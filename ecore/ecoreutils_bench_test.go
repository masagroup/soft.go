// *****************************************************************************
// Copyright(c) 2026 MASA Group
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

// BenchmarkDeleteRecursive deletes a subtree of n nodes, each referenced by a node of another
// subtree: the deleted objects are looked up for each cross reference (audit B06).
func BenchmarkDeleteRecursive(b *testing.B) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	kids := GetFactory().CreateEReference()
	kids.SetName("kids")
	kids.SetEType(node)
	kids.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	kids.SetContainment(true)
	node.GetEStructuralFeatures().Add(kids)
	refs := GetFactory().CreateEReference()
	refs.SetName("refs")
	refs.SetEType(node)
	refs.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	node.GetEStructuralFeatures().Add(refs)
	newNode := func() EObject {
		o := NewDynamicEObjectImpl()
		o.SetEClass(node)
		return o
	}
	for _, n := range []int{1000, 4000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			for b.Loop() {
				b.StopTimer()
				root := newNode()
				deleted := newNode()
				referencing := newNode()
				root.EGet(kids).(EList).Add(deleted)
				root.EGet(kids).(EList).Add(referencing)
				for range n {
					target := newNode()
					deleted.EGet(kids).(EList).Add(target)
					source := newNode()
					referencing.EGet(kids).(EList).Add(source)
					source.EGet(refs).(EList).Add(target)
				}
				b.StartTimer()
				DeleteRecursive(deleted, true)
			}
		})
	}
}
