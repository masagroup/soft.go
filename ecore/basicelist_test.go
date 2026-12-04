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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBasicEListGet(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	assert.Equal(t, arr.Get(0), 3)
	assert.Equal(t, arr.Get(1), 5)
	assert.Equal(t, arr.Get(2), 7)
	assert.Panics(t, func() { arr.Get(3) })
}

func TestBasicSetInterafaces(t *testing.T) {
	arr := NewEmptyBasicEList()
	arr.SetInterfaces(arr)
	assert.Equal(t, arr, arr.interfaces)
}

func TestBasicEListSet(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	arr.Set(0, 4)
	arr.Set(1, 6)
	arr.Set(2, 8)
	assert.Equal(t, []any{4, 6, 8}, arr.ToArray())
	assert.Panics(t, func() { arr.Set(3, 1) })
}

func TestBasicEListSize(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	assert.Equal(t, arr.Size(), 3)
}

func TestBasicEListAddAll(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	arr2 := NewBasicEList([]any{2})
	assert.True(t, arr2.AddAll(arr))
	assert.Equal(t, []any{2, 3, 5, 7}, arr2.ToArray())
}

func TestBasicEListInsertPrepend(t *testing.T) {
	arr := NewBasicEList([]any{3})
	assert.True(t, arr.Insert(0, 2))
	assert.Equal(t, []any{2, 3}, arr.ToArray())
	assert.Panics(t, func() { arr.Insert(-1, 1) })
}

func TestBasicEListInsertAppend(t *testing.T) {
	arr := NewBasicEList([]any{3})
	assert.True(t, arr.Insert(1, 2))
	assert.Equal(t, []any{3, 2}, arr.ToArray())
	assert.Panics(t, func() { arr.Insert(3, 1) })
}

func TestBasicEListInsertMiddle(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	assert.True(t, arr.Insert(1, 2))
	assert.True(t, arr.Insert(2, 3))
	assert.Equal(t, []any{3, 2, 3, 5, 7}, arr.ToArray())
}

func TestBasicEListInsertAll(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	arr2 := NewBasicEList([]any{-3, -5, -7})
	arr2.InsertAll(1, arr)
	assert.Equal(t, []any{-3, 3, 5, 7, -5, -7}, arr2.ToArray())
	assert.Panics(t, func() { arr.InsertAll(-1, arr) })
	assert.Panics(t, func() { arr.InsertAll(6, arr) })
}

func TestBasicEListAddAllEmpty(t *testing.T) {
	// adding nothing does not change the list (audit B11)
	arr := NewBasicEList([]any{1})
	assert.False(t, arr.AddAll(NewEmptyImmutableEList()))
	assert.False(t, arr.InsertAll(0, NewEmptyImmutableEList()))
	assert.Equal(t, []any{1}, arr.ToArray())
}

func TestBasicEListInsertAllKeepsArgument(t *testing.T) {
	// the array of the argument is read only, even with spare capacity (audit B10)
	arr := []any{1, 2, 3, 4}
	dst := NewBasicEList([]any{"x", "y"})
	assert.True(t, dst.InsertAll(0, NewImmutableEList(arr[:2])))
	assert.Equal(t, []any{1, 2, "x", "y"}, dst.ToArray())
	assert.Equal(t, []any{1, 2, 3, 4}, arr)

	// the list inserted into itself
	self := NewBasicEList([]any{1, 2, 3})
	assert.True(t, self.InsertAll(1, self))
	assert.Equal(t, []any{1, 1, 2, 3, 2, 3}, self.ToArray())
}

func TestBasicEListRemoveAll(t *testing.T) {
	arr := NewBasicEList([]any{3, 5, 7})
	arr2 := NewBasicEList([]any{3, 5})
	assert.True(t, arr.RemoveAll(arr2))
	assert.Equal(t, []any{7}, arr.ToArray())
}

func TestBasicEListMoveObjectBefore(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.MoveObject(3, 4)
	assert.Equal(t, []any{2, 6, 8, 4, 10}, arr.ToArray())
}

func TestBasicEListMoveObjectAfter(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.MoveObject(4, 4)
	assert.Equal(t, []any{2, 6, 8, 10, 4}, arr.ToArray())
}

func TestBasicEListMoveObjectEnd(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.MoveObject(0, 4)
	assert.Equal(t, []any{4, 2, 6, 8, 10}, arr.ToArray())
}

func TestBasicEListMoveObjectSame(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.MoveObject(1, 4)
	assert.Equal(t, []any{2, 4, 6, 8, 10}, arr.ToArray())
}

func TestBasicEListMoveObjectInvalid(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	assert.Panics(t, func() { arr.MoveObject(1, 3) })
}

func TestBasicEListMoveObjectOutOfBounds(t *testing.T) {
	// within the capacity but past the end: the list is unchanged (audit B09)
	arr := NewBasicEList(make([]any, 0, 8))
	arr.AddAll(NewImmutableEList([]any{"a", "b", "c"}))
	assert.PanicsWithValue(t, "Index out of bounds: oldIndex=0 newIndex=5 size=3", func() { arr.MoveObject(5, "a") })
	assert.Panics(t, func() { arr.MoveObject(-1, "a") })
	assert.Equal(t, []any{"a", "b", "c"}, arr.ToArray())
}

func TestBasicEListMoveInvalid(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	assert.Panics(t, func() { arr.Move(1, 7) })
}

func TestBasicEListMoveBorders(t *testing.T) {
	arr := NewBasicEList([]any{2, 4})
	arr.Move(0, 1)
	assert.Equal(t, []any{4, 2}, arr.ToArray())
}

func TestBasicEListMoveBordersInverse(t *testing.T) {
	arr := NewBasicEList([]any{2, 4})
	arr.Move(1, 0)
	assert.Equal(t, []any{4, 2}, arr.ToArray())
}

func TestBasicEListMoveComplex(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.Move(0, 3)
	assert.Equal(t, []any{4, 6, 8, 2, 10}, arr.ToArray())
}

func TestBasicEListMoveComplexEnd(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.Move(0, 4)
	assert.Equal(t, []any{4, 6, 8, 10, 2}, arr.ToArray())
}

func TestBasicEListMoveComplexInverse(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.Move(3, 1)
	assert.Equal(t, []any{2, 8, 4, 6, 10}, arr.ToArray())
}

func TestBasicEListRemoveBegin(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6})
	assert.Equal(t, arr.Size(), 3)
	arr.Remove(2)
	assert.Equal(t, []any{4, 6}, arr.ToArray())
}

func TestBasicEListRemoveEnd(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6})
	assert.Equal(t, arr.Size(), 3)
	arr.Remove(6)
	assert.Equal(t, []any{2, 4}, arr.ToArray())
}

func TestBasicEListRemoveMiddle(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 6})
	assert.Equal(t, arr.Size(), 4)
	arr.Remove(4)
	arr.Remove(6)
	assert.Equal(t, []any{2, 6}, arr.ToArray())
}

func TestBasicEListRemoveInvalid(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	assert.False(t, arr.Remove(7))
}

func TestBasicEListRemoveAtInvalid(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	assert.Panics(t, func() { arr.RemoveAt(7) })
}

func TestBasicEListRemoveRangeInvalid(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	assert.Panics(t, func() { arr.RemoveRange(8, 3) })
	assert.Panics(t, func() { arr.RemoveRange(3, 8) })
	assert.Panics(t, func() { arr.RemoveRange(3, 2) })
}

func TestBasicEListRemoveRangeEmptyAtEnd(t *testing.T) {
	// [size, size) is a valid empty range (audit B11)
	arr := NewBasicEList([]any{2, 4})
	assert.NotPanics(t, func() { arr.RemoveRange(2, 2) })
	assert.Equal(t, []any{2, 4}, arr.ToArray())
	empty := NewBasicEList([]any{})
	assert.NotPanics(t, func() { empty.RemoveRange(0, 0) })
	assert.Panics(t, func() { arr.RemoveRange(3, 3) })
	assert.Panics(t, func() { arr.RemoveRange(-1, 0) })
}

func TestBasicEListRemoveRangeStart(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.RemoveRange(0, 2)
	assert.Equal(t, []any{6, 8, 10}, arr.ToArray())
}

func TestBasicEListRemoveRangeMiddle(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.RemoveRange(1, 3)
	assert.Equal(t, []any{2, 8, 10}, arr.ToArray())
}

func TestBasicEListRemoveRangeEnd(t *testing.T) {
	arr := NewBasicEList([]any{2, 4, 6, 8, 10})
	arr.RemoveRange(3, 5)
	assert.Equal(t, []any{2, 4, 6}, arr.ToArray())
}

func TestBasicEListRemoveRangeClearsTail(t *testing.T) {
	// the removed objects are no longer reachable from the backing array (audit B10)
	data := []any{2, 4, 6, 8, 10}
	arr := NewBasicEList(data)
	arr.RemoveRange(1, 3)
	assert.Equal(t, []any{2, 8, 10}, arr.ToArray())
	assert.Equal(t, []any{2, 8, 10, nil, nil}, data)
}

func TestBasicEListClear(t *testing.T) {
	arr := NewBasicEList([]any{3, 5})
	assert.Equal(t, arr.Size(), 2)
	arr.Clear()
	assert.True(t, arr.Empty())
}

func TestBasicEListEmptyTrue(t *testing.T) {
	arr := NewBasicEList([]any{3, 5})
	assert.False(t, arr.Empty())
}

func TestBasicEListEmptyFalse(t *testing.T) {
	arr := NewBasicEList([]any{})
	assert.True(t, arr.Empty())
}

func TestBasicEListContainsFalse(t *testing.T) {
	arr := NewBasicEList([]any{2})
	assert.False(t, arr.Contains(4))
}

func TestBasicEListContainsTrue(t *testing.T) {
	arr := NewBasicEList([]any{2})
	assert.True(t, arr.Contains(2))
}

func TestBasicEListIterate(t *testing.T) {
	arr := NewBasicEList([]any{0, 2, 4})
	i := 0
	for it := arr.Iterator(); it.HasNext(); {
		assert.Equal(t, it.Next(), i)
		i += 2
	}
	assert.Equal(t, 6, i)
}

func TestBasicEListAddAllUnique(t *testing.T) {
	arr := NewUniqueBasicEList([]any{3, 5, 7, 5})
	arr2 := NewUniqueBasicEList([]any{2, 7})
	arr2.AddAll(arr)
	assert.Equal(t, []any{2, 7, 3, 5}, arr2.ToArray())
	arr3 := NewBasicEList(nil)
	assert.False(t, arr2.AddAll(arr3))
}

func TestBasicEListAddUnique(t *testing.T) {
	arr := NewUniqueBasicEList([]any{})
	assert.True(t, arr.Add(2))
	assert.True(t, arr.Add(5))
	assert.False(t, arr.Add(2))
}

// AddUnique appends without the duplicate check Add makes on a unique list.
func TestBasicEListAddUniqueAfterAdd(t *testing.T) {
	l := NewUniqueBasicEList(nil)
	l.Add(1)
	assert.False(t, l.Add(1))
	l.AddUnique(2)
	assert.Equal(t, []any{1, 2}, l.ToArray())
}

func TestBasicEListInsertUnique(t *testing.T) {
	arr := NewUniqueBasicEList([]any{3, 5, 7})
	assert.Equal(t, arr.Insert(1, 2), true)
	assert.Equal(t, arr.Insert(2, 9), true)
	assert.Equal(t, arr.Insert(2, 3), false)
	assert.Equal(t, []any{3, 2, 9, 5, 7}, arr.ToArray())
}

func TestBasicEListInsertAllUnique(t *testing.T) {
	arr := NewUniqueBasicEList([]any{3, 5, -5, 7})
	arr2 := NewUniqueBasicEList([]any{-3, -5, -7})
	arr2.InsertAll(1, arr)
	assert.Equal(t, arr2.ToArray(), []any{-3, 3, 5, 7, -5, -7})

	arr3 := NewBasicEList(nil)
	assert.False(t, arr2.InsertAll(1, arr3))
}

func TestBasicEListSetUnique(t *testing.T) {
	arr := NewUniqueBasicEList([]any{3, 5, 7})
	// the same element at its own index
	arr.Set(1, 5)
	assert.Equal(t, []any{3, 5, 7}, arr.ToArray())
	if Checks {
		assert.PanicsWithValue(t, "element already in list", func() { arr.Set(0, 7) })
	} else {
		// not checked without the build tag ecore_check
		arr.Set(0, 7)
		assert.Equal(t, []any{7, 5, 7}, arr.ToArray())
	}
}

type didAddRecorder struct {
	BasicEList
	added []any
}

func (l *didAddRecorder) DidAdd(index int, element any) {
	l.added = append(l.added, element)
}

// the list inserted into itself reports the elements it inserted, where its callbacks read its
// shifted array (audit B10)
func TestBasicEList_InsertAllSelfDidAdd(t *testing.T) {
	l := &didAddRecorder{}
	l.data = slices.Grow([]any{"a", "b"}, 2)
	l.SetInterfaces(l)
	require.True(t, l.InsertAll(1, l))
	assert.Equal(t, []any{"a", "a", "b", "b"}, l.ToArray())
	assert.Equal(t, []any{"a", "b"}, l.added)
}

// a collection sharing the array of the list, which is not the list itself, reports the elements
// it inserted too (audit B10)
func TestBasicEList_InsertAllSharedArrayDidAdd(t *testing.T) {
	l := &didAddRecorder{}
	l.data = slices.Grow([]any{"a", "b"}, 2)
	l.SetInterfaces(l)
	require.True(t, l.InsertAll(1, NewImmutableEList(l.ToArray())))
	assert.Equal(t, []any{"a", "a", "b", "b"}, l.ToArray())
	assert.Equal(t, []any{"a", "b"}, l.added)
}
