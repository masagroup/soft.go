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
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// compactTestFeatures are feature IDs in the first slots, in the slots of a grown cache, and in
// the overflow map.
var compactTestFeatures = []int{0, 3, 7, 8, 15, 16, 31, 40, 62, 63, 64, 70}

// TestCompactCache_ConcurrentCacheIfAbsent caches each feature from several goroutines at once:
// one value wins per feature, every goroutine gets it, and it stays cached.
// cacheIfAbsent caches the value of featureID unless one is cached, and returns the cached one.
func (o *CompactEStoreEObjectImpl) cacheIfAbsent(featureID int, value any) any {
	for {
		if value, cached := o.cacheIfAbsentAt(o.epoch.Load(), featureID, value); cached {
			return value
		}
	}
}

func TestCompactCache_ConcurrentCacheIfAbsent(t *testing.T) {
	for round := range 200 {
		o := newTestCompactEStoreEObject(nil)
		const writers = 8
		got := make([][]any, writers)
		var group sync.WaitGroup
		for w := range writers {
			group.Go(func() {
				for _, featureID := range compactTestFeatures {
					got[w] = append(got[w], o.cacheIfAbsent(featureID, fmt.Sprintf("%d-%d", featureID, w)))
				}
			})
		}
		group.Wait()
		for i, featureID := range compactTestFeatures {
			cached := o.cachedValue(featureID)
			require.NotNil(t, cached, "round %d feature %d", round, featureID)
			for w := range writers {
				assert.Equal(t, cached, got[w][i], "round %d feature %d writer %d", round, featureID, w)
			}
		}
	}
}

// TestCompactCache_ConcurrentSetCached sets distinct features from several goroutines at once,
// some of them replaced and unset meanwhile: no value set is lost by a copy of the cache, the
// cache growing or a writer replacing it.
func TestCompactCache_ConcurrentSetCached(t *testing.T) {
	for round := range 200 {
		o := newTestCompactEStoreEObject(nil)
		var group sync.WaitGroup
		for w := range 4 {
			group.Go(func() {
				for i, featureID := range compactTestFeatures {
					if i%4 != w {
						continue
					}
					o.setCached(featureID, "first")
					o.unsetCached(featureID)
					o.setCached(featureID, fmt.Sprintf("value %d", featureID))
				}
			})
		}
		group.Wait()
		for _, featureID := range compactTestFeatures {
			assert.Equal(t, fmt.Sprintf("value %d", featureID), o.cachedValue(featureID), "round %d feature %d", round, featureID)
		}
	}
}

// TestCompactCache_ClearWhileCaching clears the cache while values are cached: the cache is empty
// after the last clear, and a value cached after it stays.
func TestCompactCache_ClearWhileCaching(t *testing.T) {
	o := newTestCompactEStoreEObject(newHybridTestStore()) // ClearCache clears the values of an object with a store
	var group sync.WaitGroup
	group.Go(func() {
		for i := range 2000 {
			o.cacheIfAbsent(compactTestFeatures[i%len(compactTestFeatures)], i)
		}
	})
	for range 200 {
		o.ClearCache()
	}
	group.Wait()
	o.ClearCache()
	assert.Empty(t, o.cachedValues())
	o.setCached(5, "after")
	assert.Equal(t, "after", o.cachedValue(5))
}

// TestCompactCache_InPlace caches the values of an object in one block with a slot for each
// feature of its class, in place: the cache of the object stays the same. A feature ID beyond the
// class grows it.
func TestCompactCache_InPlace(t *testing.T) {
	const features = 12
	class := GetFactory().CreateEClass()
	for i := range features {
		attribute := GetFactory().CreateEAttribute()
		attribute.SetName(fmt.Sprintf("a%d", i))
		class.GetEStructuralFeatures().Add(attribute)
	}
	o := newTestCompactEStoreEObject(nil)
	o.SetEClass(class)

	o.cacheIfAbsent(0, "a")
	c := o.cache.Load()
	require.Len(t, c.values, features, "a slot for each feature of the class")
	for featureID := 1; featureID < features; featureID++ {
		o.cacheIfAbsent(featureID, featureID)
	}
	assert.Same(t, c, o.cache.Load(), "values added in place")
	o.cacheIfAbsent(features, "beyond")
	assert.Len(t, o.cache.Load().values, 2*features)
	o.setCached(0, "b")
	assert.Equal(t, "b", o.cachedValue(0))
	for featureID := 1; featureID < features; featureID++ {
		assert.Equal(t, featureID, o.cachedValue(featureID))
	}
	assert.Equal(t, "beyond", o.cachedValue(features))
}

// TestCompactCache_ClearKeepsNoCache clears an object with and without cached values: the object
// keeps no cache for its new epoch, which it holds itself.
func TestCompactCache_ClearKeepsNoCache(t *testing.T) {
	o := newTestCompactEStoreEObject(newHybridTestStore()) // ClearCache clears the values of an object with a store
	o.ClearCache()
	assert.Nil(t, o.cache.Load())
	o.setCached(1, "a")
	require.NotNil(t, o.cache.Load())
	o.ClearCache()
	assert.Nil(t, o.cache.Load())
	assert.Equal(t, uint64(2), o.epoch.Load())
}

// TestCompactCache_StaleCacheNotRead publishes a cache at the epoch before a clear, as a reader
// that missed an empty cache and read the store before the clear does after it: the cache is
// published empty, its value is not added to it, and a value cached at the new epoch replaces it.
func TestCompactCache_StaleCacheNotRead(t *testing.T) {
	o := newTestCompactEStoreEObject(newHybridTestStore()) // ClearCache clears the values of an object with a store
	epoch := o.epoch.Load()
	o.ClearCache()
	// published in place of no cache, at the epoch before the clear: empty
	_, cached := o.replace(nil, nil, epoch, 1, "stale", compactSet)
	require.False(t, cached)
	require.NotNil(t, o.cache.Load())
	assert.Nil(t, o.getCached(1))
	assert.False(t, o.isCached(1))
	assert.Empty(t, o.cachedValues())
	_, cached = o.cacheIfAbsentAt(epoch, 1, "stale")
	assert.False(t, cached)
	value, cached := o.cacheIfAbsentAt(o.epoch.Load(), 1, "fresh")
	assert.True(t, cached)
	assert.Equal(t, "fresh", value)
	assert.Equal(t, "fresh", o.getCached(1))
}

// newCacheBenchClass returns a class of n attributes.
func newCacheBenchClass(n int) EClass {
	class := GetFactory().CreateEClass()
	class.SetName(fmt.Sprintf("Class%d", n))
	for i := range n {
		attribute := GetFactory().CreateEAttribute()
		attribute.SetName(fmt.Sprintf("attribute%d", i))
		attribute.SetEType(GetPackage().GetEString())
		class.GetEStructuralFeatures().Add(attribute)
	}
	return class
}

// cacheBenchCases are classes of features, of which the first read ones are cached.
var cacheBenchCases = []struct {
	features, read int
}{
	{1, 1},
	{4, 1},
	{4, 4},
	{8, 2},
	{8, 8},
	{16, 4},
	{16, 16},
	{40, 40},
}

// fillCache caches the values of the first read features of o.
func fillCache(o *testCompactEStoreEObject, read int) {
	for featureID := range read {
		o.cacheIfAbsent(featureID, "value")
	}
}

// BenchmarkCompactCache_Fill caches the values of the features of a new object, one after the
// other: the work and the allocations of the first read of each.
func BenchmarkCompactCache_Fill(b *testing.B) {
	for _, c := range cacheBenchCases {
		b.Run(fmt.Sprintf("features=%d/read=%d", c.features, c.read), func(b *testing.B) {
			class := newCacheBenchClass(c.features)
			b.ReportAllocs()
			for b.Loop() {
				o := newTestCompactEStoreEObject(nil)
				o.SetEClass(class)
				fillCache(o, c.read)
			}
		})
	}
}

// BenchmarkCompactCache_Live caches the values of 100,000 objects and reports the bytes each
// object holds once filled (its cache, with the object itself), after a GC.
func BenchmarkCompactCache_Live(b *testing.B) {
	const objects = 100_000
	for _, c := range cacheBenchCases {
		b.Run(fmt.Sprintf("features=%d/read=%d", c.features, c.read), func(b *testing.B) {
			class := newCacheBenchClass(c.features)
			var perObject float64
			for b.Loop() {
				var before, after runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&before)
				held := make([]*testCompactEStoreEObject, objects)
				for i := range held {
					o := newTestCompactEStoreEObject(nil)
					o.SetEClass(class)
					fillCache(o, c.read)
					held[i] = o
				}
				runtime.GC()
				runtime.ReadMemStats(&after)
				perObject = float64(after.HeapAlloc-before.HeapAlloc) / objects
				runtime.KeepAlive(held)
			}
			b.ReportMetric(perObject, "B/object")
		})
	}
}

// BenchmarkCompactCache_Read reads the cached values of a filled object.
func BenchmarkCompactCache_Read(b *testing.B) {
	for _, c := range cacheBenchCases {
		b.Run(fmt.Sprintf("features=%d/read=%d", c.features, c.read), func(b *testing.B) {
			o := newTestCompactEStoreEObject(nil)
			o.SetEClass(newCacheBenchClass(c.features))
			fillCache(o, c.read)
			b.ReportAllocs()
			for b.Loop() {
				for featureID := range c.read {
					if o.cachedValue(featureID) == nil {
						b.Fatal("not cached")
					}
				}
			}
		})
	}
}
