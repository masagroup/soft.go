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
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// the resource, the adapters and the proxy URI of a store object are read without lock while its
// resource changes: they shared two words written one after the other, and a reader between the
// writes crashed the process (audit E01)
func TestCompactEStoreEObject_HeaderReadWhileChanged(t *testing.T) {
	o := newTestCompactEStoreEObject(nil)
	o.SetEClass(GetFactory().CreateEClass())
	adapter := &dispatchTestAdapter{calls: &[]string{}}
	o.EAdapters().Add(adapter)
	resource := NewEResourceImpl()
	uri := NewURI("proxy#//x")

	var stop atomic.Bool
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			for !stop.Load() {
				if adapters := o.EBasicAdapters(); adapters == nil || adapters.Get(0) != adapter {
					t.Error("adapters lost")
					return
				}
				if r := o.EInternalResource(); r != nil && r != resource {
					t.Error("another resource")
					return
				}
				if u := o.EProxyURI(); u != nil && u != uri {
					t.Error("another proxy URI")
					return
				}
				o.EIsProxy()
				o.EDeliver()
			}
		})
	}
	for deadline := time.Now().Add(200 * time.Millisecond); time.Now().Before(deadline); {
		o.ESetInternalResource(resource)
		o.ESetProxyURI(uri)
		o.ESetInternalResource(nil)
		o.ESetProxyURI(nil)
	}
	stop.Store(true)
	group.Wait()

	o.ESetInternalResource(resource)
	o.ESetProxyURI(uri)
	o.ESetDeliver(false)
	assert.Same(t, resource, o.EInternalResource())
	assert.Equal(t, uri, o.EProxyURI())
	assert.True(t, o.EIsProxy())
	assert.False(t, o.EDeliver())
	assert.True(t, o.EBasicHasAdapters())
	assert.Same(t, o.EAdapters(), o.EBasicAdapters())
}
