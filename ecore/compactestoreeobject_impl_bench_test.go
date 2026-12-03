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

func BenchmarkReadLocks_CompactEStoreEObjectEGet(b *testing.B) {
	m := newReadBenchModel()
	o := newTestCompactEStoreEObject(nil)
	o.SetEClass(m.class)
	benchmarkObjectEGet(b, m, o)
}

// BenchmarkCompactEStoreEObject_Fill sets the six attributes of a new store object without store:
// each value is cached, as a value read from a store is, the cache copied at each.
func BenchmarkCompactEStoreEObject_Fill(b *testing.B) {
	m := newReadBenchModel()
	b.ReportAllocs()
	for b.Loop() {
		o := newTestCompactEStoreEObject(nil)
		o.SetEClass(m.class)
		for _, attribute := range m.attributes {
			o.ESet(attribute, "value")
		}
	}
}
