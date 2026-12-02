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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cycleModel is a dynamic class Node with a containment list `children` and its container
// reference `parent`
type cycleModel struct {
	factory  EFactory
	node     EClass
	children EReference
	parent   EReference
}

func newCycleModel() *cycleModel {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	eFactory := f.CreateEFactory()
	ePackage.SetEFactoryInstance(eFactory)
	node := f.CreateEClass()
	node.SetName("Node")
	ePackage.GetEClassifiers().Add(node)
	children := f.CreateEReference()
	children.SetName("children")
	children.SetContainment(true)
	children.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	children.SetEType(node)
	parent := f.CreateEReference()
	parent.SetName("parent")
	parent.SetEType(node)
	children.SetEOpposite(parent)
	parent.SetEOpposite(children)
	node.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{children, parent}))
	return &cycleModel{factory: eFactory, node: node, children: children, parent: parent}
}

func (m *cycleModel) new() EObject {
	return m.factory.Create(m.node)
}

func (m *cycleModel) add(parent, child EObject) {
	parent.EGet(m.children).(EList).Add(child)
}

// within runs f and fails the test if it does not return within 5 s: the walks below used to
// never end on a cycle
func within(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.FailNow(t, "no return after 5s")
	}
}

// a containment cycle built through the containment lists (which EMF does not refuse either):
// the walks up the containers end, as in EMF
func TestContainmentCycle_Walks(t *testing.T) {
	m := newCycleModel()
	a, b, other := m.new(), m.new(), m.new()
	m.add(a, b)
	m.add(b, a)
	require.Equal(t, b, a.EContainer())
	require.Equal(t, a, b.EContainer())

	within(t, func() {
		assert.Nil(t, a.EResource())
		assert.Nil(t, b.EResource())
		assert.True(t, IsAncestor(a, b))
		assert.True(t, IsAncestor(b, a))
		assert.False(t, IsAncestor(other, a))
		assert.PanicsWithValue(t, "there is a cycle in the containment hierarchy of the object", func() { GetRootContainer(a) })
	})
}

// an object contained in itself
func TestContainmentCycle_Self(t *testing.T) {
	m := newCycleModel()
	a, other := m.new(), m.new()
	m.add(a, a)
	require.Equal(t, a, a.EContainer())

	within(t, func() {
		assert.Nil(t, a.EResource())
		assert.False(t, IsAncestor(other, a))
		assert.PanicsWithValue(t, "there is a cycle in the containment hierarchy of the object", func() { GetRootContainer(a) })
	})
}

// an object leading to a cycle it is not part of: the walks end too
func TestContainmentCycle_LeadingTo(t *testing.T) {
	m := newCycleModel()
	a, b, c := m.new(), m.new(), m.new()
	m.add(a, b)
	m.add(b, a)
	m.add(a, c)

	within(t, func() {
		assert.Nil(t, c.EResource())
		assert.True(t, IsAncestor(a, c))
		assert.False(t, IsAncestor(m.new(), c))
	})
}

// a resource is found through the containers, as before
func TestContainmentCycle_ResourceThroughContainers(t *testing.T) {
	m := newCycleModel()
	r := NewEResourceImpl()
	a, b, c := m.new(), m.new(), m.new()
	r.GetContents().Add(a)
	m.add(a, b)
	m.add(b, c)
	assert.Equal(t, r, c.EResource())
	assert.Equal(t, a, GetRootContainer(c))
	assert.True(t, IsAncestor(a, c))
	assert.False(t, IsAncestor(c, a))
	assert.True(t, IsAncestor(nil, c))
	assert.False(t, IsAncestor(a, nil))
}

// setting the container reference to an object the object contains is refused, as EMF's
// container setting delegate does
func TestContainmentCycle_ContainerSetter(t *testing.T) {
	m := newCycleModel()
	a, b, c := m.new(), m.new(), m.new()
	m.add(a, b)
	m.add(b, c)

	assert.PanicsWithValue(t, "recursive containment not allowed: the new container is contained by the object", func() { a.ESet(m.parent, c) })
	assert.PanicsWithValue(t, "recursive containment not allowed: the new container is contained by the object", func() { a.ESet(m.parent, a) })
	assert.Nil(t, a.EContainer())
	assert.Equal(t, b, c.EContainer())

	// a legal move is still done
	d := m.new()
	c.ESet(m.parent, d)
	assert.Equal(t, d, c.EContainer())
	assert.True(t, d.EGet(m.children).(EList).Contains(c))
	assert.False(t, b.EGet(m.children).(EList).Contains(c))
}
