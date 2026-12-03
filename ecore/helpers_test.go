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
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// dispatchTestAdapter records its name in calls at each SET, then runs onSet
type dispatchTestAdapter struct {
	AbstractEAdapter
	name  string
	calls *[]string
	onSet func()
}

func (a *dispatchTestAdapter) NotifyChanged(notification ENotification) {
	if notification.GetEventType() == SET {
		*a.calls = append(*a.calls, a.name)
		if a.onSet != nil {
			a.onSet()
		}
	}
}

// containsModel is a dynamic model: an Owner holds Items in a containment without opposite
// (items), in a containment with an opposite (children / parent), and refers to Items in a
// reference with a single valued opposite (followers / followed) and in a reference without
// opposite (refs). All the references resolve proxies, the default.
type containsModel struct {
	ownerClass EClass
	itemClass  EClass
	items      EReference
	children   EReference
	followers  EReference
	refs       EReference
}

func newContainsModel() *containsModel {
	factory := GetFactory()
	m := &containsModel{}
	ePackage := factory.CreateEPackage()
	ePackage.SetName("contains")
	ePackage.SetNsURI("http://contains")
	m.itemClass = factory.CreateEClass()
	m.itemClass.SetName("Item")
	m.ownerClass = factory.CreateEClass()
	m.ownerClass.SetName("Owner")
	newReference := func(eClass EClass, name string, eType EClass, many, containment bool) EReference {
		reference := factory.CreateEReference()
		reference.SetName(name)
		reference.SetEType(eType)
		reference.SetContainment(containment)
		if many {
			reference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(reference)
		return reference
	}
	m.items = newReference(m.ownerClass, "items", m.itemClass, true, true)
	m.children = newReference(m.ownerClass, "children", m.itemClass, true, true)
	parent := newReference(m.itemClass, "parent", m.ownerClass, false, false)
	m.children.SetEOpposite(parent)
	parent.SetEOpposite(m.children)
	m.followers = newReference(m.ownerClass, "followers", m.itemClass, true, false)
	followed := newReference(m.itemClass, "followed", m.ownerClass, false, false)
	m.followers.SetEOpposite(followed)
	followed.SetEOpposite(m.followers)
	m.refs = newReference(m.ownerClass, "refs", m.itemClass, true, false)
	ePackage.GetEClassifiers().AddAll(NewImmutableEList([]any{m.itemClass, m.ownerClass}))
	ePackage.SetEFactoryInstance(factory.CreateEFactory())
	return m
}

func (m *containsModel) newOwner() EObject {
	return m.ownerClass.GetEPackage().GetEFactoryInstance().Create(m.ownerClass)
}

func (m *containsModel) newItems(n int) []EObject {
	factory := m.itemClass.GetEPackage().GetEFactoryInstance()
	items := make([]EObject, n)
	for i := range items {
		items[i] = factory.Create(m.itemClass)
	}
	return items
}

// cycleModel is a dynamic class Node with a containment list `children` and its container
// reference `parent`
type cycleModel struct {
	factory  EFactory
	node     EClass
	children EReference
	parent   EReference
}

func (m *cycleModel) new() EObject {
	return m.factory.Create(m.node)
}

func (m *cycleModel) add(parent, child EObject) {
	parent.EGet(m.children).(EList).Add(child)
}

// a class with a many containment and a many reference resolving proxies
func newDynamicManyClasses() (eClass EClass, children EReference, refs EReference) {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	ePackage.SetNsURI("http://p")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass = f.CreateEClass()
	eClass.SetName("C")
	ePackage.GetEClassifiers().Add(eClass)
	children = f.CreateEReference()
	children.SetName("children")
	children.SetEType(eClass)
	children.SetContainment(true)
	children.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(children)
	refs = f.CreateEReference()
	refs.SetName("refs")
	refs.SetEType(eClass)
	refs.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(refs)
	return
}

type DynamicMetaModel struct {
	bookStoreEPackage EPackage
	bookStoreEFactory EFactory
	bookStoreEClass   EClass
	bookStoreOwner    EAttribute
	bookStoreLocation EAttribute
	bookStoreBooks    EReference
	bookEClass        EClass
	bookName          EAttribute
	bookISBN          EAttribute
}

func createDynamicMetaModel() *DynamicMetaModel {
	m := new(DynamicMetaModel)
	/*
	* Create EClass instance to model BookStore class
	 */
	m.bookStoreEClass = GetFactory().CreateEClass()

	/*
	 * Create EClass instance to model Book class
	 */
	m.bookEClass = GetFactory().CreateEClass()

	/*
	 * Instantiate EPackage and provide unique URI
	 * to identify this package
	 */
	m.bookStoreEFactory = GetFactory().CreateEFactory()

	m.bookStoreEPackage = GetFactory().CreateEPackage()
	m.bookStoreEPackage.SetName("BookStorePackage")
	m.bookStoreEPackage.SetNsPrefix("bookStore")
	m.bookStoreEPackage.SetNsURI("http:///com.ibm.dynamic.example.bookstore.ecore")
	m.bookStoreEPackage.SetEFactoryInstance(m.bookStoreEFactory)

	/*
	 * Create attributes for BookStore class as specified in the model
	 */
	m.bookStoreOwner = GetFactory().CreateEAttribute()
	m.bookStoreOwner.SetName("owner")
	m.bookStoreOwner.SetEType(GetPackage().GetEString())

	m.bookStoreLocation = GetFactory().CreateEAttribute()
	m.bookStoreLocation.SetName("location")
	m.bookStoreLocation.SetEType(GetPackage().GetEString())

	m.bookStoreBooks = GetFactory().CreateEReference()
	m.bookStoreBooks.SetName("books")
	m.bookStoreBooks.SetEType(m.bookEClass)
	m.bookStoreBooks.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	m.bookStoreBooks.SetContainment(true)

	/*
	 * Create attributes for Book class as defined in the model
	 */
	m.bookName = GetFactory().CreateEAttribute()
	m.bookName.SetName("name")
	m.bookName.SetEType(GetPackage().GetEString())

	m.bookISBN = GetFactory().CreateEAttribute()
	m.bookISBN.SetName("isbn")
	m.bookISBN.SetEType(GetPackage().GetEInt())

	/*
	 * Add owner, location and books attributes/references
	 * to BookStore class
	 */
	m.bookStoreEClass.GetEStructuralFeatures().Add(m.bookStoreOwner)
	m.bookStoreEClass.GetEStructuralFeatures().Add(m.bookStoreLocation)
	m.bookStoreEClass.GetEStructuralFeatures().Add(m.bookStoreBooks)

	/*
	 * Add name and isbn attributes to Book class
	 */
	m.bookEClass.GetEStructuralFeatures().Add(m.bookName)
	m.bookEClass.GetEStructuralFeatures().Add(m.bookISBN)

	/*
	 * Place BookStore and Book classes in bookStoreEPackage
	 */
	m.bookStoreEPackage.GetEClassifiers().Add(m.bookStoreEClass)
	m.bookStoreEPackage.GetEClassifiers().Add(m.bookEClass)

	return m
}

type DynamicModel struct {
	bookObject      EObject
	bookStoreObject EObject
}

func instanciateDynamicModel(mm *DynamicMetaModel) *DynamicModel {
	m := new(DynamicModel)

	bookFactoryInstance := mm.bookStoreEPackage.GetEFactoryInstance()
	/*
	 * Create dynamic instance of BookStoreEClass and BookEClass
	 */
	m.bookObject = bookFactoryInstance.Create(mm.bookEClass)
	m.bookStoreObject = bookFactoryInstance.Create(mm.bookStoreEClass)

	/*
	 * Set the values of bookStoreObject attributes
	 */
	m.bookStoreObject.ESet(mm.bookStoreOwner, "David Brown")
	m.bookStoreObject.ESet(mm.bookStoreLocation, "Street#12, Top Town, NY")
	allBooks := m.bookStoreObject.EGet(mm.bookStoreBooks).(EList)
	allBooks.Add(m.bookObject)

	/*
	 * Set the values of bookObject attributes
	 */
	m.bookObject.ESet(mm.bookName, "Harry Potter and the Deathly Hallows")
	m.bookObject.ESet(mm.bookISBN, 157221)
	return m
}

// eAllContentsBenchPackage is a package of a class Node with a many and a single containment of
// nodes, and a leaf class Leaf with an attribute only.
type eAllContentsBenchPackage struct {
	nodeClass EClass
	leafClass EClass
	children  EReference
	single    EReference
	leaves    EReference
}

func newEAllContentsBenchPackage() *eAllContentsBenchPackage {
	factory := GetFactory()
	ePackage := factory.CreateEPackage()
	ePackage.SetName("bench")
	ePackage.SetNsURI("http://bench/eallcontents")
	ePackage.SetNsPrefix("bench")

	leafClass := factory.CreateEClass()
	leafClass.SetName("Leaf")
	name := factory.CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	leafClass.GetEStructuralFeatures().Add(name)

	nodeClass := factory.CreateEClass()
	nodeClass.SetName("Node")
	newContainment := func(name string, eType EClass, many bool) EReference {
		reference := factory.CreateEReference()
		reference.SetName(name)
		reference.SetEType(eType)
		reference.SetContainment(true)
		if many {
			reference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		}
		nodeClass.GetEStructuralFeatures().Add(reference)
		return reference
	}
	children := newContainment("children", nodeClass, true)
	single := newContainment("single", nodeClass, false)
	leaves := newContainment("leaves", leafClass, true)

	ePackage.GetEClassifiers().AddAll(NewImmutableEList([]any{leafClass, nodeClass}))
	ePackage.SetEFactoryInstance(factory.CreateEFactory())
	return &eAllContentsBenchPackage{
		nodeClass: nodeClass,
		leafClass: leafClass,
		children:  children,
		single:    single,
		leaves:    leaves,
	}
}

// newTree returns a tree of nodes of the given depth: each node holds fanOut nodes, a single node
// every other level, and leaves leaves.
func (p *eAllContentsBenchPackage) newTree(depth, fanOut, leaves int) (EObject, int) {
	factory := p.nodeClass.GetEPackage().GetEFactoryInstance()
	count := 0
	var build func(level int) EObject
	build = func(level int) EObject {
		node := factory.Create(p.nodeClass)
		count++
		leafList := node.EGet(p.leaves).(EList)
		for range leaves {
			leafList.Add(factory.Create(p.leafClass))
			count++
		}
		if level < depth {
			children := node.EGet(p.children).(EList)
			for range fanOut {
				children.Add(build(level + 1))
			}
			if level%2 == 0 {
				node.ESet(p.single, build(level+1))
			}
		}
		return node
	}
	root := build(0)
	return root, count - 1
}

// newTreeResourceAllContentsIterator is the iterator GetAllContents was: a tree iterator of the
// roots of the resource and of the iterators of EContents.
func newTreeResourceAllContentsIterator(resource EResource) EIterator {
	return newTreeIterator(resource, false, func(o any) EIterator {
		if r, _ := o.(EResource); r != nil {
			return r.GetContents().Iterator()
		}
		return o.(EObject).EContents().Iterator()
	})
}

func collectIterator(it EIterator) []EObject {
	objects := []EObject{}
	for it.HasNext() {
		objects = append(objects, it.Next().(EObject))
	}
	return objects
}

// newMockEContentsObject returns a mock object of contents: its class has one many containment,
// whose values are contents.
func newMockEContentsObject(t *testing.T, contents ...any) *MockEObject {
	eReference := NewMockEReference(t)
	eReference.EXPECT().IsMany().Return(true).Maybe()
	eClass := NewMockEClass(t)
	eClass.EXPECT().GetEContainmentFeatures().Return(NewImmutableEList([]any{eReference})).Maybe()
	o := NewMockEObject(t)
	o.EXPECT().EClass().Return(eClass).Maybe()
	o.EXPECT().EIsSet(eReference).Return(len(contents) != 0).Maybe()
	o.EXPECT().EGetResolve(eReference, mock.Anything).Return(NewImmutableEList(contents)).Maybe()
	return o
}

// newAllContentsResource returns a resource of two trees and the objects GetAllContents iterates.
func newAllContentsResource(p *eAllContentsBenchPackage, depth, fanOut, leaves int) (EResource, []EObject) {
	resource := NewEResourceImpl()
	for range 2 {
		root, _ := p.newTree(depth, fanOut, leaves)
		resource.GetContents().Add(root)
	}
	return resource, collectIterator(newTreeResourceAllContentsIterator(resource))
}

type derivedReadsModel struct {
	super, class                 *EClassExt
	superAttribute, attribute    *EAttributeExt
	superContainment, crossRef   *EReferenceExt
	superOperation, subOperation *EOperationExt
}

// checkDerivedReads reports whether all the derived values of the class of m match the model.
func (m *derivedReadsModel) checkDerivedReads(t *testing.T) bool {
	c := m.class
	checks := []struct {
		name     string
		actual   []any
		expected []any
	}{
		{"all features", c.GetEAllStructuralFeatures().ToArray(), []any{m.superAttribute, m.superContainment, m.attribute, m.crossRef}},
		{"all attributes", c.GetEAllAttributes().ToArray(), []any{m.superAttribute, m.attribute}},
		{"attributes", c.GetEAttributes().ToArray(), []any{m.attribute}},
		{"all references", c.GetEAllReferences().ToArray(), []any{m.superContainment, m.crossRef}},
		{"references", c.GetEReferences().ToArray(), []any{m.crossRef}},
		{"all containments", c.GetEAllContainments().ToArray(), []any{m.superContainment}},
		{"all cross references", c.GetEAllCrossReferences().ToArray(), []any{m.crossRef}},
		{"containment features", c.GetEContainmentFeatures().ToArray(), []any{m.superContainment}},
		{"cross reference features", c.GetECrossReferenceFeatures().ToArray(), []any{m.crossRef}},
		{"all operations", c.GetEAllOperations().ToArray(), []any{m.superOperation, m.subOperation}},
		{"all super types", c.GetEAllSuperTypes().ToArray(), []any{m.super}},
	}
	for _, check := range checks {
		if !assert.Equal(t, check.expected, check.actual, check.name) {
			return false
		}
	}
	return assert.Equal(t, EAttribute(m.superAttribute), c.GetEIDAttribute()) &&
		assert.Equal(t, EStructuralFeature(m.crossRef), c.GetEStructuralFeatureFromName("crossRef")) &&
		assert.Equal(t, EOperation(m.subOperation), c.GetOverride(m.superOperation)) &&
		assert.Equal(t, 3, c.GetFeatureID(m.crossRef))
}

// unsetTestModel is a class C, with a single-valued attribute of each kind, a many-valued
// unsettable attribute, an unsettable reference, a containment and a bidirectional reference (to
// the friendOf of a class Child)
type unsetTestModel struct {
	c, child                                     EClass
	attribute, unsettableAttribute, intAttribute EAttribute
	// a date has no default value: it can be set to nil
	unsettableDate                EAttribute
	unsettableMany                EAttribute
	unsettableReference, contents EReference
	friends, friendOf             EReference
}

func newUnsetTestModel() *unsetTestModel {
	factory := GetFactory()
	m := &unsetTestModel{}
	m.c = factory.CreateEClass()
	m.c.SetName("C")
	m.child = factory.CreateEClass()
	m.child.SetName("Child")

	newAttribute := func(name string, eType EDataType) EAttribute {
		a := factory.CreateEAttribute()
		a.SetName(name)
		a.SetEType(eType)
		return a
	}
	m.attribute = newAttribute("attribute", GetPackage().GetEString())
	m.attribute.SetDefaultValueLiteral("default")
	m.unsettableAttribute = newAttribute("unsettableAttribute", GetPackage().GetEString())
	m.unsettableAttribute.SetDefaultValueLiteral("default")
	m.unsettableAttribute.SetUnsettable(true)
	m.intAttribute = newAttribute("intAttribute", GetPackage().GetEInt())
	m.unsettableDate = newAttribute("unsettableDate", GetPackage().GetEDate())
	m.unsettableDate.SetUnsettable(true)
	m.unsettableMany = newAttribute("unsettableMany", GetPackage().GetEString())
	m.unsettableMany.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	m.unsettableMany.SetUnsettable(true)

	newReference := func(name string, eType EClass, many bool) EReference {
		r := factory.CreateEReference()
		r.SetName(name)
		r.SetEType(eType)
		if many {
			r.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		}
		return r
	}
	m.unsettableReference = newReference("unsettableReference", m.child, false)
	m.unsettableReference.SetUnsettable(true)
	m.contents = newReference("contents", m.child, true)
	m.contents.SetContainment(true)
	m.friends = newReference("friends", m.child, true)
	m.friendOf = newReference("friendOf", m.c, true)
	m.friends.SetEOpposite(m.friendOf)
	m.friendOf.SetEOpposite(m.friends)

	m.c.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{
		m.attribute, m.unsettableAttribute, m.intAttribute, m.unsettableDate, m.unsettableMany,
		m.unsettableReference, m.contents, m.friends,
	}))
	m.child.GetEStructuralFeatures().Add(m.friendOf)
	return m
}

type idModel struct {
	pkg      EPackage
	item     EClass
	id       EAttribute
	resource EResource
}

func newIDModel(n int) *idModel {
	f := GetFactory()
	m := &idModel{pkg: f.CreateEPackage()}
	m.pkg.SetName("ids")
	m.pkg.SetNsPrefix("ids")
	m.pkg.SetNsURI("urn:ids")
	m.item = f.CreateEClass()
	m.item.SetName("Item")
	m.id = f.CreateEAttribute()
	m.id.SetName("id")
	m.id.SetEType(GetPackage().GetEString())
	m.id.SetID(true)
	m.item.GetEStructuralFeatures().Add(m.id)
	m.pkg.GetEClassifiers().Add(m.item)
	m.resource = NewEResourceImpl()
	for i := range n {
		m.add(fmt.Sprintf("id%d", i))
	}
	return m
}

func (m *idModel) add(id string) EObject {
	o := m.pkg.GetEFactoryInstance().Create(m.item)
	o.ESet(m.id, id)
	m.resource.GetContents().Add(o)
	return o
}

// crossReferencedModel is a dynamic model : a Root holds Nodes, a Node refers to a Node
type crossReferencedModel struct {
	ePackage  EPackage
	rootClass EClass
	nodeClass EClass
	nodes     EReference
	ref       EReference
}

func newCrossReferencedModel() *crossReferencedModel {
	m := &crossReferencedModel{}
	m.ePackage = GetFactory().CreateEPackage()
	m.ePackage.SetName("bench")
	m.ePackage.SetNsURI("http://bench")
	m.nodeClass = GetFactory().CreateEClass()
	m.nodeClass.SetName("Node")
	m.ref = GetFactory().CreateEReference()
	m.ref.SetName("ref")
	m.ref.SetEType(m.nodeClass)
	m.ref.SetResolveProxies(true)
	m.nodeClass.GetEStructuralFeatures().Add(m.ref)
	m.rootClass = GetFactory().CreateEClass()
	m.rootClass.SetName("Root")
	m.nodes = GetFactory().CreateEReference()
	m.nodes.SetName("nodes")
	m.nodes.SetEType(m.nodeClass)
	m.nodes.SetContainment(true)
	m.nodes.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	m.rootClass.GetEStructuralFeatures().Add(m.nodes)
	m.ePackage.GetEClassifiers().Add(m.rootClass)
	m.ePackage.GetEClassifiers().Add(m.nodeClass)
	return m
}

// newCrossReferencedResourceSet builds a resource set of nbResources resources, each
// holding a root of nbNodes nodes. Every node refers, through a proxy, to a node of
// another resource, so that resolving the set performs nbResources*nbNodes resource
// lookups by URI.
func (m *crossReferencedModel) newResourceSet(nbResources, nbNodes int) EResourceSet {
	rs := NewEResourceSetImpl()
	for i := range nbResources {
		resource := NewEResourceImpl()
		resource.SetURI(NewURI(fmt.Sprintf("memory://bench/doc%d.xml", i)))
		root := m.ePackage.GetEFactoryInstance().Create(m.rootClass)
		nodes := root.EGet(m.nodes).(EList)
		// cross references : node j of resource i refers to node j of resource (i+1)%n
		target := (i + 1) % nbResources
		for j := range nbNodes {
			node := m.ePackage.GetEFactoryInstance().Create(m.nodeClass)
			proxy := m.ePackage.GetEFactoryInstance().Create(m.nodeClass)
			proxy.(EObjectInternal).ESetProxyURI(NewURI(fmt.Sprintf("memory://bench/doc%d.xml#//@nodes.%d", target, j)))
			node.ESet(m.ref, proxy)
			nodes.Add(node)
		}
		resource.GetContents().Add(root)
		rs.GetResources().Add(resource)
	}
	return rs
}

// countProxies returns the number of unresolved references of the set
func (m *crossReferencedModel) countProxies(rs EResourceSet) int {
	count := 0
	for r := range rs.GetResources().All() {
		root := r.(EResource).GetContents().Get(0).(EObject)
		for n := range root.EGet(m.nodes).(EList).All() {
			if n.(EObject).EGetResolve(m.ref, false).(EObject).EIsProxy() {
				count++
			}
		}
	}
	return count
}

// pausingTestStore is a hybridTestStore whose first read of a single value pauses, once it has its
// value, until release is closed. The other reads do not wait.
type pausingTestStore struct {
	*hybridTestStore
	first   atomic.Bool
	paused  chan struct{}
	release chan struct{}
}

func (s *pausingTestStore) Get(object EObject, feature EStructuralFeature, index int) any {
	value := s.hybridTestStore.Get(object, feature, index)
	if s.first.CompareAndSwap(false, true) {
		close(s.paused)
		<-s.release
	}
	return value
}

// runWithin fails the test if f does not return within a second: it would wait for itself.
func runWithin(t *testing.T, f func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		require.Fail(t, "deadlock")
	}
}

// treeIterator is the iterator EAllContents and GetAllContents were: a tree iterator of the
// iterators of the children of each object. The tests and benchmarks of the walks compare them to
// it.
type treeIterator struct {
	object      any
	current     EIterator
	getChildren func(any) EIterator
	data        []EIterator
	root        bool
}

func newTreeIterator(object any, root bool, getChildren func(any) EIterator) *treeIterator {
	return &treeIterator{object: object, root: root, getChildren: getChildren}
}

func (it *treeIterator) HasNext() bool {
	if it.data == nil && !it.root {
		return it.hasAnyChildren()
	} else {
		return it.hasMoreChildren()
	}
}

func (it *treeIterator) hasAnyChildren() bool {
	current := it.getChildren(it.object)
	it.data = append(it.data, current)
	return current.HasNext()
}

func (it *treeIterator) hasMoreChildren() bool {
	return it.data == nil || len(it.data) != 0 && it.data[len(it.data)-1].HasNext()
}

func (it *treeIterator) Next() any {
	if it.data == nil {
		// Yield that mapping, create a stack, and add it to the stack.
		it.current = it.getChildren(it.object)
		it.data = append(it.data, it.current)
		if it.root {
			return it.object
		}
	}

	// Get the top iterator, retrieve it's result, and record it as the one to which
	// remove will be delegated.
	current := it.data[len(it.data)-1]
	result := current.Next()

	// If the result about to be returned has children...
	iterator := it.getChildren(result)
	if iterator.HasNext() {
		// Add iterator to the stack.
		it.current = iterator
		it.data = append(it.data, iterator)
	} else {
		//
		it.current = nil
		// While the current iterator has no next...
		for !current.HasNext() {
			// Pop it from the stack.
			it.data = it.data[:len(it.data)-1]

			// If the stack is empty, we're done.
			if len(it.data) == 0 {
				break
			}

			// Get the next one down and then test it for has next.
			current = it.data[len(it.data)-1]
		}
	}
	return result
}

func (it *treeIterator) Prune() {
	if it.current != nil {
		if len(it.data) > 0 && it.data[len(it.data)-1] == it.current {
			// Pop it from the stack.
			it.data = it.data[:len(it.data)-1]
			// then pop any iterators above it that have no next.
			for len(it.data) > 0 && !it.data[len(it.data)-1].HasNext() {
				it.data = it.data[:len(it.data)-1]
			}
		}
		// clear the current iterator to prevent further pruning until the next call to next.
		it.current = nil
	}
}

type featuresRegressionsModel struct {
	ePackage EPackage
	eClass   EClass
	eInt     EDataType
	items    EAttribute // many, not unsettable
}

func newFeaturesRegressionsModel() *featuresRegressionsModel {
	f := GetFactory()
	m := &featuresRegressionsModel{ePackage: f.CreateEPackage()}
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	m.eInt = f.CreateEDataType()
	m.eInt.SetName("Int")
	m.eInt.SetInstanceTypeName("int")
	m.ePackage.GetEClassifiers().Add(m.eInt)
	m.eClass = f.CreateEClass()
	m.eClass.SetName("C")
	m.ePackage.GetEClassifiers().Add(m.eClass)
	m.items = f.CreateEAttribute()
	m.items.SetName("items")
	m.items.SetEType(GetPackage().GetEString())
	m.items.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	m.eClass.GetEStructuralFeatures().Add(m.items)
	return m
}

// C extends A and B: the features of B have an ID in C (after the features of A) other than their
// ID in B. They are accessed, contained, and kept opposite with their ID in C.
type multipleInheritanceModel struct {
	ePackage EPackage
	eFactory EFactory
	a, b, c  EClass
	item     EClass
	fa, fb   EAttribute
	children EReference // B, many containment without opposite
	links    EReference // B, many, opposite of Item.owners
	owners   EReference // Item, many, opposite of B.links
	parts    EReference // B, many containment, opposite of Item.whole
	whole    EReference // Item, container, opposite of B.parts
	cLinksID int
	bLinksID int
}

func newMultipleInheritanceModel(t *testing.T) *multipleInheritanceModel {
	f := GetFactory()
	m := &multipleInheritanceModel{ePackage: f.CreateEPackage(), eFactory: f.CreateEFactory()}
	m.ePackage.SetEFactoryInstance(m.eFactory)
	newClass := func(name string) EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		m.ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newAttribute := func(eClass EClass, name string) EAttribute {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
		return eAttribute
	}
	newReference := func(eClass EClass, name string, eType EClass) EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.a, m.b, m.c, m.item = newClass("A"), newClass("B"), newClass("C"), newClass("Item")
	m.fa = newAttribute(m.a, "fa")
	m.fb = newAttribute(m.b, "fb")
	m.children = newReference(m.b, "children", m.item)
	m.children.SetContainment(true)
	m.links = newReference(m.b, "links", m.item)
	m.owners = newReference(m.item, "owners", m.b)
	m.links.SetEOpposite(m.owners)
	m.owners.SetEOpposite(m.links)
	m.parts = newReference(m.b, "parts", m.item)
	m.parts.SetContainment(true)
	m.whole = newReference(m.item, "whole", m.b)
	m.whole.SetUpperBound(1)
	m.parts.SetEOpposite(m.whole)
	m.whole.SetEOpposite(m.parts)
	m.c.GetESuperTypes().Add(m.a)
	m.c.GetESuperTypes().Add(m.b)
	m.bLinksID = m.b.GetFeatureID(m.links)
	m.cLinksID = m.c.GetFeatureID(m.links)
	require.NotEqual(t, m.bLinksID, m.cLinksID)
	return m
}

type readBenchModel struct {
	super      EClass
	class      EClass
	attributes []EAttribute
	refs       EReference
	contained  EReference
	operation  EOperation
}

func newReadBenchModel() *readBenchModel {
	m := &readBenchModel{}
	factory := GetFactory()
	m.super = factory.CreateEClass()
	m.super.SetName("Super")
	m.class = factory.CreateEClass()
	m.class.SetName("Class")
	m.class.GetESuperTypes().Add(m.super)
	for i := range 6 {
		attribute := factory.CreateEAttribute()
		attribute.SetName(fmt.Sprintf("attribute%d", i))
		attribute.SetEType(GetPackage().GetEString())
		m.attributes = append(m.attributes, attribute)
		if i%2 == 0 {
			m.super.GetEStructuralFeatures().Add(attribute)
		} else {
			m.class.GetEStructuralFeatures().Add(attribute)
		}
	}
	m.refs = factory.CreateEReference()
	m.refs.SetName("refs")
	m.refs.SetEType(m.class)
	m.refs.SetUpperBound(-1)
	m.refs.SetResolveProxies(true)
	m.class.GetEStructuralFeatures().Add(m.refs)
	m.contained = factory.CreateEReference()
	m.contained.SetName("contained")
	m.contained.SetEType(m.class)
	m.contained.SetUpperBound(-1)
	m.contained.SetContainment(true)
	m.super.GetEStructuralFeatures().Add(m.contained)
	m.operation = factory.CreateEOperation()
	m.operation.SetName("operation")
	m.super.GetEOperations().Add(m.operation)
	return m
}

func runSerialAndParallel(b *testing.B, op func()) {
	b.Run("serial", func(b *testing.B) {
		for b.Loop() {
			op()
		}
	})
	b.Run("parallel", func(b *testing.B) {
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				op()
			}
		})
	})
}

func benchmarkObjectEGet(b *testing.B, m *readBenchModel, o EObject) {
	for i, attribute := range m.attributes {
		o.ESet(attribute, fmt.Sprintf("value%d", i))
	}
	o.EGet(m.refs)
	var sink int
	runSerialAndParallel(b, func() {
		for _, attribute := range m.attributes {
			if o.EGet(attribute) != nil {
				sink++
			}
		}
		sink += o.EGet(m.refs).(EList).Size()
	})
	_ = sink
}

func newStoreObjectsModel() (EFactory, EClass, EAttribute, EAttribute) {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("C")
	ePackage.GetEClassifiers().Add(eClass)
	count := f.CreateEAttribute()
	count.SetName("count")
	count.SetEType(GetPackage().GetEInt())
	eClass.GetEStructuralFeatures().Add(count)
	names := f.CreateEAttribute()
	names.SetName("names")
	names.SetEType(GetPackage().GetEString())
	names.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	names.SetUnique(false)
	eClass.GetEStructuralFeatures().Add(names)
	return ePackage.GetEFactoryInstance(), eClass, count, names
}

func newTestPackage(name string, nsURI string, nsPrefix string) EPackage {
	ePackage := GetFactory().CreateEPackage()
	ePackage.SetName(name)
	ePackage.SetNsURI(nsURI)
	ePackage.SetNsPrefix(nsPrefix)
	return ePackage
}

func newTestClass(ePackage EPackage, name string) EClass {
	eClass := GetFactory().CreateEClass()
	eClass.SetName(name)
	ePackage.GetEClassifiers().Add(eClass)
	return eClass
}

func newTestAttribute(eClass EClass, name string, eType EDataType) EAttribute {
	eAttribute := GetFactory().CreateEAttribute()
	eAttribute.SetName(name)
	eAttribute.SetEType(eType)
	eClass.GetEStructuralFeatures().Add(eAttribute)
	return eAttribute
}

func newTestReference(eClass EClass, name string, eType EClass, many bool, containment bool, resolveProxies bool) EReference {
	eReference := GetFactory().CreateEReference()
	eReference.SetName(name)
	eReference.SetEType(eType)
	if many {
		eReference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	}
	eReference.SetContainment(containment)
	eReference.SetResolveProxies(resolveProxies)
	eClass.GetEStructuralFeatures().Add(eReference)
	return eReference
}

// newTestObject creates an object of the class named className in ePackage, with the attribute
// name set when it is not empty.
func newTestObject(ePackage EPackage, className string, name string) EObject {
	eClass := ePackage.GetEClassifier(className).(EClass)
	eObject := ePackage.GetEFactoryInstance().Create(eClass)
	if name != "" {
		eObject.ESet(eClass.GetEStructuralFeatureFromName("name"), name)
	}
	return eObject
}

// addTestValue adds value to the many-valued feature of eObject named featureName.
func addTestValue(eObject EObject, featureName string, value EObject) {
	eObject.EGet(eObject.EClass().GetEStructuralFeatureFromName(featureName)).(EList).Add(value)
}

// recordingTestAdapter records the notifications it receives
type recordingTestAdapter struct {
	AbstractEAdapter
	notifications []ENotification
}

func (a *recordingTestAdapter) NotifyChanged(notification ENotification) {
	a.notifications = append(a.notifications, notification)
}
