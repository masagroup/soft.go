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
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The goroutine holding the lock of an object (as the SQL encoder does) reads it, values read
// from the store or created on a miss included.
func TestEStoreObjects_ReadsWhileLocked(t *testing.T) {
	m := newReadBenchModel()
	reflective := newTestReflectiveEStoreEObject(nil)
	reflective.SetEClass(m.class)
	store := NewEStoreEObjectImpl(true)
	store.SetEClass(m.class)
	for _, o := range []interface {
		EObject
		ELockProvider
	}{reflective, store} {
		o.ESet(m.attributes[0], "a")
		o.Lock()
		runWithin(t, func() {
			assert.Equal(t, "a", o.EGet(m.attributes[0]))
			assert.True(t, o.EIsSet(m.attributes[0]))
			// created on a miss
			list := o.EGet(m.refs).(EList)
			assert.Equal(t, 0, list.Size())
			assert.Same(t, list, o.EGet(m.refs))
		})
		o.Unlock()
	}
}

// Concurrent misses of a list feature create one list: the first cached is returned to all.
func TestEStoreObjects_ConcurrentMisses(t *testing.T) {
	m := newReadBenchModel()
	for range 20 {
		compact := newTestCompactEStoreEObject(nil)
		compact.SetEClass(m.class)
		reflective := newTestReflectiveEStoreEObject(nil)
		reflective.SetEClass(m.class)
		store := NewEStoreEObjectImpl(true)
		store.SetEClass(m.class)
		for _, o := range []EObject{compact, reflective, store} {
			lists := make([]any, 8)
			var group sync.WaitGroup
			for i := range lists {
				group.Go(func() {
					lists[i] = o.EGet(m.refs)
				})
			}
			group.Wait()
			for _, l := range lists {
				require.Same(t, lists[0], l)
			}
		}
	}
}

// Readers read the values of objects without lock while they are set and unset: they read a
// value set, and the last value set wins.
func TestEStoreObjects_ConcurrentReadsDuringWrites(t *testing.T) {
	m := newReadBenchModel()
	compact := newTestCompactEStoreEObject(nil)
	compact.SetEClass(m.class)
	reflective := newTestReflectiveEStoreEObject(nil)
	reflective.SetEClass(m.class)
	store := NewEStoreEObjectImpl(true)
	store.SetEClass(m.class)
	for _, o := range []EObject{compact, reflective, store} {
		o.ESet(m.attributes[1], "fixed")
		var done atomic.Bool
		var group sync.WaitGroup
		for range 4 {
			group.Go(func() {
				for !done.Load() {
					if v := o.EGet(m.attributes[1]); v != "fixed" {
						t.Errorf("%v instead of fixed", v)
						return
					}
					if v := o.EGet(m.attributes[0]); v != nil {
						if _, isString := v.(string); !isString {
							t.Errorf("%v is not a value set", v)
							return
						}
					}
					o.EGet(m.refs)
				}
			})
		}
		for i := range 1000 {
			o.ESet(m.attributes[0], fmt.Sprint(i))
			if i%3 == 0 {
				o.EUnset(m.attributes[0])
			}
		}
		o.ESet(m.attributes[0], "last")
		done.Store(true)
		group.Wait()
		assert.Equal(t, "last", o.EGet(m.attributes[0]))
	}
}
