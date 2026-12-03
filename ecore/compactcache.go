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
	"maps"
	"math/bits"
	"runtime"
	"slices"
	"sync/atomic"
)

// compactSlots is the number of feature IDs whose values a compactCache holds in its slots: the
// values of the IDs from compactSlots are in its overflow map.
const compactSlots = 63

// compactSealed is the bit of compactCache.claimed sealing the cache: no value is added to it in
// place any more.
const compactSealed = uint64(1) << compactSlots

// compactCache is the cached values of a CompactEStoreEObjectImpl. It is read without lock.
//
// The value of a feature ID below compactSlots is in the slot of the ID, published by mask. A value
// is added to a cache in place, without allocation: its writer claims the slot (claimed), writes
// it, then publishes it (mask). A published slot is never written again: a value replaced or
// removed, as the values of a cleared cache, makes a new cache, a copy, which replaces this one in
// the object with a compare-and-swap. A cache is sealed before it is read for a copy, so that a
// value added to it in place is not lost by the copy: a writer finding it sealed adds its value to
// the cache replacing it.
type compactCache struct {
	claimed atomic.Uint64 // the slots claimed by a writer, and compactSealed
	mask    atomic.Uint64 // the slots published
	values  []any         // the slots, by feature ID
	// overflow holds the cached values of the feature IDs from compactSlots: without a store, the
	// cache is the only place the values of the object are kept. It is never changed: a cache
	// with other overflow values is a copy.
	overflow map[int]any
	// epoch is the epoch of the object the values were cached at (CompactEStoreEObjectImpl.epoch):
	// once ClearCache advanced the epoch of the object, the cache is stale and its values are not
	// read any more.
	epoch uint64
}

// compactChange is how a copy of a cache changes the value of a feature (copyWith).
type compactChange int

const (
	compactSet         compactChange = iota // the value replaces the cached one
	compactSetIfAbsent                      // the value is cached unless a value other than nil is
	compactUnset                            // the cached value is removed
)

// get returns the value of featureID in c, and whether it is cached.
func (c *compactCache) get(featureID int) (any, bool) {
	if c == nil {
		return nil, false
	}
	if featureID >= compactSlots {
		value, cached := c.overflow[featureID]
		return value, cached
	}
	if c.mask.Load()&(uint64(1)<<featureID) == 0 {
		return nil, false
	}
	return c.values[featureID], true
}

// add caches value for featureID in place: it returns the value cached for featureID and true,
// the value added, or the value another writer cached first unless overwrite. It returns false
// when the value must go to a copy of c (replace): c is nil or sealed, it has no slot for
// featureID, or a value is cached for featureID and overwrite.
func (c *compactCache) add(featureID int, value any, overwrite bool) (any, bool) {
	if c == nil || featureID >= len(c.values) {
		return nil, false
	}
	bit := uint64(1) << featureID
	for {
		claimed := c.claimed.Load()
		if claimed&compactSealed != 0 {
			return nil, false
		}
		if claimed&bit != 0 {
			if overwrite {
				return nil, false
			}
			// cached by another writer: published as soon as written
			for c.mask.Load()&bit == 0 {
				runtime.Gosched()
			}
			return c.values[featureID], true
		}
		if c.claimed.CompareAndSwap(claimed, claimed|bit) {
			c.values[featureID] = value
			c.mask.Or(bit)
			return value, true
		}
	}
}

// seal seals c, and returns once the values added to it in place are published: c holds its
// final values.
func (c *compactCache) seal() {
	if c == nil {
		return
	}
	claimed := c.claimed.Or(compactSealed) &^ compactSealed
	for c.mask.Load() != claimed {
		runtime.Gosched()
	}
}

// The caches of up to 8 slots hold their slots in the same block as their header: one allocation
// per cache, not two, for the objects of the small classes.
type compactCache1 struct {
	compactCache
	arr [1]any
}
type compactCache2 struct {
	compactCache
	arr [2]any
}
type compactCache3 struct {
	compactCache
	arr [3]any
}
type compactCache4 struct {
	compactCache
	arr [4]any
}
type compactCache5 struct {
	compactCache
	arr [5]any
}
type compactCache6 struct {
	compactCache
	arr [6]any
}
type compactCache7 struct {
	compactCache
	arr [7]any
}
type compactCache8 struct {
	compactCache
	arr [8]any
}

// newCompactCache returns an empty cache of n slots, in one block with its header when n <= 8.
func newCompactCache(n int) *compactCache {
	switch n {
	case 0:
		return &compactCache{}
	case 1:
		b := &compactCache1{}
		b.values = b.arr[:]
		return &b.compactCache
	case 2:
		b := &compactCache2{}
		b.values = b.arr[:]
		return &b.compactCache
	case 3:
		b := &compactCache3{}
		b.values = b.arr[:]
		return &b.compactCache
	case 4:
		b := &compactCache4{}
		b.values = b.arr[:]
		return &b.compactCache
	case 5:
		b := &compactCache5{}
		b.values = b.arr[:]
		return &b.compactCache
	case 6:
		b := &compactCache6{}
		b.values = b.arr[:]
		return &b.compactCache
	case 7:
		b := &compactCache7{}
		b.values = b.arr[:]
		return &b.compactCache
	case 8:
		b := &compactCache8{}
		b.values = b.arr[:]
		return &b.compactCache
	}
	return &compactCache{values: make([]any, n)}
}

// copyWith returns a copy of c at epoch, sealed or not published, with the value of featureID
// changed by change, with slots for the feature IDs below slots at least, and the cached value of
// featureID. A copy without value is nil.
func (c *compactCache) copyWith(epoch uint64, featureID int, value any, change compactChange, slots int) (*compactCache, any) {
	var mask uint64
	if c != nil {
		mask = c.mask.Load()
		slots = max(slots, len(c.values))
	}
	if change != compactUnset && featureID < compactSlots {
		slots = max(slots, featureID+1)
	}
	result := newCompactCache(min(slots, compactSlots))
	result.epoch = epoch
	if c != nil {
		result.overflow = c.overflow
	}
	for m := mask; m != 0; m &= m - 1 {
		id := bits.TrailingZeros64(m)
		result.values[id] = c.values[id]
	}
	cached := value
	if current, _ := c.get(featureID); change == compactSetIfAbsent && current != nil {
		change, cached = compactSet, current
	}
	if featureID >= compactSlots {
		result.overflow = maps.Clone(result.overflow)
		if change == compactUnset {
			delete(result.overflow, featureID)
			if len(result.overflow) == 0 {
				result.overflow = nil
			}
		} else {
			if result.overflow == nil {
				result.overflow = map[int]any{}
			}
			result.overflow[featureID] = cached
		}
	} else {
		bit := uint64(1) << featureID
		if change == compactUnset {
			if mask&bit != 0 {
				result.values[featureID] = nil
			}
			mask &^= bit
		} else {
			result.values[featureID] = cached
			mask |= bit
		}
	}
	if mask == 0 && result.overflow == nil {
		return nil, cached
	}
	result.mask.Store(mask)
	result.claimed.Store(mask)
	return result, cached
}

// with returns a copy of c at epoch, sealed or not published, with the value of featureID.
func (c *compactCache) with(epoch uint64, featureID int, value any) *compactCache {
	result, _ := c.copyWith(epoch, featureID, value, compactSet, 0)
	return result
}

// cachedFeatureValue is a value of a cache and its feature ID.
type cachedFeatureValue struct {
	featureID int
	value     any
}

// featureValues returns the values of c by ascending feature ID: those published when it is
// read, all of them once c is sealed.
func (c *compactCache) featureValues() []cachedFeatureValue {
	if c == nil {
		return nil
	}
	mask := c.mask.Load()
	values := make([]cachedFeatureValue, 0, bits.OnesCount64(mask)+len(c.overflow))
	for m := mask; m != 0; m &= m - 1 {
		id := bits.TrailingZeros64(m)
		values = append(values, cachedFeatureValue{id, c.values[id]})
	}
	for _, featureID := range slices.Sorted(maps.Keys(c.overflow)) {
		values = append(values, cachedFeatureValue{featureID, c.overflow[featureID]})
	}
	return values
}

// visibleCache returns the cache of the object whose values are read, nil for none. Its epoch is
// not checked: a cache a clear made stale is dropped by the clear before it returns, and a read
// meanwhile is a read before the clear; a cache published in place of no cache is published empty
// (replace), and holds a value only once its writer found the object at its epoch after it. A
// cache of an epoch newer than the object, which EStoreEObjectImpl.reconfigure and unsetCached
// publish before advancing the epoch of the object, is read.
func (o *CompactEStoreEObjectImpl) visibleCache() *compactCache {
	return o.cache.Load()
}

// getCached returns the cached value of featureID, nil if none. It reads without lock.
func (o *CompactEStoreEObjectImpl) getCached(featureID int) any {
	value, _ := o.cache.Load().get(featureID)
	return value
}

// cacheAt returns the cache of the object to change at epoch: c, the cache of the object, the
// one to replace, and base, c if its values are those of epoch, nil if it is stale. It returns
// false if the object is not at epoch, or c is of a newer epoch.
func (o *CompactEStoreEObjectImpl) cacheAt(epoch uint64) (c, base *compactCache, ok bool) {
	c = o.cache.Load()
	if o.epoch.Load() != epoch {
		return c, nil, false
	}
	switch {
	case c == nil || c.epoch < epoch:
		return c, nil, true
	case c.epoch == epoch:
		return c, c, true
	}
	return c, nil, false
}

// replace replaces c, the cache of the object, with a copy of base at epoch whose value of
// featureID is changed by change: base is sealed first. When featureID has no slot in base, the
// copy has a slot for each feature of the class of the object, so that the object caches all its
// values in place in one block, or twice the slots of base if more, for a feature ID beyond its
// class. It returns the value cached for featureID, and false if another writer replaced c
// meanwhile, or if base is nil: c is then replaced by an empty cache, for the value to be added
// to it in place.
func (o *CompactEStoreEObjectImpl) replace(c, base *compactCache, epoch uint64, featureID int, value any, change compactChange) (any, bool) {
	base.seal()
	slots := 0
	if change != compactUnset {
		if n := len(base.slotsOf()); featureID >= n {
			slots = max(o.EClass().GetFeatureCount(), 2*n)
		}
	}
	if base == nil {
		// in place of no cache, or of a stale one: an empty cache of epoch, and false, so that the
		// caller adds its value to it in place once it finds the object still at epoch. ClearCache
		// may have found no cache to drop, and advanced the epoch, before the cache is published: a
		// value published with it would be read after the clear. The empty cache is then stale,
		// and replaced by the next writer.
		o.cache.CompareAndSwap(c, newCompactCache(min(slots, compactSlots)).at(epoch))
		return nil, false
	}
	// in place of a cache of epoch: ClearCache, advancing the epoch meanwhile, drops result
	result, cached := base.copyWith(epoch, featureID, value, change, slots)
	return cached, o.cache.CompareAndSwap(c, result)
}

// at returns c, new, at epoch.
func (c *compactCache) at(epoch uint64) *compactCache {
	c.epoch = epoch
	return c
}

// slotsOf returns the slots of c, nil for none.
func (c *compactCache) slotsOf() []any {
	if c == nil {
		return nil
	}
	return c.values
}

// setCached caches the value of featureID.
func (o *CompactEStoreEObjectImpl) setCached(featureID int, value any) {
	for {
		epoch := o.epoch.Load()
		c, base, ok := o.cacheAt(epoch)
		if !ok {
			continue
		}
		if _, added := base.add(featureID, value, true); added {
			return
		}
		if _, replaced := o.replace(c, base, epoch, featureID, value, compactSet); replaced {
			return
		}
	}
}

// cacheIfAbsentAt caches the value of featureID unless one is cached, while the object is at
// epoch: it returns the cached value, and false if the object is at another epoch.
func (o *CompactEStoreEObjectImpl) cacheIfAbsentAt(epoch uint64, featureID int, value any) (any, bool) {
	for {
		c, base, ok := o.cacheAt(epoch)
		if !ok {
			return nil, false
		}
		if current, _ := base.get(featureID); current != nil {
			return current, true
		}
		if current, added := base.add(featureID, value, false); added && current != nil {
			return current, true
		}
		if cached, replaced := o.replace(c, base, epoch, featureID, value, compactSetIfAbsent); replaced {
			return cached, true
		}
	}
}

// unsetCached removes the cached value of featureID, written to nil or unset in the store before,
// and advances the epoch of the object: a value of the object read from the store before the
// write is not cached after it (audit E04). A reader caches its value unless a value other than
// nil is cached: it would cache the value the store no longer has in place of no value, or of
// nil. The other cached values are kept, in a copy of the cache at the next epoch, published
// before the epoch as by EStoreEObjectImpl.reconfigure.
func (o *CompactEStoreEObjectImpl) unsetCached(featureID int) {
	for {
		epoch := o.epoch.Load()
		c, base, ok := o.cacheAt(epoch)
		if !ok {
			// a cache of the next epoch, published by another writer before its epoch
			continue
		}
		// sealed: a value cached in place meanwhile is in the copy, without featureID
		base.seal()
		next, _ := base.copyWith(epoch+1, featureID, nil, compactUnset, 0)
		if !o.cache.CompareAndSwap(c, next) {
			continue
		}
		// fails only after a ClearCache advanced the epoch meanwhile: the clear drops next
		o.epoch.CompareAndSwap(epoch, epoch+1)
		return
	}
}

// ClearCache clears the cached values of the object read from its store. It keeps the values of
// the transient features, and all the values of an object without store: the cache is the only
// place of these (audit E07). It advances the epoch of the object first: the cached values are
// stale at once, and a value read from the store before the clear is not cached after it, by a
// reader that missed the cache before (audit E02). The stale cache is then replaced, unless
// replaced meanwhile, by a copy at the epoch of the clear with the transient values, nil for none:
// the object keeps no other cache for its epoch. A cache of the epoch of the clear is replaced
// too: unsetCached may have published it, with the values of before the clear, before the clear
// advanced the epoch.
func (o *CompactEStoreEObjectImpl) ClearCache() {
	if o.getStore() == nil {
		return
	}
	epoch := o.epoch.Add(1)
	class := o.EClass()
	isTransient := func(featureID int) bool {
		feature := class.GetEStructuralFeature(featureID)
		return feature != nil && feature.IsTransient()
	}
	for {
		c := o.cache.Load()
		if c == nil || c.epoch > epoch {
			return
		}
		// sealed: a transient value cached in place meanwhile is in the copy
		c.seal()
		if o.cache.CompareAndSwap(c, c.keeping(epoch, isTransient)) {
			return
		}
	}
}

// keeping returns a copy of c, sealed, at epoch with the values of the feature IDs keep reports,
// nil for none.
func (c *compactCache) keeping(epoch uint64, keep func(featureID int) bool) *compactCache {
	var kept uint64
	for m := c.mask.Load(); m != 0; m &= m - 1 {
		if id := bits.TrailingZeros64(m); keep(id) {
			kept |= uint64(1) << id
		}
	}
	var overflow map[int]any
	for featureID, value := range c.overflow {
		if keep(featureID) {
			if overflow == nil {
				overflow = map[int]any{}
			}
			overflow[featureID] = value
		}
	}
	if kept == 0 && overflow == nil {
		return nil
	}
	result := newCompactCache(len(c.values)).at(epoch)
	for m := kept; m != 0; m &= m - 1 {
		id := bits.TrailingZeros64(m)
		result.values[id] = c.values[id]
	}
	result.overflow = overflow
	result.mask.Store(kept)
	result.claimed.Store(kept)
	return result
}
