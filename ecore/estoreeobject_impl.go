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
	"slices"
	"sync"
	"sync/atomic"
)

// EStoreEObjectImpl is an EObject whose values are kept in a store set on it (SetEStore), and
// cached when it caches (SetCache). Its values and the store lists of its many-valued features
// are kept in the compact cache of CompactEStoreEObjectImpl, read without lock.
type EStoreEObjectImpl struct {
	CompactEStoreEObjectImpl
	// config is the store and the cache flag of the object. It is never changed but replaced
	// under mutex, with the epoch of the object: a value read with a configuration is cached only
	// while the object is at the epoch it was read at.
	config atomic.Pointer[eStoreEObjectConfig]
	// mutex serializes the writers of the object, and is held by Lock while the object is
	// encoded. Readers never take it.
	mutex sync.Mutex
	// lockedLists are the store lists locked by Lock, guarded by mutex: a pointer, as it is
	// set only while the object is locked
	lockedLists *[]*EStoreList
}

// eStoreEObjectConfig is a configuration of an EStoreEObjectImpl. It is never changed.
type eStoreEObjectConfig struct {
	store EStore
	cache bool
}

func (c *eStoreEObjectConfig) getStore() EStore {
	if c == nil {
		return nil
	}
	return c.store
}

func (c *eStoreEObjectConfig) isCache() bool {
	return c != nil && c.cache
}

func NewEStoreEObjectImpl(cache bool) *EStoreEObjectImpl {
	o := new(EStoreEObjectImpl)
	o.config.Store(&eStoreEObjectConfig{cache: cache})
	o.SetInterfaces(o)
	o.Initialize()
	return o
}

func (o *EStoreEObjectImpl) AsEStoreEObject() EStoreEObject {
	return o.GetInterfaces().(EStoreEObject)
}

// Lock prevents the writes to the object and to its store lists until Unlock. The object can be
// read meanwhile, by the goroutine holding the lock too.
func (o *EStoreEObjectImpl) Lock() {
	o.mutex.Lock()
	if lists := lockStoreLists(o.cachedValues()); lists != nil {
		o.lockedLists = &lists
	}
}

func (o *EStoreEObjectImpl) Unlock() {
	if o.lockedLists != nil {
		unlockStoreLists(*o.lockedLists)
	}
	o.lockedLists = nil
	o.mutex.Unlock()
}

func (o *EStoreEObjectImpl) GetEStore() EStore {
	return o.config.Load().getStore()
}

// reconfigure sets the store and the cache flag of the object, and replaces its cached values
// with the ones values returns from the current ones, which it returns. mutex must be held.
func (o *EStoreEObjectImpl) reconfigure(store EStore, cache bool, values func(current []cachedFeatureValue) []cachedFeatureValue) []cachedFeatureValue {
	next := &eStoreEObjectConfig{store: store, cache: cache}
	epoch := o.epoch.Load()
	for {
		c, base, _ := o.cacheAt(epoch)
		// sealed: a value cached in place meanwhile is in its values
		base.seal()
		current := base.featureValues()
		var replaced *compactCache
		for _, v := range values(current) {
			replaced = replaced.with(epoch+1, v.featureID, v.value)
		}
		// unless a value read from the store was cached meanwhile
		if o.cache.CompareAndSwap(c, replaced) {
			// the cache of the next epoch first, read at once; then the configuration, and the
			// epoch: from now on, a value read with the previous configuration fails to be cached
			o.config.Store(next)
			o.epoch.Store(epoch + 1)
			return current
		}
	}
}

func (o *EStoreEObjectImpl) SetEStore(newStore EStore) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.SetEStoreLocked(newStore)
}

// SetEStoreLocked sets the store of the object: mutex must be held, by Lock or SetEStore.
func (o *EStoreEObjectImpl) SetEStoreLocked(newStore EStore) {
	current := o.config.Load()
	oldStore := current.getStore()
	if oldStore == newStore {
		return
	}
	cache := current.isCache()
	// the lists not read yet, created on the previous store when detaching
	var created []cachedFeatureValue
	old := o.reconfigure(newStore, cache, func(values []cachedFeatureValue) []cachedFeatureValue {
		if newStore == nil {
			// build cache with previous store: all the single values when not caching, the ones
			// not cached yet when caching, which were lost (audit I08), and the lists not read
			// yet, which were created empty after the detach (audit E10)
			values = slices.Clone(values)
			created = created[:0]
			for featureID := range o.EClass().GetFeatureCount() {
				eFeature := o.eDynamicFeature(featureID)
				if eFeature.IsTransient() {
					continue
				}
				isCached := slices.ContainsFunc(values, func(v cachedFeatureValue) bool { return v.featureID == featureID })
				if eFeature.IsMany() {
					if !isCached {
						var list any
						if IsMapType(eFeature) {
							list = o.createMap(eFeature, oldStore, cache)
						} else {
							list = o.createList(eFeature, oldStore, cache)
						}
						created = append(created, cachedFeatureValue{featureID: featureID, value: list})
						values = setFeatureValue(values, featureID, list)
					}
					continue
				}
				if cache && isCached {
					continue
				}
				values = setFeatureValue(values, featureID, oldStore.Get(o.AsEObject(), eFeature, NO_INDEX))
			}
			return values
		}
		if !cache {
			// clear the single values because we are not caching: the lists, bound to the new store
			// below, are kept, as their holders keep them (audit E06), and the transient values,
			// which are nowhere else (audit E07)
			return o.keptValues(values)
		}
		return values
	})
	if newStore != nil {
		// set container in store
		o.setContainerInStore()
	}

	// set children collection store: the lists, and the lists of the maps, which were not bound
	// and kept writing to no store (audit E03). Without store, they read their elements from the
	// previous one, which they kept writing to (audit I08)
	for _, v := range slices.Concat(old, created) {
		if storeList := storeListOf(v.value); storeList != nil {
			if o.lockedLists != nil && slices.Contains(*o.lockedLists, storeList) {
				// locked with the object by Lock
				storeList.SetEStoreLocked(newStore)
			} else {
				storeList.SetEStore(newStore)
			}
			if storeMap, _ := v.value.(*EStoreMap); storeMap != nil {
				storeMap.resetIndex()
			}
		}
	}
}

func (o *EStoreEObjectImpl) SetCache(cache bool) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	current := o.config.Load()
	if current.isCache() == cache {
		return
	}
	store := current.getStore()
	old := o.reconfigure(store, cache, func(values []cachedFeatureValue) []cachedFeatureValue {
		if store != nil {
			// the single values are read again from the store; the lists, switched to the new
			// caching below, are kept, as their holders keep them (audit E06), and the transient
			// values, which are nowhere else (audit E07)
			return o.keptValues(values)
		}
		return values
	})
	// set cache for all properties
	for _, v := range old {
		if sc, _ := v.value.(ECacheProvider); sc != nil {
			sc.SetCache(cache)
		}
	}
}

// keptValues returns the values of values a new store or caching keeps: the values of the
// many-valued features, the lists and the maps of the object, made once by EDynamicGet, and the
// values of the transient features, kept in the cache only.
func (o *EStoreEObjectImpl) keptValues(values []cachedFeatureValue) []cachedFeatureValue {
	return slices.DeleteFunc(slices.Clone(values), func(v cachedFeatureValue) bool {
		eFeature := o.eDynamicFeature(v.featureID)
		return eFeature == nil || !eFeature.IsMany() && !eFeature.IsTransient()
	})
}

func (o *EStoreEObjectImpl) IsCache() bool {
	return o.config.Load().isCache()
}

// ClearCache clears the cached values, as CompactEStoreEObjectImpl: a value read from the store
// before the clear is not cached after it (audit E02). It holds mutex, as reconfigure.
func (o *EStoreEObjectImpl) ClearCache() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.CompactEStoreEObjectImpl.ClearCache()
}

// the store is read without holding the object : the store may wait for another goroutine
// that needs the object, as the store writer encoding it

func (o *EStoreEObjectImpl) EDynamicIsSet(dynamicFeatureID int) bool {
	var eFeature EStructuralFeature
	cached := o.getCached(dynamicFeatureID)
	if cached != nil {
		// an unsettable feature is set when the store says so (see isSetKnownByStore)
		if eFeature = o.eDynamicFeature(dynamicFeatureID); !isSetKnownByStore(eFeature) {
			return isSetValue(eFeature, cached)
		}
	}
	if store := o.config.Load().getStore(); store != nil {
		if eFeature == nil {
			eFeature = o.eDynamicFeature(dynamicFeatureID)
		}
		return store.IsSet(o.AsEObject(), eFeature)
	}
	return cached != nil && isSetValue(eFeature, cached)
}

func (o *EStoreEObjectImpl) EDynamicGet(dynamicFeatureID int) any {
	// retrieve value
	if result := o.getCached(dynamicFeatureID); result != nil {
		return result
	}
	for {
		// the epoch first: a configuration replaced after it advances it
		epoch := o.epoch.Load()
		config := o.config.Load()
		// compute value
		var result any
		cache := false
		store := config.getStore()
		objectCache := config.isCache()
		if eFeature := o.eDynamicFeature(dynamicFeatureID); !eFeature.IsTransient() {
			if eFeature.IsMany() {
				if IsMapType(eFeature) {
					result = o.createMap(eFeature, store, objectCache)
				} else {
					result = o.createList(eFeature, store, objectCache)
				}
				// feature is a container : create corresponding container type and cache it
				// in properties to avoid multiple allocation of the same container
				cache = true
			} else if store != nil {
				// feature is not transient and we have a store
				result = store.Get(o.AsEObject(), eFeature, NO_INDEX)
				cache = objectCache
			}
		}
		if !cache || result == nil {
			return result
		}
		// store value in properties, unless set meanwhile
		if value, cached := o.cacheIfAbsentAt(epoch, dynamicFeatureID, result); cached {
			return value
		}
		// store or cache changed meanwhile: compute again
	}
}

func (o *EStoreEObjectImpl) EDynamicSet(dynamicFeatureID int, value any) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.eDynamicSetLocked(dynamicFeatureID, value)
}

// eDynamicSetLocked is EDynamicSet, mutex held.
func (o *EStoreEObjectImpl) eDynamicSetLocked(dynamicFeatureID int, value any) {
	eFeature := o.eDynamicFeature(dynamicFeatureID)
	config := o.config.Load()
	if store := config.getStore(); store != nil && !eFeature.IsTransient() {
		// store and feature is not transient
		store.Set(o.AsEObject(), eFeature, NO_INDEX, value, false)
		if !config.isCache() {
			// no cache : the value is in the store only
			return
		}
	}
	// cached, or no store or transient feature: the cache is the only place of the value
	if value == nil {
		// a value read before is not cached after the set (audit E04)
		o.unsetCached(dynamicFeatureID)
		return
	}
	o.setCached(dynamicFeatureID, value)
}

func (o *EStoreEObjectImpl) EDynamicUnset(dynamicFeatureID int) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.eDynamicUnsetLocked(dynamicFeatureID)
}

// eDynamicUnsetLocked is EDynamicUnset, mutex held.
func (o *EStoreEObjectImpl) eDynamicUnsetLocked(dynamicFeatureID int) {
	eFeature := o.eDynamicFeature(dynamicFeatureID)
	if store := o.config.Load().getStore(); store != nil && !eFeature.IsTransient() {
		store.UnSet(o.AsEObject(), eFeature)
	}
	// after the store: a value read from the store before is not cached after the unset (audit E04)
	o.unsetCached(dynamicFeatureID)
}

func (o *EStoreEObjectImpl) eDynamicFeature(dynamicFeatureID int) EStructuralFeature {
	return o.EClass().GetEStructuralFeature(o.EStaticFeatureCount() + dynamicFeatureID)
}

func (o *EStoreEObjectImpl) createList(eFeature EStructuralFeature, store EStore, cache bool) EList {
	l := NewEStoreList(o.AsEObject(), eFeature, store)
	l.SetCache(cache)
	return l
}

func (o *EStoreEObjectImpl) createMap(eFeature EStructuralFeature, store EStore, cache bool) EMap {
	eClass := eFeature.GetEType().(EClass)
	m := NewEStoreMap(eClass, o.AsEObject(), eFeature, store)
	m.SetCache(cache)
	return m
}
