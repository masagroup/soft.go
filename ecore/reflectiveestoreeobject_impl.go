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
)

type internalReflectiveEStoreEObjectImpl interface {
	GetEStore() EStore
}

// ReflectiveEStoreEObjectImpl is an abstract reflective EObject implementation.
// It defines no store fields; concrete structs must implement GetEStore() EStore.
// All values (persistent cache and transient values) are held as strong references.
//
// Deprecated: use CompactEStoreEObjectImpl, which behaves the same with less memory
// (64 bytes instead of 120, and only the cached values instead of a slot per feature) and lets
// the concrete type create its lists and maps (CreateList, CreateMap). A concrete type that needs
// ELockProvider for the SQL encoder provides Lock and Unlock. ReflectiveEStoreEObjectImpl will be
// removed in the next major version.
type ReflectiveEStoreEObjectImpl struct {
	ReflectiveEObjectImpl
	// values are the cached and transient values, read without lock
	values eStoreProperties
	// mutex serializes the writers of the object, and is held by Lock while the object is
	// encoded. Readers never take it.
	mutex sync.Mutex
	// lockedLists are the store lists locked by Lock, guarded by mutex
	lockedLists []*EStoreList
	// container is the container of the object and its feature ID, nil while not known, in place
	// of the packed fields of ReflectiveEObjectImpl: it is read from the store by the first
	// reader, and published with a compare-and-swap, as readers do not take a lock (audit E09).
	container atomic.Pointer[compactContainer]
}

func (o *ReflectiveEStoreEObjectImpl) Initialize() {
	o.ReflectiveEObjectImpl.Initialize()
	// the container is not known yet (nil)
	o.container.Store(nil)
}

func (o *ReflectiveEStoreEObjectImpl) asInternal() internalReflectiveEStoreEObjectImpl {
	return o.GetInterfaces().(internalReflectiveEStoreEObjectImpl)
}

func (o *ReflectiveEStoreEObjectImpl) getStore() EStore {
	return o.asInternal().GetEStore()
}

// Lock prevents the writes to the object and to its store lists until Unlock. The object can be
// read meanwhile, by the goroutine holding the lock too.
func (o *ReflectiveEStoreEObjectImpl) Lock() {
	o.mutex.Lock()
	o.lockedLists = lockStoreLists(o.values.all())
}

func (o *ReflectiveEStoreEObjectImpl) Unlock() {
	unlockStoreLists(o.lockedLists)
	o.lockedLists = nil
	o.mutex.Unlock()
}

// the store is read without holding the object : the store may wait for another goroutine
// that needs the object, as the store writer encoding it

func (o *ReflectiveEStoreEObjectImpl) EDynamicGet(dynamicFeatureID int) any {
	// 1. Cache hit
	if result := o.values.get(dynamicFeatureID); result != nil {
		return result
	}

	// 2. Cache miss
	var result any
	cache := false
	if feature := o.eDynamicFeature(dynamicFeatureID); !feature.IsTransient() {
		if feature.IsMany() {
			if IsMapType(feature) {
				result = o.createMap(feature, o.getStore())
			} else {
				result = o.createList(feature, o.getStore())
			}
			cache = true
		} else if store := o.getStore(); store != nil {
			result = store.Get(o.AsEObject(), feature, NO_INDEX)
			cache = true
		}
	} else if feature.IsMany() {
		if IsMapType(feature) {
			result = o.createMap(feature, nil)
		} else {
			result = o.createList(feature, nil)
		}
		cache = true
	}

	if cache && result != nil {
		// unless set meanwhile
		return o.values.setIfAbsent(dynamicFeatureID, result, o.EClass())
	}
	return result
}

func (o *ReflectiveEStoreEObjectImpl) EDynamicSet(dynamicFeatureID int, value any) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	feature := o.eDynamicFeature(dynamicFeatureID)

	if !feature.IsTransient() {
		if store := o.getStore(); store != nil {
			store.Set(o.AsEObject(), feature, NO_INDEX, value, false)
		}
	}

	o.values.set(dynamicFeatureID, value, o.EClass())
}

func (o *ReflectiveEStoreEObjectImpl) EDynamicIsSet(dynamicFeatureID int) bool {
	if cached := o.values.get(dynamicFeatureID); cached != nil {
		return isSetValue(o.eDynamicFeature(dynamicFeatureID), cached)
	}

	feature := o.eDynamicFeature(dynamicFeatureID)
	if !feature.IsTransient() {
		if store := o.getStore(); store != nil {
			return store.IsSet(o.AsEObject(), feature)
		}
	}
	return false
}

func (o *ReflectiveEStoreEObjectImpl) EDynamicUnset(dynamicFeatureID int) {
	o.mutex.Lock()
	defer o.mutex.Unlock()

	o.values.unset(dynamicFeatureID)

	feature := o.eDynamicFeature(dynamicFeatureID)
	if !feature.IsTransient() {
		if store := o.getStore(); store != nil {
			store.UnSet(o.AsEObject(), feature)
		}
	}
}

func (o *ReflectiveEStoreEObjectImpl) eDynamicFeature(dynamicFeatureID int) EStructuralFeature {
	return o.EClass().GetEStructuralFeature(o.EStaticFeatureCount() + dynamicFeatureID)
}

func (o *ReflectiveEStoreEObjectImpl) createList(feature EStructuralFeature, store EStore) EList {
	l := NewEStoreList(o.AsEObject(), feature, store)
	l.SetCache(true)
	return l
}

func (o *ReflectiveEStoreEObjectImpl) createMap(feature EStructuralFeature, store EStore) EMap {
	eClass := feature.GetEType().(EClass)
	return NewEStoreMap(eClass, o.AsEObject(), feature, store)
}

func (o *ReflectiveEStoreEObjectImpl) ESetInternalContainer(newContainer EObject, newContainerFeatureID int) {
	o.container.Store(&compactContainer{container: newContainer, featureID: newContainerFeatureID})
	o.setContainerInStore()
}

func (o *ReflectiveEStoreEObjectImpl) EInternalContainer() EObject {
	return o.loadContainer().container
}

func (o *ReflectiveEStoreEObjectImpl) EInternalContainerFeatureID() int {
	return o.loadContainer().featureID
}

// loadContainer returns the container of the object, read from the store while not known, none
// without store. It writes nothing but the published container, with a compare-and-swap: a
// container set meanwhile wins.
func (o *ReflectiveEStoreEObjectImpl) loadContainer() *compactContainer {
	if c := o.container.Load(); c != nil {
		return c
	}
	loaded := noContainer
	if store := o.getStore(); store != nil {
		if container, feature := store.GetContainer(o.AsEObject()); container != nil && feature != nil {
			featureID := EOPPOSITE_FEATURE_BASE - container.EClass().GetFeatureID(feature)
			if reference, _ := feature.(EReference); reference != nil {
				if opposite := reference.GetEOpposite(); opposite != nil {
					featureID = o.AsEObject().EClass().GetFeatureID(opposite)
				}
			}
			loaded = &compactContainer{container: container, featureID: featureID}
		}
	}
	if o.container.CompareAndSwap(nil, loaded) {
		return loaded
	}
	return o.container.Load()
}

// setContainerInStore writes the container of the object in its store, when it is known: an
// unknown container is the one the store has.
func (o *ReflectiveEStoreEObjectImpl) setContainerInStore() {
	if store := o.getStore(); store != nil {
		c := o.container.Load()
		if c == nil {
			return
		}
		var containerFeature EStructuralFeature
		if container := c.container; container != nil {
			if c.featureID <= EOPPOSITE_FEATURE_BASE {
				containerFeature = container.EClass().GetEStructuralFeature(EOPPOSITE_FEATURE_BASE - c.featureID)
			} else {
				containerFeature = o.AsEObject().EClass().GetEStructuralFeature(c.featureID).(EReference).GetEOpposite()
			}
		}
		store.SetContainer(o.AsEObject(), c.container, containerFeature)
	}
}
