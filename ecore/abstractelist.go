package ecore

import (
	"iter"
	"reflect"
	"slices"
	"strconv"

	"github.com/ugurcsen/gods-generic/sets/linkedhashset"
)

type internalAbstractEList interface {
	EList

	DoGet(index int) any

	DoSet(index int, elem any) any

	DoAdd(elem any)

	DoAddAll(list Collection) bool

	DoInsert(index int, elem any)

	DoInsertAll(index int, list Collection) bool

	DoClear() []any

	DoMove(oldIndex, newIndex int) any

	DoRemove(index int) any

	DoRemoveRange(fromIndex, toIndex int) []any
}

type AbstractEList struct {
	interfaces any
	isUnique   bool
}

func (list *AbstractEList) SetInterfaces(interfaces any) {
	list.interfaces = interfaces
}

func (list *AbstractEList) asEList() EList {
	return list.interfaces.(EList)
}

func (list *AbstractEList) asInternal() internalAbstractEList {
	return list.interfaces.(internalAbstractEList)
}

// isUncomparable tells whether value is of a type == panics on, as []byte (EByteArray) or a map.
func isUncomparable(value any) bool {
	t := reflect.TypeOf(value)
	return t != nil && !t.Comparable()
}

// equalValues tells whether the values of a list a and b are equal: == when their type is
// comparable, reflect.DeepEqual otherwise, as deepEqual does.
func equalValues(a, b any) bool {
	if isUncomparable(a) {
		return reflect.DeepEqual(a, b)
	}
	return a == b
}

func (list *AbstractEList) getNonDuplicates(collection Collection) Collection {
	// initialize hashset with collection
	hashSet := linkedhashset.New[any]()
	for it := collection.Iterator(); it.HasNext(); {
		value := it.Next()
		if isUncomparable(value) {
			// values of an uncomparable type cannot be hashed: they are compared one to one
			values := append(hashSet.Values(), value)
			for it.HasNext() {
				values = append(values, it.Next())
			}
			return list.getNonDuplicatesByValue(values)
		}
		hashSet.Add(value)
	}
	// remove all elements in list
	collection = list.asEList()
	if hashSet.Size() >= collection.Size() {
		for it := collection.Iterator(); it.HasNext(); {
			hashSet.Remove(it.Next())
		}
	} else {
		// iterate a copy : removing from the set while iterating it skips elements
		for _, v := range hashSet.Values() {
			if collection.Contains(v) {
				hashSet.Remove(v)
			}
		}
	}
	array := make([]any, hashSet.Size())
	hashSet.Each(func(index int, value any) {
		array[index] = value
	})
	return NewImmutableEList(array)
}

// getNonDuplicatesByValue returns the values that are neither in the list nor before in values,
// compared with equalValues.
func (list *AbstractEList) getNonDuplicatesByValue(values []any) Collection {
	l := list.asEList()
	array := []any{}
	for _, value := range values {
		if !slices.ContainsFunc(array, func(v any) bool { return equalValues(v, value) }) && !l.Contains(value) {
			array = append(array, value)
		}
	}
	return NewImmutableEList(array)
}

func (list *AbstractEList) Add(elem any) bool {
	l := list.asInternal()
	if list.isUnique && l.Contains(elem) {
		return false
	}
	l.DoAdd(elem)
	return true
}

// AddUnique appends elem without the duplicate scan Add performs on a unique list, as EMF's
// addUnique does for a caller that knows elem is not there yet.
func (list *AbstractEList) AddUnique(elem any) {
	list.asInternal().DoAdd(elem)
}

func (list *AbstractEList) AddAll(collection Collection) bool {
	if list.isUnique {
		collection = list.getNonDuplicates(collection)
		if collection.Size() == 0 {
			return false
		}
	}
	// the list changed when the collection was not empty (audit B11)
	return list.asInternal().DoAddAll(collection)
}

func (list *AbstractEList) Insert(index int, elem any) bool {
	l := list.asInternal()
	if size := l.Size(); index < 0 || index > size {
		panic("Index out of bounds: index=" + strconv.Itoa(index) + " size=" + strconv.Itoa(size))
	}
	if list.isUnique && l.Contains(elem) {
		return false
	}
	l.DoInsert(index, elem)
	return true
}

func (list *AbstractEList) InsertAll(index int, collection Collection) bool {
	l := list.asInternal()
	if size := l.Size(); index < 0 || index > size {
		panic("Index out of bounds: index=" + strconv.Itoa(index) + " size=" + strconv.Itoa(size))
	}
	if list.isUnique {
		collection = list.getNonDuplicates(collection)
		if collection.Size() == 0 {
			return false
		}
	}
	// the list changed when the collection was not empty (audit B11)
	return l.DoInsertAll(index, collection)
}

func (list *AbstractEList) MoveObject(newIndex int, elem any) {
	l := list.asInternal()
	oldIndex := l.IndexOf(elem)
	if oldIndex == -1 {
		panic("Object not found")
	}
	// checked as Move: DoMove would change the list before failing (audit B09)
	if size := l.Size(); newIndex < 0 || newIndex >= size {
		panic("Index out of bounds: oldIndex=" + strconv.Itoa(oldIndex) + " newIndex=" + strconv.Itoa(newIndex) + " size=" + strconv.Itoa(size))
	}
	l.DoMove(oldIndex, newIndex)
}

// Swap move an element from oldIndex to newIndex
func (list *AbstractEList) Move(oldIndex, newIndex int) any {
	l := list.asInternal()
	if size := l.Size(); oldIndex < 0 || oldIndex >= size || newIndex < 0 || newIndex >= size {
		panic("Index out of bounds: oldIndex=" + strconv.Itoa(oldIndex) + " newIndex=" + strconv.Itoa(newIndex) + " size=" + strconv.Itoa(size))
	}
	return l.DoMove(oldIndex, newIndex)
}

// RemoveAt remove an element at a given position
func (list *AbstractEList) RemoveAt(index int) any {
	l := list.asInternal()
	if size := l.Size(); index < 0 || index >= size {
		panic("Index out of bounds: index=" + strconv.Itoa(index) + " size=" + strconv.Itoa(size))
	}
	return l.DoRemove(index)
}

// Remove an element in an array
func (list *AbstractEList) Remove(elem any) bool {
	l := list.asInternal()
	index := l.IndexOf(elem)
	if index == -1 {
		return false
	}
	l.DoRemove(index)
	return true
}

func (list *AbstractEList) RemoveRange(fromIndex int, toIndex int) {
	l := list.asInternal()
	size := l.Size()
	// [size, size) is a valid empty range (audit B11)
	if fromIndex < 0 || fromIndex > size {
		panic("Index out of bounds: fromIndex=" + strconv.Itoa(fromIndex) + " size=" + strconv.Itoa(size))
	}
	if toIndex < 0 || toIndex > size {
		panic("Index out of bounds: toIndex=" + strconv.Itoa(toIndex) + " size=" + strconv.Itoa(size))
	}
	if fromIndex > toIndex {
		panic("Indexes invalid: fromIndex=" + strconv.Itoa(fromIndex) + "must be less than toIndex=" + strconv.Itoa(toIndex))
	}
	l.DoRemoveRange(fromIndex, toIndex)
}

func (list *AbstractEList) RemoveAll(collection Collection) bool {
	modified := false
	l := list.asInternal()
	for i := l.Size() - 1; i >= 0; i-- {
		if collection.Contains(l.DoGet(i)) {
			l.RemoveAt(i)
			modified = true
		}
	}
	return modified
}

// Get an element of the array
func (list *AbstractEList) Get(index int) any {
	l := list.asInternal()
	if size := l.Size(); index < 0 || index >= size {
		panic("Index out of bounds: index=" + strconv.Itoa(index) + " size=" + strconv.Itoa(size))
	}
	return l.DoGet(index)
}

// Set an element of the array
func (list *AbstractEList) Set(index int, elem any) any {
	l := list.asInternal()
	if size := l.Size(); index < 0 || index >= size {
		panic("Index out of bounds: index=" + strconv.Itoa(index) + " size=" + strconv.Itoa(size))
	}
	// an O(n) check of a programming error: with the build tag ecore_check only (see Checks)
	if Checks && list.isUnique {
		currIndex := l.IndexOf(elem)
		if currIndex >= 0 && currIndex != index {
			panic("element already in list")
		}
	}
	return l.DoSet(index, elem)
}

func (list *AbstractEList) Clear() {
	list.asInternal().DoClear()
}

func (list *AbstractEList) Size() int {
	panic("not implemented")
}

func (list *AbstractEList) Empty() bool {
	return list.asEList().Size() == 0
}

// Contains return if an array contains or not an element
func (list *AbstractEList) Contains(elem any) bool {
	return list.asEList().IndexOf(elem) != -1
}

func (list *AbstractEList) IndexOf(elem any) int {
	i := 0
	if isUncomparable(elem) {
		for it := list.asEList().Iterator(); it.HasNext(); i++ {
			if reflect.DeepEqual(it.Next(), elem) {
				return i
			}
		}
		return -1
	}
	// == panics only on two values of the same uncomparable type
	for it := list.asEList().Iterator(); it.HasNext(); i++ {
		if value := it.Next(); value == elem {
			return i
		}
	}
	return -1
}

func (list *AbstractEList) Iterator() EIterator {
	return &listIterator{list: list.asEList()}
}

func (list *AbstractEList) All() iter.Seq[any] {
	return func(yield func(any) bool) {
		l := list.asEList()
		for i := 0; i < l.Size(); i++ {
			if !yield(l.Get(i)) {
				return
			}
		}
	}
}

func (list *AbstractEList) ToArray() []any {
	panic("not implemented")
}
