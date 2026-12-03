// *****************************************************************************
//
// This file is part of a MASA library or program.
// Refer to the included end-user license agreement for restrictions.
//
// Copyright (c) 2019 MASA Group
//
// *****************************************************************************

package ecore

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestEContentAdapter_SetTarget_EObject(t *testing.T) {
	adapter := NewEContentAdapter()
	// create a hierarchy of objects
	nb := rand.Intn(10) + 1
	mockObjects := []*MockEObject{}
	mockLists := []*MockEList{}
	children := []any{}
	for range nb {
		mockObject := NewMockEObject(t)
		mockAdapters := NewMockEList(t)
		mockLists = append(mockLists, mockAdapters)
		mockObjects = append(mockObjects, mockObject)
		children = append(children, mockObject)
	}
	mockChildren := NewImmutableEList(children)
	mockObject := NewMockEObject(t)

	// set adapter target -> this should recursively register adapter on all object children,
	// proxies included
	for i := range nb {
		mockObject := mockObjects[i]
		mockAdapters := mockLists[i]
		mockObject.EXPECT().EAdapters().Return(mockAdapters).Once()
		mockAdapters.EXPECT().Contains(adapter).Return(false).Once()
		mockAdapters.EXPECT().Add(adapter).Return(true).Once()
	}
	mockObject.EXPECT().EContents().Return(mockChildren).Once()
	adapter.SetTarget(mockObject)
	mock.AssertExpectationsForObjects(t, children...)
	mock.AssertExpectationsForObjects(t, mockObject)

	// unset adapter target -> this should recursively unregister adapter on all object children
	for i := range nb {
		mockObject := mockObjects[i]
		mockAdapters := mockLists[i]
		mockObject.EXPECT().EAdapters().Return(mockAdapters).Once()
		mockAdapters.EXPECT().Remove(adapter).Return(true).Once()
	}
	mockObject.EXPECT().EContents().Return(mockChildren).Once()
	adapter.UnSetTarget(mockObject)
	mock.AssertExpectationsForObjects(t, children...)
	mock.AssertExpectationsForObjects(t, mockObject)
}

func TestEContentAdapter_SetTarget_EObject_ResolveProxies(t *testing.T) {
	adapter := NewEContentAdapter()
	adapter.SetResolveProxies(true)
	// create a hierarchy of objects
	nb := rand.Intn(10) + 1
	mockObjects := []*MockEObject{}
	mockLists := []*MockEList{}
	children := []any{}
	for range nb {
		mockObject := NewMockEObject(t)
		mockAdapters := NewMockEList(t)
		mockLists = append(mockLists, mockAdapters)
		mockObjects = append(mockObjects, mockObject)
		children = append(children, mockObject)
	}
	mockChildren := NewImmutableEList(children)
	mockObject := NewMockEObject(t)

	// set adapter target -> this should recursively register adapter on all object children
	for i := range nb {
		mockObject := mockObjects[i]
		mockAdapters := mockLists[i]
		mockObject.EXPECT().EAdapters().Return(mockAdapters).Once()
		mockAdapters.EXPECT().Contains(adapter).Return(false).Once()
		mockAdapters.EXPECT().Add(adapter).Return(true).Once()
	}
	mockObject.EXPECT().EContents().Return(mockChildren).Once()
	adapter.SetTarget(mockObject)
	mock.AssertExpectationsForObjects(t, children...)
	mock.AssertExpectationsForObjects(t, mockObject)

	// unset adapter target -> this should recursively unregister adapter on all object children
	for i := range nb {
		mockObject := mockObjects[i]
		mockAdapters := mockLists[i]
		mockObject.EXPECT().EAdapters().Return(mockAdapters).Once()
		mockAdapters.EXPECT().Remove(adapter).Return(true).Once()
	}
	mockObject.EXPECT().EContents().Return(mockChildren).Once()
	adapter.UnSetTarget(mockObject)
	mock.AssertExpectationsForObjects(t, children...)
	mock.AssertExpectationsForObjects(t, mockObject)
}

func TestEContentAdapter_SetTarget_EResourceSet(t *testing.T) {
	adapter := NewEContentAdapter()
	mockResourceSet := NewMockEResourceSet(t)
	mockResource := NewMockEResource(t)
	mockResourceAdapters := NewMockEList(t)

	// Set target
	mockResourceSet.EXPECT().GetResources().Return(NewImmutableEList([]any{mockResource})).Once()
	mockResource.EXPECT().EAdapters().Return(mockResourceAdapters).Once()
	mockResourceAdapters.EXPECT().Contains(adapter).Return(false).Once()
	mockResourceAdapters.EXPECT().Add(adapter).Return(true).Once()
	adapter.SetTarget(mockResourceSet)
	mock.AssertExpectationsForObjects(t, mockResourceSet, mockResource, mockResourceAdapters)

	// UnSet target
	mockResourceSet.EXPECT().GetResources().Return(NewImmutableEList([]any{mockResource})).Once()
	mockResource.EXPECT().EAdapters().Return(mockResourceAdapters).Once()
	mockResourceAdapters.EXPECT().Remove(adapter).Return(true).Once()
	adapter.UnSetTarget(mockResourceSet)
	mock.AssertExpectationsForObjects(t, mockResourceSet, mockResource, mockResourceAdapters)
}

func TestEContentAdapter_SetTarget_EResource(t *testing.T) {
	adapter := NewEContentAdapter()
	mockResource := NewMockEResource(t)
	mockObject := NewMockEObject(t)
	mockObjectAdapters := NewMockEList(t)

	// Set target
	mockResource.EXPECT().GetContents().Return(NewImmutableEList([]any{mockObject})).Once()
	mockObject.EXPECT().EAdapters().Return(mockObjectAdapters).Once()
	mockObjectAdapters.EXPECT().Contains(adapter).Return(false).Once()
	mockObjectAdapters.EXPECT().Add(adapter).Return(true).Once()
	adapter.SetTarget(mockResource)
	mock.AssertExpectationsForObjects(t, mockResource, mockObject, mockObjectAdapters)

	// UnSet target
	mockResource.EXPECT().GetContents().Return(NewImmutableEList([]any{mockObject})).Once()
	mockObject.EXPECT().EAdapters().Return(mockObjectAdapters).Once()
	mockObjectAdapters.EXPECT().Remove(adapter).Return(true).Once()
	adapter.UnSetTarget(mockResource)
	mock.AssertExpectationsForObjects(t, mockResource, mockObject, mockObjectAdapters)
}

func TestEContentAdapterNotifyChanged(t *testing.T) {
	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObject(t)

	mockAttribute := NewMockEAttribute(t)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetFeature().Once().Return(mockAttribute)
	adapter.NotifyChanged(mockNotification)

	mockReference := NewMockEReference(t)
	mockReference.EXPECT().IsContainment().Once().Return(false)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	adapter.NotifyChanged(mockNotification)

	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockAttribute, mockReference)
}

func TestEContentAdapterNotifyChanged_Resolve(t *testing.T) {
	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockOldObject := NewMockEObject(t)
	mockOldAdapters := NewMockEList(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockOldObject.EXPECT().EAdapters().Once().Return(mockOldAdapters)
	mockOldAdapters.EXPECT().Contains(adapter).Once().Return(false)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(RESOLVE)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Once().Return(mockOldObject)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters)
}

func TestEContentAdapterNotifyChanged_Resolve_Contains(t *testing.T) {
	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObject(t)
	mockReference := NewMockEReference(t)
	mockOldObject := NewMockEObject(t)
	mockOldAdapters := NewMockEList(t)
	mockNewObject := NewMockEObject(t)
	mockNewAdapters := NewMockEList(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockOldObject.EXPECT().EAdapters().Twice().Return(mockOldAdapters)
	mockOldAdapters.EXPECT().Contains(adapter).Once().Return(true)
	mockOldAdapters.EXPECT().Remove(adapter).Once().Return(true)
	mockNewObject.EXPECT().EAdapters().Once().Return(mockNewAdapters)
	mockNewAdapters.EXPECT().Contains(adapter).Once().Return(false)
	mockNewAdapters.EXPECT().Add(adapter).Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(RESOLVE)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Once().Return(mockOldObject)
	mockNotification.EXPECT().GetNewValue().Once().Return(mockNewObject)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters, mockNewObject, mockNewAdapters)
}

func TestEContentAdapterNotifyChanged_UnSet(t *testing.T) {

	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockOldObject := NewMockEObjectInternal(t)
	mockOldAdapters := NewMockEList(t)
	mockNewObject := NewMockEObjectInternal(t)
	mockNewAdapters := NewMockEList(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockOldObject.EXPECT().EAdapters().Return(mockOldAdapters)
	mockOldObject.EXPECT().EInternalResource().Return(nil)
	mockOldAdapters.EXPECT().Remove(adapter).Once().Return(true)
	mockNewObject.EXPECT().EAdapters().Once().Return(mockNewAdapters)
	mockNewAdapters.EXPECT().Contains(adapter).Once().Return(false)
	mockNewAdapters.EXPECT().Add(adapter).Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(UNSET)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Once().Return(mockOldObject)
	mockNotification.EXPECT().GetNewValue().Once().Return(mockNewObject)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters, mockNewObject, mockNewAdapters)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(UNSET)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Once().Return(nil)
	mockNotification.EXPECT().GetNewValue().Once().Return(nil)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters, mockNewObject, mockNewAdapters)

}

func TestEContentAdapterNotifyChanged_Set(t *testing.T) {

	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockOldObject := NewMockEObjectInternal(t)
	mockOldAdapters := NewMockEList(t)
	mockNewObject := NewMockEObjectInternal(t)
	mockNewAdapters := NewMockEList(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockOldObject.EXPECT().EAdapters().Return(mockOldAdapters)
	mockOldObject.EXPECT().EInternalResource().Return(nil)
	mockOldAdapters.EXPECT().Remove(adapter).Once().Return(true)
	mockNewObject.EXPECT().EAdapters().Once().Return(mockNewAdapters)
	mockNewAdapters.EXPECT().Contains(adapter).Once().Return(false)
	mockNewAdapters.EXPECT().Add(adapter).Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(SET)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Once().Return(mockOldObject)
	mockNotification.EXPECT().GetNewValue().Once().Return(mockNewObject)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters, mockNewObject, mockNewAdapters)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(SET)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Once().Return(nil)
	mockNotification.EXPECT().GetNewValue().Once().Return(nil)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters, mockNewObject, mockNewAdapters)

}

func TestEContentAdapterNotifyChanged_Add(t *testing.T) {

	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockNewObject := NewMockEObjectInternal(t)
	mockNewAdapters := NewMockEList(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNewObject.EXPECT().EAdapters().Once().Return(mockNewAdapters)
	mockNewAdapters.EXPECT().Contains(adapter).Once().Return(false)
	mockNewAdapters.EXPECT().Add(adapter).Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(ADD)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetNewValue().Once().Return(mockNewObject)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockNewObject, mockNewAdapters)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(ADD)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetNewValue().Once().Return(nil)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockNewObject, mockNewAdapters)

}

func TestEContentAdapterNotifyChanged_AddMany(t *testing.T) {

	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	nb := rand.Intn(10) + 1
	mockChildren := []any{}
	for range nb {
		mockObject := NewMockEObject(t)
		mockAdapters := NewMockEList(t)

		mockObject.EXPECT().EAdapters().Return(mockAdapters)
		mockAdapters.EXPECT().Contains(adapter).Return(false)
		mockAdapters.EXPECT().Add(adapter).Return(true)
		mockChildren = append(mockChildren, mockObject)
	}
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(ADD_MANY)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetNewValue().Once().Return(mockChildren)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockChildren...)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(ADD_MANY)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetNewValue().Once().Return(nil)
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(ADD_MANY)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetNewValue().Once().Return(struct{}{})
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference)

	mockReference.EXPECT().IsContainment().Once().Return(true)
	mockNotification.EXPECT().GetNotifier().Once().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Once().Return(ADD_MANY)
	mockNotification.EXPECT().GetFeature().Once().Return(mockReference)
	mockNotification.EXPECT().GetNewValue().Once().Return([]any{struct{}{}, nil})
	adapter.NotifyChanged(mockNotification)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference)

}

func TestEContentAdapterNotifyChanged_Remove(t *testing.T) {

	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockOldObject := NewMockEObjectInternal(t)
	mockOldAdapters := NewMockEList(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)

	mockOldObject.EXPECT().EAdapters().Once().Return(mockOldAdapters)
	mockOldObject.EXPECT().EInternalResource().Return(nil)
	mockOldAdapters.EXPECT().Remove(adapter).Once().Return(true)

	mockNotification.EXPECT().GetNotifier().Return(mockObject)
	mockNotification.EXPECT().GetEventType().Return(REMOVE)
	mockNotification.EXPECT().GetFeature().Return(mockReference)
	mockNotification.EXPECT().GetOldValue().Return(mockOldObject)

	adapter.NotifyChanged(mockNotification)

	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference, mockOldObject, mockOldAdapters)
}

func TestEContentAdapterNotifyChanged_RemoveMany(t *testing.T) {
	adapter := NewEContentAdapter()
	mockNotification := NewMockENotification(t)
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)

	mockReference.EXPECT().IsContainment().Once().Return(true)

	nb := rand.Intn(10) + 1
	mockChildren := []any{}
	for range nb {
		mockObject := NewMockEObjectInternal(t)
		mockAdapters := NewMockEList(t)

		mockObject.EXPECT().EAdapters().Return(mockAdapters)
		mockObject.EXPECT().EInternalResource().Return(nil)
		mockAdapters.EXPECT().Remove(adapter).Return(true)
		mockChildren = append(mockChildren, mockObject)
	}

	mockNotification.EXPECT().GetNotifier().Twice().Return(mockObject)
	mockNotification.EXPECT().GetFeature().Twice().Return(mockReference)
	mockNotification.EXPECT().GetEventType().Once().Return(REMOVE_MANY)
	mockNotification.EXPECT().GetOldValue().Once().Return(mockChildren)

	adapter.NotifyChanged(mockNotification)

	mock.AssertExpectationsForObjects(t, mockChildren...)
	mock.AssertExpectationsForObjects(t, mockNotification, mockObject, mockReference)
}

func TestEContentAdapterIntegration(t *testing.T) {
	mockAdapter := NewMockEContentAdapter(t)

	rs := NewEResourceSetImpl()
	rs.EAdapters().Add(mockAdapter)

	// add a new resource to resource set & check that mockAdapter is called
	r := NewEResourceImpl()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == rs &&
			n.GetFeatureID() == RESOURCE_SET__RESOURCES &&
			n.GetNewValue() == r &&
			n.GetEventType() == ADD &&
			n.GetPosition() == 0
	})).Once()
	rs.GetResources().Add(r)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// add a new object to resource & check that mockAdapter is called
	o := newEObjectImpl()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == r &&
			n.GetFeatureID() == RESOURCE__IS_LOADED &&
			n.GetNewValue() == true &&
			n.GetOldValue() == false &&
			n.GetEventType() == SET &&
			n.GetPosition() == -1
	})).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == r &&
			n.GetFeatureID() == RESOURCE__CONTENTS &&
			n.GetNewValue() == o &&
			n.GetEventType() == ADD &&
			n.GetPosition() == 0
	})).Once()
	r.GetContents().Add(o)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// remove object from resource & check that mockAdpater is called
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == r &&
			n.GetFeatureID() == RESOURCE__IS_LOADED &&
			n.GetNewValue() == false &&
			n.GetOldValue() == true &&
			n.GetEventType() == SET &&
			n.GetPosition() == -1
	})).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == r &&
			n.GetFeatureID() == RESOURCE__CONTENTS &&
			n.GetOldValue() == o &&
			n.GetEventType() == REMOVE &&
			n.GetPosition() == 0
	})).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == o &&
			n.GetOldValue() == mockAdapter &&
			n.GetEventType() == REMOVING_ADAPTER &&
			n.GetPosition() == 0
	})).Once()
	r.GetContents().Remove(o)
	mock.AssertExpectationsForObjects(t, mockAdapter)

	// remove resource from resource set & check that mockAdapter is called & correctly removed
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == r &&
			n.GetFeatureID() == RESOURCE__RESOURCE_SET &&
			n.GetOldValue() == rs &&
			n.GetNewValue() == nil &&
			n.GetEventType() == SET &&
			n.GetPosition() == -1
	})).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == rs &&
			n.GetFeatureID() == RESOURCE_SET__RESOURCES &&
			n.GetOldValue() == r &&
			n.GetEventType() == REMOVE &&
			n.GetPosition() == 0
	})).Once()
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetNotifier() == r &&
			n.GetOldValue() == mockAdapter &&
			n.GetEventType() == REMOVING_ADAPTER &&
			n.GetPosition() == 0
	})).Once()
	rs.GetResources().Remove(r)
	mock.AssertExpectationsForObjects(t, mockAdapter)
}

// embeddedContentAdapter is a content adapter embedded in the struct that does the work, the way a
// useful content adapter is written: the adapter lists hold the outer pointer.
type embeddedContentAdapter struct {
	*EContentAdapter
}

func newEmbeddedContentAdapter() *embeddedContentAdapter {
	a := &embeddedContentAdapter{EContentAdapter: NewEContentAdapter()}
	a.SetInterfaces(a)
	return a
}

func newContentAdapterTestClass() (EClass, EReference) {
	node := GetFactory().CreateEClass()
	node.SetName("Node")
	kids := GetFactory().CreateEReference()
	kids.SetName("kids")
	kids.SetEType(node)
	kids.SetUpperBound(-1)
	kids.SetContainment(true)
	kids.SetResolveProxies(true)
	node.GetEStructuralFeatures().Add(kids)
	return node, kids
}

// A child removed from its container keeps a content adapter embedded in another struct while it is
// still directly in an adapted resource: the checks looked for the inner adapter in lists that hold
// the outer one (audit A05).
func TestEContentAdapter_Embedded_RemoveKeepsAdapterOfResource(t *testing.T) {
	node, kids := newContentAdapterTestClass()
	adapter := newEmbeddedContentAdapter()
	rs := NewEResourceSetImpl()
	r1 := rs.CreateResource(NewURI("r1.xml"))
	r2 := rs.CreateResource(NewURI("r2.xml"))
	rs.EAdapters().Add(adapter)

	root := NewDynamicEObjectImpl()
	root.SetEClass(node)
	child := NewDynamicEObjectImpl()
	child.SetEClass(node)
	r1.GetContents().Add(root)
	root.EGet(kids).(EList).Add(child)
	r2.GetContents().Add(child)
	require.Same(t, r2, child.EResource())
	require.True(t, child.EAdapters().Contains(adapter))

	root.EGet(kids).(EList).Remove(child)
	require.Same(t, r2, child.EResource())
	assert.True(t, child.EAdapters().Contains(adapter), "child still in the adapted resource r2")
}

// A child removed from a resource keeps an embedded content adapter while it is still in an adapted
// container (audit A05).
func TestEContentAdapter_Embedded_RemoveKeepsAdapterOfContainer(t *testing.T) {
	node, kids := newContentAdapterTestClass()
	adapter := newEmbeddedContentAdapter()
	rs := NewEResourceSetImpl()
	r1 := rs.CreateResource(NewURI("r1.xml"))
	r2 := rs.CreateResource(NewURI("r2.xml"))
	rs.EAdapters().Add(adapter)

	root := NewDynamicEObjectImpl()
	root.SetEClass(node)
	child := NewDynamicEObjectImpl()
	child.SetEClass(node)
	r1.GetContents().Add(root)
	root.EGet(kids).(EList).Add(child)
	r2.GetContents().Add(child)
	require.True(t, child.EAdapters().Contains(adapter))

	r2.GetContents().Remove(child)
	require.Same(t, root, child.EContainer())
	assert.True(t, child.EAdapters().Contains(adapter), "child still in the adapted container root")
}

// newContentAdapterProxyModel returns root, in a resource of a resource set, containing a proxy to real,
// the root of another resource of the set, which contains grand.
func newContentAdapterProxyModel(t *testing.T) (root, real, grand EObject, kids EReference) {
	node, kids := newContentAdapterTestClass()
	rs := NewEResourceSetImpl()
	ra := rs.CreateResource(NewURI("a.xml"))
	rb := rs.CreateResource(NewURI("b.xml"))
	newNode := func() *DynamicEObjectImpl {
		o := NewDynamicEObjectImpl()
		o.SetEClass(node)
		return o
	}
	r := newNode()
	g := newNode()
	r.EGet(kids).(EList).Add(g)
	rb.GetContents().Add(r)
	proxy := newNode()
	proxy.ESetProxyURI(NewURI("b.xml#/"))
	o := newNode()
	o.EGet(kids).(EList).Add(proxy)
	ra.GetContents().Add(o)
	require.True(t, o.EGetResolve(kids, false).(EList).Get(0).(EObject).EIsProxy())
	return o, r, g, kids
}

// A non resolving content adapter is added to the contained proxies, and moved to the object they
// resolve to, as EMF's setTarget(EObject) which adds it to each element of the basic iterator: the
// proxies were skipped, and the resolved objects never adapted (audit A06).
func TestEContentAdapter_NoResolve_ProxyResolvedLater(t *testing.T) {
	root, real, grand, kids := newContentAdapterProxyModel(t)
	adapter := NewEContentAdapter()
	root.EAdapters().Add(adapter)
	assert.True(t, root.EGetResolve(kids, false).(EList).Get(0).(EObject).EAdapters().Contains(adapter), "proxy adapted")

	require.Same(t, real, root.EGet(kids).(EList).Get(0))
	assert.True(t, real.EAdapters().Contains(adapter), "real adapted")
	assert.True(t, grand.EAdapters().Contains(adapter), "grand adapted")
}

// Removing a non resolving content adapter does not resolve the contained proxies, as EMF's
// unsetTarget(EObject) which iterates the basic iterator when resolve() is false (audit A06).
func TestEContentAdapter_NoResolve_UnSetTargetKeepsProxies(t *testing.T) {
	root, _, _, kids := newContentAdapterProxyModel(t)
	adapter := NewEContentAdapter()
	root.EAdapters().Add(adapter)
	root.EAdapters().Remove(adapter)
	proxy := root.EGetResolve(kids, false).(EList).Get(0).(EObject)
	assert.True(t, proxy.EIsProxy(), "the proxy is not resolved")
	assert.False(t, proxy.EAdapters().Contains(adapter))
}
