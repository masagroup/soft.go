// *****************************************************************************
// Copyright(c) 2023 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

type eStoreEMapList struct {
	EStoreList
	m *EStoreMap
}

func (ml *eStoreEMapList) DidAdd(index int, elem any) {
	entry := elem.(EMapEntry)
	ml.m.doAdd(entry)
}

func (ml *eStoreEMapList) DidSet(index int, newElem any, oldElem any) {
	newEntry := newElem.(EMapEntry)
	oldEntry := oldElem.(EMapEntry)
	ml.m.doRemove(oldEntry)
	ml.m.doAdd(newEntry)
}

func (ml *eStoreEMapList) DidRemove(index int, oldElem any) {
	oldEntry := oldElem.(EMapEntry)
	ml.m.doRemove(oldEntry)
}

func (ml *eStoreEMapList) DidClear(oldObjects []any) {
	ml.m.doClear()
}

func newEStoreEMapList(m *EStoreMap, owner EObject, feature EStructuralFeature, store EStore) *eStoreEMapList {
	l := &eStoreEMapList{m: m}
	l.Initialize(owner, feature, store)
	l.SetInterfaces(l)
	return l
}

type EStoreMap struct {
	BasicEObjectMap
}

func NewEStoreMap(entryClass EClass, owner EObject, feature EStructuralFeature, store EStore) *EStoreMap {
	m := &EStoreMap{}
	m.EList = newEStoreEMapList(m, owner, feature, store)
	m.entryClass = entryClass
	m.owner = owner
	m.interfaces = m
	return m
}

// GetEStore returns the store of the list of the entries: a copy of it in the map was not changed
// when the object bound its list to a new store (audit E03)
func (m *EStoreMap) GetEStore() EStore {
	return m.EList.(EStoreProvider).GetEStore()
}

func (m *EStoreMap) SetEStore(store EStore) {
	m.EList.(EStoreProvider).SetEStore(store)
	m.resetIndex()
}

// resetIndex drops the index of the entries, built again from the entries of the store
func (m *EStoreMap) resetIndex() {
	m.mapMutex.Lock()
	m.mapData = nil
	m.mapMutex.Unlock()
}

// storeListOf returns the store list of a value of a store object: the list itself, or the list of
// the entries of a map, nil for another value
func storeListOf(value any) *EStoreList {
	switch v := value.(type) {
	case *EStoreList:
		return v
	case *EStoreMap:
		if l, _ := v.EList.(*eStoreEMapList); l != nil {
			return &l.EStoreList
		}
	}
	return nil
}

// Set object with a cache for its feature values
func (m *EStoreMap) SetCache(cache bool) {
	// reset map data, under the mutex guarding it
	m.mapMutex.Lock()
	m.mapData = nil
	m.mapMutex.Unlock()
	// set internal list cache
	cacheProvider := m.EList.(ECacheProvider)
	cacheProvider.SetCache(cache)
}

// Returns true if object is caching feature values
func (m *EStoreMap) IsCache() bool {
	cacheProvider := m.EList.(ECacheProvider)
	return cacheProvider.IsCache()
}

func (m *EStoreMap) newEntry(key any, value any) EMapEntry {
	eFactory := getClassFactory(m.owner, m.entryClass)
	newEntry := eFactory.Create(m.entryClass).(EMapEntry)
	// an entry of a class without a store, such as EStringToStringMapEntry, has no cache
	if newCacheProvider, isCacheProvider := newEntry.(ECacheProvider); isCacheProvider {
		newCacheProvider.SetCache(m.IsCache())
	}
	newEntry.SetKey(key)
	newEntry.SetValue(value)
	return newEntry
}
