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
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// pausingTestStore is a hybridTestStore whose first read of a single value pauses, once it has its
// value, until release is closed.
type pausingTestStore struct {
	*hybridTestStore
	once    sync.Once
	paused  chan struct{}
	release chan struct{}
}

func newPausingTestStore() *pausingTestStore {
	return &pausingTestStore{hybridTestStore: newHybridTestStore(), paused: make(chan struct{}), release: make(chan struct{})}
}

func (s *pausingTestStore) Get(object EObject, feature EStructuralFeature, index int) any {
	value := s.hybridTestStore.Get(object, feature, index)
	s.once.Do(func() {
		close(s.paused)
		<-s.release
	})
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
