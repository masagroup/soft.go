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

func BenchmarkReadLocks_EStoreEObjectEGet(b *testing.B) {
	m := newReadBenchModel()
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(m.class)
	benchmarkObjectEGet(b, m, o)
}
