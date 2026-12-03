// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import "sync"

type BasicEMap struct {
	EList
	interfaces any
	// mapData indexes the entries by their key when they were added. The values are read from the
	// entries: a copy of them was stale after an entry was changed (audit B01). A hit is checked
	// against the key of its entry, changed meanwhile: as EMF's BasicEMap, whose hash buckets are
	// those of the keys when the entries were added, an entry whose key changed is found by neither
	// key.
	mapData map[any]EMapEntry
	// mapDuplicates is true when an entry was not indexed because another entry had its key: the
	// removal of an indexed entry then drops the index, rebuilt with the other entry (audit B07)
	mapDuplicates bool
	mapMutex      sync.Mutex
}

type eMapEntryFactory interface {
	newEntry(key any, value any) EMapEntry
}

type basicEMapList struct {
	BasicEList
	m *BasicEMap
}

func newBasicEMapList(m *BasicEMap) *basicEMapList {
	l := new(basicEMapList)
	l.interfaces = l
	l.data = []any{}
	l.isUnique = true
	l.m = m
	return l
}

func (ml *basicEMapList) DidAdd(index int, elem any) {
	entry := elem.(EMapEntry)
	ml.m.doAdd(entry)
}

func (ml *basicEMapList) DidSet(index int, newElem any, oldElem any) {
	newEntry := newElem.(EMapEntry)
	oldEntry := oldElem.(EMapEntry)
	ml.m.doRemove(oldEntry)
	ml.m.doAdd(newEntry)
}

func (ml *basicEMapList) DidRemove(index int, oldElem any) {
	oldEntry := oldElem.(EMapEntry)
	ml.m.doRemove(oldEntry)
}

func (ml *basicEMapList) DidClear(oldObjects []any) {
	ml.m.doClear()
}

func NewBasicEMap() *BasicEMap {
	basicEMap := &BasicEMap{}
	basicEMap.EList = newBasicEMapList(basicEMap)
	basicEMap.interfaces = basicEMap
	return basicEMap
}

// IsSet returns true when the list of the entries is set (EUnsettableList).
func (m *BasicEMap) IsSet() bool {
	return isSetList(m.EList)
}

// Unset unsets the list of the entries (EUnsettableList).
func (m *BasicEMap) Unset() {
	unsetList(m.EList)
}

func (m *BasicEMap) asEMapEntryFactory() eMapEntryFactory {
	return m.interfaces.(eMapEntryFactory)
}

func (m *BasicEMap) getEntryForKey(key any) EMapEntry {
	for anyEntry := range m.All() {
		entry := anyEntry.(EMapEntry)
		if entry.GetKey() == key {
			return entry
		}
	}
	return nil
}

// indexedEntry returns the entry of key in the index of the entries, nil if there is none
func (m *BasicEMap) indexedEntry(key any) EMapEntry {
	m.mapMutex.Lock()
	defer m.mapMutex.Unlock()
	m.initDataMap()
	if e := m.mapData[key]; e != nil && e.GetKey() == key {
		return e
	}
	return nil
}

func (m *BasicEMap) GetValue(key any) any {
	if e := m.indexedEntry(key); e != nil {
		return e.GetValue()
	}
	return nil
}

func (m *BasicEMap) Put(key any, value any) {
	if e := m.getEntryForKey(key); e != nil {
		e.SetValue(value)
	} else {
		m.Add(m.asEMapEntryFactory().newEntry(key, value))
	}
}

type eMapEntryImpl struct {
	key   any
	value any
}

func (e *eMapEntryImpl) GetKey() any {
	return e.key
}

func (e *eMapEntryImpl) SetKey(key any) {
	e.key = key
}

func (e *eMapEntryImpl) GetValue() any {
	return e.value
}

func (e *eMapEntryImpl) SetValue(value any) {
	e.value = value
}

func (m *BasicEMap) newEntry(key any, value any) EMapEntry {
	return &eMapEntryImpl{key: key, value: value}
}

func (m *BasicEMap) RemoveKey(key any) any {
	if e := m.getEntryForKey(key); e != nil {
		m.Remove(e)
		return e.GetValue()
	}
	return nil
}

func (m *BasicEMap) ContainsValue(value any) bool {
	for it := m.Iterator(); it.HasNext(); {
		e := it.Next().(EMapEntry)
		if e.GetValue() == value {
			return true
		}
	}
	return false
}

func (m *BasicEMap) ContainsKey(key any) bool {
	return m.indexedEntry(key) != nil
}

// ToMap returns a new map of the keys and the values of the entries, the first entry of a key
// winning
func (m *BasicEMap) ToMap() map[any]any {
	result := make(map[any]any, m.Size())
	for anyEntry := range m.All() {
		entry := anyEntry.(EMapEntry)
		if key := entry.GetKey(); !hasKey(result, key) {
			result[key] = entry.GetValue()
		}
	}
	return result
}

func hasKey(m map[any]any, key any) bool {
	_, exists := m[key]
	return exists
}

func (m *BasicEMap) initDataMap() {
	if m.mapData == nil {
		m.mapData = make(map[any]EMapEntry, m.Size())
		m.mapDuplicates = false
		for itEntry := m.Iterator(); itEntry.HasNext(); {
			m.indexEntry(itEntry.Next().(EMapEntry))
		}
	}
}

// indexEntry indexes e by its key, unless a valid entry has the key already
func (m *BasicEMap) indexEntry(e EMapEntry) {
	key := e.GetKey()
	if indexed := m.mapData[key]; indexed == nil || indexed.GetKey() != key {
		m.mapData[key] = e
	} else if indexed != e {
		m.mapDuplicates = true
	}
}

func (m *BasicEMap) doAdd(e EMapEntry) {
	m.mapMutex.Lock()
	if m.mapData != nil {
		m.indexEntry(e)
	}
	m.mapMutex.Unlock()
}

func (m *BasicEMap) doRemove(e EMapEntry) {
	m.mapMutex.Lock()
	// the index of a removed entry whose key changed meanwhile is never valid again
	if key := e.GetKey(); m.mapData[key] == e {
		if m.mapDuplicates {
			// another entry may have the key: the index is rebuilt with it
			m.mapData = nil
		} else {
			delete(m.mapData, key)
		}
	}
	m.mapMutex.Unlock()
}

func (m *BasicEMap) doClear() {
	m.mapMutex.Lock()
	m.mapData = nil
	m.mapMutex.Unlock()
}
