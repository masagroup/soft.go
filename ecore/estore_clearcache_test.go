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
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

// pausingTestStore is a hybridTestStore whose first read of a single value pauses, once it has its
// value, until release is closed. The other reads do not wait.
type pausingTestStore struct {
	*hybridTestStore
	first   atomic.Bool
	paused  chan struct{}
	release chan struct{}
}

func newPausingTestStore() *pausingTestStore {
	return &pausingTestStore{hybridTestStore: newHybridTestStore(), paused: make(chan struct{}), release: make(chan struct{})}
}

func (s *pausingTestStore) Get(object EObject, feature EStructuralFeature, index int) any {
	value := s.hybridTestStore.Get(object, feature, index)
	if s.first.CompareAndSwap(false, true) {
		close(s.paused)
		<-s.release
	}
	return value
}

// a value read from the store before ClearCache is not cached after it: the reader cached the value
// it read before the clear, and every later read returned it (audit E02)
func TestEStoreEObject_ClearCacheDuringRead(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Named")
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)

	for _, test := range []struct {
		name      string
		newObject func(store EStore) EObjectInternal
	}{
		{"compact", func(store EStore) EObjectInternal { return newTestCompactEStoreEObject(store) }},
		{"store", func(store EStore) EObjectInternal {
			o := NewEStoreEObjectImpl(true)
			o.SetEStore(store)
			return o
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newPausingTestStore()
			o := test.newObject(store)
			o.(interface{ SetEClass(EClass) }).SetEClass(eClass)
			store.values[o] = map[EStructuralFeature]any{name: "v0"}

			read := make(chan any)
			go func() { read <- o.EGet(name) }()
			<-store.paused
			// the store changes, and the object is told so, while the reader has v0
			store.mu.Lock()
			store.values[o][name] = "v1"
			store.mu.Unlock()
			o.(interface{ ClearCache() }).ClearCache()
			close(store.release)
			<-read

			assert.Equal(t, "v1", o.EGet(name))
		})
	}
}

// a value read from the store before an unset, or a set to nil, of its feature is not cached after
// it: the reader cached the value the store no longer had, and every later read returned it
// (audit E04)
func TestEStoreEObject_UnsetDuringRead(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Named")
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)
	other := GetFactory().CreateEAttribute()
	other.SetName("other")
	other.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(other)

	for _, object := range []struct {
		name      string
		newObject func(store EStore) EObjectInternal
	}{
		{"compact", func(store EStore) EObjectInternal { return newTestCompactEStoreEObject(store) }},
		{"store", func(store EStore) EObjectInternal {
			o := NewEStoreEObjectImpl(true)
			o.SetEStore(store)
			return o
		}},
	} {
		for _, write := range []struct {
			name  string
			write func(o EObject)
		}{
			{"unset", func(o EObject) { o.EUnset(name) }},
			{"set nil", func(o EObject) { o.ESet(name, nil) }},
		} {
			t.Run(object.name+"/"+write.name, func(t *testing.T) {
				store := newPausingTestStore()
				o := object.newObject(store)
				o.(interface{ SetEClass(EClass) }).SetEClass(eClass)
				store.values[o] = map[EStructuralFeature]any{name: "v0"}
				// a value cached before, kept by the write; its reads do not pause
				store.first.Store(true)
				o.ESet(other, "o0")
				store.first.Store(false)

				read := make(chan any)
				go func() { read <- o.EGet(name) }()
				<-store.paused
				// written while the reader has v0
				write.write(o)
				close(store.release)
				<-read

				// the default value, not v0
				assert.Equal(t, "", o.EGet(name))
				// the store of the test keeps a value set to nil as set
				assert.Equal(t, store.IsSet(o, name), o.EIsSet(name))
				assert.Equal(t, "o0", o.EGet(other))
			})
		}
	}
}
