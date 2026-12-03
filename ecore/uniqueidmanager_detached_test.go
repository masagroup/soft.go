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
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// detachedCount returns the number of detached ids of m, once the cleanups of the dead objects ran
func detachedCount(m *IncrementalIDManager) int {
	count := func() int {
		m.mutex.RLock()
		defer m.mutex.RUnlock()
		return len(m.detachedToID)
	}
	for deadline := time.Now().Add(5 * time.Second); count() > 0 && time.Now().Before(deadline); {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	return count()
}

// registerAndDrop registers then unregisters n new objects, which are dropped
func registerAndDrop(m *IncrementalIDManager, n int) {
	for range n {
		o := NewDynamicEObjectImpl()
		m.Register(o)
		m.UnRegister(o)
	}
}

// a new object never receives the id of a dead object detached before, and the detached ids of dead
// objects are removed: they were keyed by an address that a new object reuses, and kept for ever
// (audit D02)
func TestUniqueIDManager_DetachedIDsOfDeadObjects(t *testing.T) {
	m := NewIncrementalIDManager()
	registerAndDrop(m, 1000)
	require.Equal(t, 0, detachedCount(m))

	// the new objects are allocated where the dead ones were
	for range 1000 {
		o := NewDynamicEObjectImpl()
		m.Register(o)
		require.GreaterOrEqual(t, m.GetID(o), int64(1000), "an id of a dead object")
	}
}

// an object detached and attached again gets its id back, as many times as it is detached
func TestUniqueIDManager_DetachedIDOfLiveObject(t *testing.T) {
	m := NewIncrementalIDManager()
	o := NewDynamicEObjectImpl()
	m.Register(o)
	id := m.GetID(o)
	for range 3 {
		m.UnRegister(o)
		assert.Nil(t, m.GetID(o))
		assert.Equal(t, id, m.GetDetachedID(o))
		m.Register(o)
		assert.Equal(t, id, m.GetID(o))
		assert.Nil(t, m.GetDetachedID(o))
	}
	m.UnRegister(o)
	assert.Equal(t, id, m.GetDetachedID(o))
	runtime.KeepAlive(o)
}
