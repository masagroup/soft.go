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
	"iter"
	"slices"
	"sync"
	"sync/atomic"
)

// EStoreList is a list whose elements are kept in a store, in a cache, or both.
//
// Its state (cached elements, size, store, cache flag) is never changed but replaced by the
// writers, which hold mutex: readers read it without lock. An element added at the end is written
// past the length of the published cache, which the readers of an older state don't read: adding
// is amortized O(1). The other changes of the cache copy it.
type EStoreList struct {
	BasicENotifyingList
	state   atomic.Pointer[eStoreListState]
	mutex   sync.Mutex
	owner   EObject
	feature EStructuralFeature
	// proxies tells whether the list resolves the proxies it holds: its feature is a reference
	// resolving proxies. It is read at each access to an element.
	proxies bool
	// flags holds what else the feature of the list is (storeListContainment...), set by
	// Initialize: one byte rather than one bool each, so that the list fits in a smaller size class.
	flags uint8
	// isSet tells whether the list of an unsettable feature without store is set: read without lock
	isSet atomic.Bool
}

// The flags of an EStoreList, from its feature.
const (
	// storeListContainment is set for a list of contained objects.
	storeListContainment uint8 = 1 << iota
	// storeListInverse is set for a list whose changes update the objects it holds: a containment
	// or a reference with an opposite.
	storeListInverse
	// storeListOpposite is set for a list whose feature has an opposite.
	storeListOpposite
)

// has reports whether flag is set on the list.
func (list *EStoreList) has(flag uint8) bool {
	return list.flags&flag != 0
}

// eStoreListState is a state of an EStoreList. It is never changed once published.
type eStoreListState struct {
	// data is the cache of the elements, nil when not caching with a store. The elements up to
	// its length are never changed: the next state appends past it, or uses a copy.
	data  []any
	store EStore
	// size is the number of elements: an int32, so that the state fits in 48 bytes. It is
	// negative in the state of an EStoreListSharedState, which the lists sharing it don't know,
	// and in the states of a list born from it while it has a store and no cache: their store
	// gives it (sizeOf).
	size  int32
	cache bool
}

func (s *eStoreListState) clone() *eStoreListState {
	result := *s
	return &result
}

// EStoreListSharedState is the initial state of the lists of a store that don't cache their
// elements and seldom change: the lists initialized with it (EStoreList.InitializeShared) share it
// until their first change, instead of holding a state of their own each (48 bytes), and don't
// ask their store for their size when they are made. A list sharing it asks its store for its
// size at each Size, and keeps doing so after its first change while it has a store and no
// cache: the content of such a store may change by another way than the list. It is never
// changed: a change of a list gives the list a state of its own.
type EStoreListSharedState struct {
	state eStoreListState
}

// NewEStoreListSharedState returns the initial state of lists of store, which must not be nil.
func NewEStoreListSharedState(store EStore) *EStoreListSharedState {
	if store == nil {
		panic("ecore: the shared state of store lists needs a store")
	}
	return &EStoreListSharedState{state: eStoreListState{store: store, size: -1}}
}

// cloneState returns a copy of s to change: the state of the list then. A state whose store
// gives the size, as a shared state, keeps it so: its size was frozen at the first change of the
// list, and no change of the store by another way was seen after (audit E13).
func (list *EStoreList) cloneState(s *eStoreListState) *eStoreListState {
	return s.clone()
}

// addSize adds n to the size of s, unless its store gives it.
func (s *eStoreListState) addSize(n int) {
	if s.size >= 0 {
		s.size += int32(n)
	}
}

// sizeOf returns the number of elements of the list in state s.
func (list *EStoreList) sizeOf(s *eStoreListState) int {
	if s.size < 0 {
		return s.store.Size(list.owner, list.feature)
	}
	return int(s.size)
}

func NewEStoreList(owner EObject, feature EStructuralFeature, store EStore) *EStoreList {
	list := &EStoreList{}
	list.Initialize(owner, feature, store)
	list.SetInterfaces(list)
	return list
}

func (list *EStoreList) Initialize(owner EObject, feature EStructuralFeature, store EStore) {
	state := &eStoreListState{store: store}
	if store != nil {
		// one store <=> no data
		state.size = int32(store.Size(owner, feature))
	} else {
		// no store <=> we need data
		state.data = []any{}
	}
	list.initialize(owner, feature, state)
}

// InitializeShared initializes the list as Initialize does with the store of shared, without
// cache, the list sharing the state shared with the other lists of the store until its first
// change: see EStoreListSharedState.
func (list *EStoreList) InitializeShared(owner EObject, feature EStructuralFeature, shared *EStoreListSharedState) {
	list.initialize(owner, feature, &shared.state)
}

func (list *EStoreList) initialize(owner EObject, feature EStructuralFeature, state *eStoreListState) {
	list.isUnique = feature.IsUnique()
	list.owner = owner
	list.feature = feature
	list.state.Store(state)
	list.proxies = false
	list.flags = 0
	if ref, _ := feature.(EReference); ref != nil {
		if ref.IsContainment() {
			list.flags |= storeListContainment | storeListInverse
		}
		list.proxies = ref.IsResolveProxies()
		if ref.GetEOpposite() != nil {
			list.flags |= storeListInverse | storeListOpposite
		}
	}

}

func (list *EStoreList) GetOwner() EObject {
	return list.owner
}

func (list *EStoreList) GetNotifier() ENotifier {
	return list.owner
}

func (list *EStoreList) GetFeature() EStructuralFeature {
	return list.feature
}

func (list *EStoreList) GetFeatureID() int {
	return list.owner.EClass().GetFeatureID(list.feature)
}

// DidChange records the list of an unsettable feature as set.
func (list *EStoreList) DidChange() {
	list.isSet.Store(true)
}

// IsSet returns true when the list is set (EUnsettableList): for an unsettable feature, as its
// store tells, or without store when it changed since it was created or unset; else when it is not
// empty.
func (list *EStoreList) IsSet() bool {
	if !list.feature.IsUnsettable() {
		return !list.Empty()
	}
	if store := list.state.Load().store; store != nil {
		return store.IsSet(list.owner, list.feature)
	}
	return list.isSet.Load()
}

// Unset clears the list (EUnsettableList) and, for an unsettable feature, unsets it in the store
// and notifies UNSET, from the old set state to false.
func (list *EStoreList) Unset() {
	list.Clear()
	if list.feature.IsUnsettable() {
		oldIsSet := list.IsSet()
		list.mutex.Lock()
		list.isSet.Store(false)
		if store := list.state.Load().store; store != nil {
			store.UnSet(list.owner, list.feature)
		}
		list.mutex.Unlock()
		list.createAndDispatchNotification(nil, UNSET, oldIsSet, false, NO_INDEX)
	}
}

// Lock prevents the writes to the list until Unlock. The list can be read meanwhile, by the
// goroutine holding the lock too.
func (list *EStoreList) Lock() {
	list.mutex.Lock()
}

func (list *EStoreList) Unlock() {
	list.mutex.Unlock()
}

func (list *EStoreList) GetEStore() EStore {
	return list.state.Load().store
}

func (list *EStoreList) SetEStore(newStore EStore) {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	list.SetEStoreLocked(newStore)
}

// SetEStoreLocked sets the store of the list: mutex must be held.
func (list *EStoreList) SetEStoreLocked(newStore EStore) {
	current := list.state.Load()
	if oldStore := current.store; oldStore != newStore {
		state := list.cloneState(current)
		state.store = newStore
		if newStore == nil {
			// unbind previous store
			if !state.cache {
				// got to backup store if data is not existing
				state.data = slices.Clip(oldStore.ToArray(list.owner, list.feature))
				// counted from now on, as there is no store to give it
				state.size = int32(len(state.data))
			}
		} else {
			if !state.cache {
				state.data = nil
			}
		}
		list.state.Store(state)
	}
}

// Set object with a cache for its feature values
func (list *EStoreList) SetCache(cache bool) {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	current := list.state.Load()
	if current.cache != cache {
		state := list.cloneState(current)
		state.cache = cache
		var data []any
		if cache {
			// one cache
			if state.store != nil {
				// if there is a store , create data with store values
				data = slices.Clip(state.store.ToArray(list.owner, list.feature))
				// counted from now on, as the cache holds the elements
				state.size = int32(len(data))
			} else {
				// data is the new cache
				data = state.data
			}
			state.data = data
			// if no data, set list.data as empty data
			if state.data == nil {
				state.data = []any{}
			}
		} else {
			// no cache
			data = state.data
			if state.store != nil {
				// if there is a store, we can remove data
				// otherwise keep it
				state.data = nil
			}
		}
		list.state.Store(state)

		// set cache for all list elements
		for _, v := range data {
			if sc, _ := v.(ECacheProvider); sc != nil {
				sc.SetCache(cache)
			}
		}
	}
}

// Returns true if object is caching feature values
func (list *EStoreList) IsCache() bool {
	return list.state.Load().cache
}

// insertData returns a copy of data with elements inserted at index. At the end, it appends to
// data: the elements past its length are not read.
func insertData(data []any, index int, elements ...any) []any {
	if index == len(data) {
		return append(data, elements...)
	}
	result := make([]any, 0, len(data)+len(elements))
	result = append(result, data[:index]...)
	result = append(result, elements...)
	return append(result, data[index:]...)
}

// removeData returns a copy of data without the elements from fromIndex to toIndex.
func removeData(data []any, fromIndex, toIndex int) []any {
	result := make([]any, 0, len(data)-(toIndex-fromIndex))
	result = append(result, data[:fromIndex]...)
	return append(result, data[toIndex:]...)
}

func (list *EStoreList) PerformAdd(object any) {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	index := list.sizeOf(state)
	// add to data
	if state.data != nil {
		state.data = insertData(state.data, index, object)
	}
	// add to store
	if state.store != nil {
		state.store.Add(list.owner, list.feature, index, object)
	}
	// update size
	state.addSize(1)
	list.state.Store(state)
	// events
	listCallbacks := list.asEListCallbacks()
	listCallbacks.DidAdd(index, object)
	listCallbacks.DidChange()
}

func (list *EStoreList) PerformInsert(index int, object any) {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	// add to cache
	if state.data != nil {
		state.data = insertData(state.data, index, object)
	}
	// add to store
	if state.store != nil {
		state.store.Add(list.owner, list.feature, index, object)
	}
	// size
	state.addSize(1)
	list.state.Store(state)
	// events
	listCallbacks := list.asEListCallbacks()
	listCallbacks.DidAdd(index, object)
	listCallbacks.DidChange()
}

func (list *EStoreList) PerformInsertAll(index int, c Collection) bool {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	elements := c.ToArray()
	if len(elements) == 0 {
		return false
	}
	// add to cache
	if state.data != nil {
		state.data = insertData(state.data, index, elements...)
	}
	// add to store: a copy of the elements, as a store may write them later (the SQL store queues
	// its writes), after the caller changed its collection
	if state.store != nil {
		state.store.AddAll(list.owner, list.feature, index, NewImmutableEList(slices.Clone(elements)))
	}
	// size
	state.addSize(len(elements))
	list.state.Store(state)
	// events
	listCallbacks := list.asEListCallbacks()
	for i, object := range elements {
		listCallbacks.DidAdd(index+i, object)
		listCallbacks.DidChange()
	}
	return true
}

func (list *EStoreList) PerformClear() []any {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	var result []any

	//cache
	if state.data != nil {
		result = state.data
		state.data = []any{}
	}

	// store
	if state.store != nil {
		if result == nil {
			// clear with events
			result = state.store.ToArray(list.owner, list.feature)
		}
		state.store.Clear(list.owner, list.feature)
	}
	// size
	if state.size >= 0 {
		state.size = 0
	}
	list.state.Store(state)
	listCallbacks := list.asEListCallbacks()
	listCallbacks.DidClear(result)
	listCallbacks.DidChange()
	return result
}

func (list *EStoreList) PerformRemove(index int) any {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	var result any

	//cache
	cached := state.data != nil
	if cached {
		result = state.data[index]
		state.data = removeData(state.data, index, index+1)
	}
	//store
	if state.store != nil {
		if !cached {
			// remove with events
			result = state.store.Remove(list.owner, list.feature, index, true)
		} else {
			// remove
			_ = state.store.Remove(list.owner, list.feature, index, false)
		}
	}
	// size
	state.addSize(-1)
	list.state.Store(state)
	listCallbacks := list.asEListCallbacks()
	listCallbacks.DidRemove(index, result)
	listCallbacks.DidChange()
	return result
}

func (list *EStoreList) PerformRemoveRange(fromIndex int, toIndex int) []any {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	var result []any

	// cache
	if data := state.data; data != nil {
		result = slices.Clone(data[fromIndex:toIndex])
		state.data = removeData(data, fromIndex, toIndex)
		// store
		if state.store != nil {
			for i := fromIndex; i < toIndex; i++ {
				_ = state.store.Remove(list.owner, list.feature, fromIndex, false)
			}
		}
		state.addSize(-len(result))
		list.state.Store(state)
		listCallbacks := list.asEListCallbacks()
		for i := toIndex - 1; i >= fromIndex; i-- {
			listCallbacks.DidRemove(i, result[i-fromIndex])
		}
		listCallbacks.DidChange()
		return result
	}
	// store
	if state.store != nil {
		listCallbacks := list.asEListCallbacks()
		for i := fromIndex; i < toIndex; i++ {
			object := state.store.Remove(list.owner, list.feature, fromIndex, true)
			result = append(result, object)
			listCallbacks.DidRemove(fromIndex, object)
		}
		state.addSize(-len(result))
		list.state.Store(state)
		listCallbacks.DidChange()
	}
	return result
}

func (list *EStoreList) PerformSet(index int, object any) any {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	// cache
	var result any
	if state.data != nil {
		result = state.data[index]
		state.data = slices.Clone(state.data)
		state.data[index] = object
		list.state.Store(state)
		if state.store != nil {
			_ = state.store.Set(list.owner, list.feature, index, object, false)
		}
	} else if state.store != nil {
		// set with events
		result = state.store.Set(list.owner, list.feature, index, object, true)
	}
	listCallbacks := list.asEListCallbacks()
	listCallbacks.DidSet(index, object, result)
	listCallbacks.DidChange()
	return result
}

func (list *EStoreList) PerformMove(oldIndex, newIndex int) any {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	state := list.cloneState(list.state.Load())
	var result any
	if data := state.data; data != nil {
		result = data[oldIndex]
		if oldIndex != newIndex {
			data = slices.Clone(data)
			if newIndex < oldIndex {
				copy(data[newIndex+1:], data[newIndex:oldIndex])
			} else {
				copy(data[oldIndex:], data[oldIndex+1:newIndex+1])
			}
			data[newIndex] = result
			state.data = data
			list.state.Store(state)
			if state.store != nil {
				_ = state.store.Move(list.owner, list.feature, oldIndex, newIndex, false)
			}
			listCallbacks := list.asEListCallbacks()
			listCallbacks.DidMove(newIndex, result, oldIndex)
			listCallbacks.DidChange()
		} else if state.store != nil {
			_ = state.store.Move(list.owner, list.feature, oldIndex, newIndex, false)
		}
	} else if state.store != nil {
		result = state.store.Move(list.owner, list.feature, oldIndex, newIndex, true)
		listCallbacks := list.asEListCallbacks()
		listCallbacks.DidMove(newIndex, result, oldIndex)
		listCallbacks.DidChange()
	}
	return result
}

func (list *EStoreList) DoGet(index int) any {
	state := list.state.Load()
	return list.resolve(index, state.get(list, index))
}

func (s *eStoreListState) get(list *EStoreList, index int) any {
	if s.data != nil {
		return s.data[index]
	} else if s.store != nil {
		return s.store.Get(list.owner, list.feature, index)
	}
	return nil
}

func (list *EStoreList) resolve(index int, object any) any {
	if list.proxies {
		resolved := list.resolveProxy(object.(EObject))
		if resolved != object {
			// only update cache because only proxies are stored in a store
			if !list.cacheResolved(index, object, resolved) {
				// resolved by another reader meanwhile, which notified
				return resolved
			}
			var notifications ENotificationChain
			if list.has(storeListContainment) {
				notifications = list.interfaces.(internalENotifyingList).InverseRemove(object, notifications)
				if resolvedInternal, _ := resolved.(EObjectInternal); resolvedInternal != nil && resolvedInternal.EInternalContainer() == nil {
					notifications = list.interfaces.(internalENotifyingList).InverseAdd(resolved, notifications)
				}
			}
			list.createAndDispatchNotification(notifications, RESOLVE, object, resolved, index)
		}
		return resolved
	}
	return object
}

// cacheResolved replaces object, at index in the cache, with resolved. It reports false when
// object is not there anymore, replaced by another reader or a writer.
func (list *EStoreList) cacheResolved(index int, object any, resolved any) bool {
	list.mutex.Lock()
	defer list.mutex.Unlock()
	current := list.state.Load()
	if current.data == nil {
		return true
	}
	if index >= len(current.data) || current.data[index] != object {
		return false
	}
	state := list.cloneState(current)
	state.data = slices.Clone(state.data)
	state.data[index] = resolved
	list.state.Store(state)
	return true
}

func (list *EStoreList) resolveProxy(eObject EObject) EObject {
	if list.proxies && eObject.EIsProxy() {
		return list.owner.(EObjectInternal).EResolveProxy(eObject)
	}
	return eObject
}

func (list *EStoreList) All() iter.Seq[any] {
	return func(yield func(any) bool) {
		state := list.state.Load()
		if state.data != nil {
			for i, v := range state.data {
				if d := list.resolve(i, v); !yield(d) {
					break
				}
			}
		} else if state.store != nil {
			i := 0
			for v := range state.store.All(list.owner, list.feature) {
				if d := list.resolve(i, v); !yield(d) {
					break
				}
				i++
			}
		}
	}
}

// ToArray returns the elements of the list. The slice of a cache is returned: it must not be
// changed.
func (list *EStoreList) ToArray() []any {
	state := list.state.Load()
	if data := state.data; data != nil {
		if list.proxies {
			for i := range slices.Backward(data) {
				list.resolve(i, data[i])
			}
			// with the resolved elements
			if current := list.state.Load(); current.data != nil {
				data = current.data
			}
		}
		return slices.Clip(data)
	} else if state.store != nil {
		data := state.store.ToArray(list.owner, list.feature)
		if list.proxies {
			for i := len(data) - 1; i >= 0; i-- {
				data[i] = list.resolve(i, data[i])
			}
		}
		return data
	}
	return nil
}

func (list *EStoreList) Size() int {
	return list.sizeOf(list.state.Load())
}

func (list *EStoreList) Empty() bool {
	return list.Size() == 0
}

func (list *EStoreList) IndexOf(element any) int {
	state := list.state.Load()
	if state.data != nil {
		// the elements first, then the resolutions of the proxies, which are not stored: a scan does
		// not resolve the list (audit B08)
		if index := slices.Index(state.data, element); index != -1 || !list.scansResolutions(element) {
			return index
		}
		return list.indexOfResolution(state.data, element)
	} else if state.store != nil {
		if index := state.store.IndexOf(list.owner, list.feature, element); index != -1 || !list.scansResolutions(element) {
			return index
		}
		// the values in one read rather than one Get by index; collected before being resolved, as
		// a resolution may use the store, which must not be called from its iteration
		return list.indexOfResolution(state.store.ToArray(list.owner, list.feature), element)
	}
	return -1
}

// scansResolutions reports whether element may be the resolution of a proxy of the list: an object
// in a list resolving its proxies.
func (list *EStoreList) scansResolutions(element any) bool {
	_, isObject := element.(EObject)
	return isObject && list.proxies
}

// indexOfResolution returns the index of the first of values whose proxy resolves to element,
// without resolving the list.
func (list *EStoreList) indexOfResolution(values []any, element any) int {
	for i, value := range values {
		if eObject, _ := value.(EObject); eObject != nil && list.resolveProxy(eObject) == element {
			return i
		}
	}
	return -1
}

// Remove removes element. A cached proxy matching element by its resolution is resolved first, so that
// the inverse and the notification of the removal are those of the resolved object (audit B08).
func (list *EStoreList) Remove(element any) bool {
	index := list.IndexOf(element)
	if index == -1 {
		return false
	}
	if state := list.state.Load(); list.proxies && state.data != nil && index < len(state.data) && state.data[index] != element {
		list.resolve(index, state.data[index])
	}
	list.asInternal().DoRemove(index)
	return true
}

func (list *EStoreList) Contains(element any) bool {
	state := list.state.Load()
	if state.data != nil {
		return list.IndexOf(element) != -1
	} else if state.store != nil {
		if state.store.Contains(list.owner, list.feature, element) {
			return true
		}
		return list.scansResolutions(element) && list.indexOfResolution(state.store.ToArray(list.owner, list.feature), element) != -1
	}
	return false
}

func (list *EStoreList) InverseAdd(object any, notifications ENotificationChain) ENotificationChain {
	checkSameImplementation(list.owner, object)
	internal, _ := object.(EObjectInternal)
	if internal != nil && list.has(storeListInverse) {
		if list.has(storeListOpposite) {
			inverseReference := list.feature.(EReference).GetEOpposite()
			inverseFeatureID := internal.EClass().GetFeatureID(inverseReference)
			return internal.EInverseAdd(list.owner, inverseFeatureID, nil, notifications)
		} else {
			// the ID of the containment in the class of the owner
			featureID := list.owner.EClass().GetFeatureID(list.feature)
			return internal.EInverseAdd(list.owner, EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
		}
	}
	return notifications
}

func (list *EStoreList) InverseRemove(object any, notifications ENotificationChain) ENotificationChain {
	internal, _ := object.(EObjectInternal)
	if internal != nil && list.has(storeListInverse) {
		if list.has(storeListOpposite) {
			inverseReference := list.feature.(EReference).GetEOpposite()
			inverseFeatureID := internal.EClass().GetFeatureID(inverseReference)
			return internal.EInverseRemove(list.owner, inverseFeatureID, nil, notifications)
		} else {
			featureID := list.owner.EClass().GetFeatureID(list.feature)
			return internal.EInverseRemove(list.owner, EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
		}
	}
	return notifications
}

func (list *EStoreList) GetUnResolvedList() EList {
	if list.proxies {
		return newUnResolvedEStoreList(list)
	}
	return list
}

type unResolvedEStoreList struct {
	AbstractDelegatingENotifyingList[*EStoreList]
}

func newUnResolvedEStoreList(delegate *EStoreList) *unResolvedEStoreList {
	l := &unResolvedEStoreList{}
	l.interfaces = l
	l.delegate = delegate
	l.isUnique = true
	return l
}

func (list *unResolvedEStoreList) DoGet(index int) any {
	return list.delegate.state.Load().get(list.delegate, index)
}

func (list *unResolvedEStoreList) IndexOf(elem any) int {
	return list.AbstractEList.IndexOf(elem)
}

func (list *unResolvedEStoreList) All() iter.Seq[any] {
	state := list.delegate.state.Load()
	if state.data != nil {
		return slices.Values(state.data)
	}
	if state.store != nil {
		return state.store.All(list.delegate.owner, list.delegate.feature)
	}
	return nil
}

// ToArray returns the elements of the list. The slice of a cache is returned: it must not be
// changed.
func (list *unResolvedEStoreList) ToArray() []any {
	state := list.delegate.state.Load()
	if state.data != nil {
		return slices.Clip(state.data)
	}
	if state.store != nil {
		return state.store.ToArray(list.delegate.owner, list.delegate.feature)
	}
	return nil
}

func (l *unResolvedEStoreList) GetUnResolvedList() EList {
	return l
}
