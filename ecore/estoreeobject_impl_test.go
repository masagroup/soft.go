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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

func TestEStoreEObjectImpl_GetAttribute_Transient(t *testing.T) {

	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	// first get
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().GetDefaultValue().Return(nil).Once()
	mockAttribute.EXPECT().IsTransient().Return(true).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Twice()
	assert.Nil(t, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
}

func TestEStoreEObjectImpl_GetAttribute_Caching(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	// first get
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Twice()
	mockStore.EXPECT().Get(o, mockAttribute, NO_INDEX).Return(2).Once()
	assert.Equal(t, 2, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)

	// second - test caching
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Once()
	assert.Equal(t, 2, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
}

func TestEStoreEObjectImpl_GetAttribute_NoCaching(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	for range 2 {
		mockAttribute.EXPECT().IsMany().Return(false).Once()
		mockAttribute.EXPECT().IsTransient().Return(false).Once()
		mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Twice()
		mockStore.EXPECT().Get(o, mockAttribute, NO_INDEX).Return(2).Once()
		assert.Equal(t, 2, o.EGetFromID(0, false))
		mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
	}
}

func TestEStoreEObjectImpl_SetAttribute_Transient(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	// set
	mockAttribute.EXPECT().IsTransient().Return(true).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(3)
	o.ESetFromID(0, 2)
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)

	// test get
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Once()
	assert.Equal(t, 2, o.EGetFromID(0, false))
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
}

func TestEStoreEObjectImpl_SetAttribute(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().IsTransient().Return(false).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(3)
	mockStore.EXPECT().Get(o, mockAttribute, NO_INDEX).Return(nil).Once()
	mockStore.EXPECT().Set(o, mockAttribute, NO_INDEX, 2, false).Return(nil).Once()
	o.ESetFromID(0, 2)
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
}

func TestEStoreEObjectImpl_SetAttribute_Caching(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().IsTransient().Return(false).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(3)
	mockStore.EXPECT().Get(o, mockAttribute, NO_INDEX).Return(nil).Once()
	mockStore.EXPECT().Set(o, mockAttribute, NO_INDEX, 2, false).Return(nil).Once()
	o.ESetFromID(0, 2)
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
}

func TestEStoreEObjectImpl_GetAttribute_Many_List(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	mockAttribute.EXPECT().IsUnique().Return(true).Once()
	mockAttribute.EXPECT().IsMany().Return(true).Once()
	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().GetEType().Return(nil).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Twice()
	mockStore.EXPECT().Size(o, mockAttribute).Return(0).Once()
	list := o.EGetFromID(0, true)
	require.NotNil(t, list)
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)

	eobjectlist, _ := list.(EObjectList)
	assert.NotNil(t, eobjectlist)
	enotifyinglist, _ := list.(ENotifyingList)
	assert.NotNil(t, enotifyinglist)
}

func TestEStoreEObjectImpl_GetAttribute_Many_Map(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)
	mockType := NewMockEClass(t)
	mockFeature := NewMockEStructuralFeature(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	mockAttribute.EXPECT().IsUnique().Return(true).Once()
	mockAttribute.EXPECT().IsMany().Return(true).Once()
	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().GetEType().Return(mockType).Twice()
	mockType.EXPECT().GetInstanceTypeName().Return("java.util.Map.Entry").Once()
	mockType.EXPECT().GetEStructuralFeatureFromName("key").Return(mockFeature).Once()
	mockType.EXPECT().GetEStructuralFeatureFromName("value").Return(mockFeature).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Twice()
	mockStore.EXPECT().Size(o, mockAttribute).Return(0).Once()
	m := o.EGetFromID(0, true)
	require.NotNil(t, m)
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore, mockFeature, mockType)

	emap, _ := m.(EMap)
	assert.NotNil(t, emap)
}

func TestEStoreEObjectImpl_UnSetAttribute_Transient(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockAttribute.EXPECT().IsTransient().Return(true).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(3)
	o.EUnsetFromID(0)

}

func TestEStoreEObjectImpl_UnSetAttribute(t *testing.T) {
	// create mocks
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	mockStore := NewMockEStore(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	// unset checks the feature is single-valued, the read of the old value too
	mockAttribute.EXPECT().IsMany().Return(false).Twice()
	mockAttribute.EXPECT().IsTransient().Return(false).Twice()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Times(3)
	mockStore.EXPECT().Get(o, mockAttribute, NO_INDEX).Return(2).Once()
	mockStore.EXPECT().UnSet(o, mockAttribute).Once()
	o.EUnsetFromID(0)
	mock.AssertExpectationsForObjects(t, mockClass, mockAttribute, mockStore)
}

func TestEStoreEObjectImpl_GetContainer(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockStore := NewMockEStore(t)
	mockObject := NewMockEObject(t)
	mockObjectClass := NewMockEClass(t)
	mockReference := NewMockEReference(t)
	mockOpposite := NewMockEReference(t)

	// create object
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)

	mockStore.EXPECT().GetContainer(o.AsEObject()).Return(mockObject, mockReference).Once()
	mockObject.EXPECT().EClass().Return(mockObjectClass).Once()
	mockObjectClass.EXPECT().GetFeatureID(mockReference).Return(1).Once()
	mockReference.EXPECT().GetEOpposite().Return(mockOpposite).Once()
	mockClass.EXPECT().GetFeatureID(mockOpposite).Return(1).Once()
	mockObject.EXPECT().EIsProxy().Return(false).Once()
	require.Equal(t, mockObject, o.EContainer())
	require.Equal(t, 1, o.EContainerFeatureID())
}

func TestEStoreEObjectImpl_IsSet_NoCache_NoStore(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Once()
	require.False(t, o.EIsSetFromID(0))
}

func TestEStoreEObjectImpl_IsSet_NoCache(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockStore := NewMockEStore(t)
	mockAttribute := NewMockEAttribute(t)
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(mockClass)
	o.SetEStore(mockStore)
	mockStore.EXPECT().IsSet(o, mockAttribute).Return(true).Once()
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute).Twice()
	mockAttribute.EXPECT().IsMany().Return(false).Maybe() // a set many feature is checked for emptiness
	require.True(t, o.EIsSetFromID(0))
}

func TestEStoreEObjectImpl_IsSet_WithCache(t *testing.T) {
	mockClass := NewMockEClass(t)
	mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	mockAttribute := NewMockEAttribute(t)
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(mockClass)
	mockClass.EXPECT().GetEStructuralFeature(0).Return(mockAttribute)
	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	o.ESetFromID(0, 2)
	mockAttribute.EXPECT().IsMany().Return(false).Maybe() // a set many feature is checked for emptiness
	// a cached value is set when it is not the default of the attribute
	mockAttribute.EXPECT().IsMany().Return(false).Maybe()
	mockAttribute.EXPECT().IsUnsettable().Return(false).Maybe()
	mockAttribute.EXPECT().GetDefaultValue().Return(nil).Maybe()
	require.True(t, o.EIsSetFromID(0))
}

type EStoreEObjectImplWithCacheTestSuite struct {
	suite.Suite
	mockClass   *MockEClass
	mockStore   *MockEStore
	mockFeature *MockEAttribute
	o           *EStoreEObjectImpl
}

func (suite *EStoreEObjectImplWithCacheTestSuite) SetupTest() {
	t := suite.T()
	suite.mockClass = NewMockEClass(t)
	suite.mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	suite.mockStore = NewMockEStore(t)
	suite.mockFeature = NewMockEAttribute(t)
	suite.o = NewEStoreEObjectImpl(true)
	suite.o.SetEClass(suite.mockClass)
	suite.mockFeature.EXPECT().IsUnique().Return(true).Once()
	suite.mockFeature.EXPECT().IsMany().Return(true).Once()
	suite.mockFeature.EXPECT().IsTransient().Return(false).Once()
	suite.mockFeature.EXPECT().GetEType().Return(nil).Once()
	suite.mockClass.EXPECT().GetEStructuralFeature(0).Return(suite.mockFeature).Twice()
	list := suite.o.EGetFromID(0, true)
	require.NotNil(t, list)
}

func (suite *EStoreEObjectImplWithCacheTestSuite) TestLockUnlock() {
	suite.o.Lock()
	defer suite.o.Unlock()
	require.Equal(suite.T(), suite.mockClass, suite.o.EClass())
}

func (suite *EStoreEObjectImplWithCacheTestSuite) TestSetStore() {
	t := suite.T()
	mockStore := NewMockEStore(t)
	require.Equal(t, nil, suite.o.GetEStore())
	suite.o.SetEStore(mockStore)
	require.Equal(t, mockStore, suite.o.GetEStore())

	// the single values not cached are read from the store it leaves
	mockAttribute := NewMockEAttribute(t)
	suite.mockClass.EXPECT().GetEStructuralFeature(0).Return(suite.mockFeature).Once()
	suite.mockFeature.EXPECT().IsTransient().Return(false).Once()
	suite.mockFeature.EXPECT().IsMany().Return(true).Once()
	suite.mockClass.EXPECT().GetEStructuralFeature(1).Return(mockAttribute).Once()
	mockAttribute.EXPECT().IsTransient().Return(false).Once()
	mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockStore.EXPECT().Get(suite.o, mockAttribute, NO_INDEX).Return(2).Once()
	suite.o.SetEStore(nil)
	require.Equal(t, nil, suite.o.GetEStore())
	assert.Equal(t, 2, suite.o.getCached(1))
}

func (suite *EStoreEObjectImplWithCacheTestSuite) TestSetCache() {
	t := suite.T()
	require.True(t, suite.o.IsCache())
	suite.o.SetCache(false)
	require.False(t, suite.o.IsCache())
	suite.o.SetCache(true)
	require.True(t, suite.o.IsCache())
}

func TestEStoreEObjectImplWithCache(t *testing.T) {
	suite.Run(t, &EStoreEObjectImplWithCacheTestSuite{})
}

type EStoreEObjectImplNoCacheTestSuite struct {
	suite.Suite
	mockClass       *MockEClass
	mockStore       *MockEStore
	mockFeatureList *MockEAttribute
	mockAttribute   *MockEAttribute
	o               *EStoreEObjectImpl
}

func (suite *EStoreEObjectImplNoCacheTestSuite) SetupTest() {
	t := suite.T()
	suite.mockClass = NewMockEClass(t)
	suite.mockClass.EXPECT().GetFeatureCount().Return(2).Maybe() // the slots of the cache
	suite.mockStore = NewMockEStore(t)
	suite.mockFeatureList = NewMockEAttribute(t)
	suite.mockAttribute = NewMockEAttribute(t)
	suite.o = NewEStoreEObjectImpl(false)
	suite.o.SetEClass(suite.mockClass)
	suite.mockFeatureList.EXPECT().IsUnique().Return(true).Once()
	suite.mockFeatureList.EXPECT().IsMany().Return(true).Once()
	suite.mockFeatureList.EXPECT().IsTransient().Return(false).Once()
	suite.mockFeatureList.EXPECT().GetEType().Return(nil).Once()
	suite.mockClass.EXPECT().GetEStructuralFeature(0).Return(suite.mockFeatureList).Twice()
	list := suite.o.EGetFromID(0, true)
	require.NotNil(t, list)
}

func (suite *EStoreEObjectImplNoCacheTestSuite) TestSetStore() {
	t := suite.T()
	mockStore := NewMockEStore(t)
	require.Equal(t, nil, suite.o.GetEStore())
	// the list is kept, the single values dropped
	suite.mockClass.EXPECT().GetEStructuralFeature(0).Return(suite.mockFeatureList).Once()
	suite.mockFeatureList.EXPECT().IsMany().Return(true).Once()
	suite.o.SetEStore(mockStore)
	require.Equal(t, mockStore, suite.o.GetEStore())

	suite.mockClass.EXPECT().GetEStructuralFeature(0).Return(suite.mockFeatureList).Once()
	suite.mockFeatureList.EXPECT().IsTransient().Return(false).Once()
	suite.mockFeatureList.EXPECT().IsMany().Return(true).Once()
	suite.mockClass.EXPECT().GetEStructuralFeature(1).Return(suite.mockAttribute).Once()
	suite.mockAttribute.EXPECT().IsTransient().Return(false).Once()
	suite.mockAttribute.EXPECT().IsMany().Return(false).Once()
	mockStore.EXPECT().Get(suite.o, suite.mockAttribute, NO_INDEX).Return(2).Once()
	// the list reads its elements from the store it leaves
	mockStore.EXPECT().ToArray(suite.o, suite.mockFeatureList).Return([]any{1}).Once()
	suite.o.SetEStore(nil)
	require.Equal(t, nil, suite.o.GetEStore())
}

func (suite *EStoreEObjectImplNoCacheTestSuite) TestSetCache() {
	t := suite.T()
	require.False(t, suite.o.IsCache())
	suite.o.SetCache(true)
	require.True(t, suite.o.IsCache())
	suite.o.SetCache(false)
	require.False(t, suite.o.IsCache())
}

func TestEStoreEObjectImplNoCache(t *testing.T) {
	suite.Run(t, &EStoreEObjectImplNoCacheTestSuite{})
}

// newTestEStoreEObject returns an EStoreEObjectImpl of hybridTestClass, caching or not.
func newTestEStoreEObject(cache bool) *EStoreEObjectImpl {
	o := NewEStoreEObjectImpl(cache)
	o.SetEClass(hybridTestClass())
	return o
}

// A list held across a change of the store or of the caching of its object stays the list of its
// feature: the object dropped it, and the next read made a second list, which did not see the
// changes made through the first one (audit E06).
func TestEStoreEObjectImpl_ListKeptByReconfigure(t *testing.T) {
	items := hybridTestClass().GetEStructuralFeature(hybridTestItems)

	t.Run("attach", func(t *testing.T) {
		o := newTestEStoreEObject(false)
		l := o.EGet(items).(EList)
		l.Add(1)
		// the object is encoded in its store, then attached to it
		store := newHybridTestStore()
		store.values[o] = map[EStructuralFeature]any{items: []any{1}}
		o.SetEStore(store)

		require.True(t, l == o.EGet(items), "the list held")
		l.Add(2)
		assert.Equal(t, []any{1, 2}, o.EGet(items).(EList).ToArray())
		assert.Equal(t, []any{1, 2}, store.ToArray(o, items))
	})

	for _, cache := range []bool{false, true} {
		t.Run(map[bool]string{false: "SetCache(true)", true: "SetCache(false)"}[cache], func(t *testing.T) {
			o := newTestEStoreEObject(cache)
			store := newHybridTestStore()
			o.SetEStore(store)
			l := o.EGet(items).(EList)
			l.Add(1)
			o.SetCache(!cache)

			require.True(t, l == o.EGet(items), "cache %v: the list held", !cache)
			l.Add(2)
			assert.Equal(t, []any{1, 2}, o.EGet(items).(EList).ToArray())
			assert.Equal(t, []any{1, 2}, store.ToArray(o, items))
		})
	}
}

// An object detached from its store keeps its values: its single values not cached, as those of
// an object caching never read, were lost, and its lists kept reading and writing the store
// (audit I08).
func TestEStoreEObjectImpl_DetachedKeepsItsValues(t *testing.T) {
	name := hybridTestClass().GetEStructuralFeature(hybridTestName)
	items := hybridTestClass().GetEStructuralFeature(hybridTestItems)
	for _, cache := range []bool{false, true} {
		store := newHybridTestStore()
		o := newTestEStoreEObject(cache)
		o.SetEStore(store)
		o.ESet(name, "a")
		// in the store only
		o.ClearCache()
		l := o.EGet(items).(EList)
		l.Add(1)

		o.SetEStore(nil)
		assert.Equal(t, "a", o.EGet(name), "cache %v", cache)
		assert.Equal(t, []any{1}, l.ToArray(), "cache %v", cache)
		l.Add(2)
		assert.Equal(t, []any{1, 2}, o.EGet(items).(EList).ToArray(), "cache %v", cache)
		assert.Equal(t, []any{1}, store.ToArray(o, items), "cache %v: the store is left", cache)
	}
}

// An object detached from its store keeps the lists it never read: they were created after the
// detach, empty and without store (audit E10).
func TestEStoreEObjectImpl_DetachedKeepsItsListsNeverRead(t *testing.T) {
	items := hybridTestClass().GetEStructuralFeature(hybridTestItems)
	for _, cache := range []bool{false, true} {
		store := newHybridTestStore()
		o := newTestEStoreEObject(cache)
		o.SetEStore(store)
		// in the store only, never read by the object
		store.Add(o, items, 0, 1)

		o.SetEStore(nil)
		l := o.EGet(items).(EList)
		assert.Equal(t, []any{1}, l.ToArray(), "cache %v", cache)
		l.Add(2)
		assert.Equal(t, []any{1, 2}, o.EGet(items).(EList).ToArray(), "cache %v", cache)
		assert.Equal(t, []any{1}, store.ToArray(o, items), "cache %v: the store is left", cache)
	}
}

func newPausingTestStore() *pausingTestStore {
	return &pausingTestStore{hybridTestStore: newHybridTestStore(), paused: make(chan struct{}), release: make(chan struct{})}
}

// a value read from the store before ClearCache is not cached after it: the reader cached the value
// it read before the clear, and every later read returned it (audit E02)
func TestEStoreEObject_ClearCacheDuringRead(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Named")
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)

	for _, test := range []struct {
		name      string
		newObject func(store EStore) EObjectInternal
	}{
		{"compact", func(store EStore) EObjectInternal { return newTestCompactEStoreEObject(store) }},
		{"store", func(store EStore) EObjectInternal {
			o := NewEStoreEObjectImpl(true)
			o.SetEStore(store)
			return o
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newPausingTestStore()
			o := test.newObject(store)
			o.(interface{ SetEClass(EClass) }).SetEClass(eClass)
			store.values[o] = map[EStructuralFeature]any{name: "v0"}

			read := make(chan any)
			go func() { read <- o.EGet(name) }()
			<-store.paused
			// the store changes, and the object is told so, while the reader has v0
			store.mu.Lock()
			store.values[o][name] = "v1"
			store.mu.Unlock()
			o.(interface{ ClearCache() }).ClearCache()
			close(store.release)
			<-read

			assert.Equal(t, "v1", o.EGet(name))
		})
	}
}

// a value read from the store before an unset, or a set to nil, of its feature is not cached after
// it: the reader cached the value the store no longer had, and every later read returned it
// (audit E04)
func TestEStoreEObject_UnsetDuringRead(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Named")
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(name)
	other := GetFactory().CreateEAttribute()
	other.SetName("other")
	other.SetEType(GetPackage().GetEString())
	eClass.GetEStructuralFeatures().Add(other)

	for _, object := range []struct {
		name      string
		newObject func(store EStore) EObjectInternal
	}{
		{"compact", func(store EStore) EObjectInternal { return newTestCompactEStoreEObject(store) }},
		{"store", func(store EStore) EObjectInternal {
			o := NewEStoreEObjectImpl(true)
			o.SetEStore(store)
			return o
		}},
	} {
		for _, write := range []struct {
			name  string
			write func(o EObject)
		}{
			{"unset", func(o EObject) { o.EUnset(name) }},
			{"set nil", func(o EObject) { o.ESet(name, nil) }},
		} {
			t.Run(object.name+"/"+write.name, func(t *testing.T) {
				store := newPausingTestStore()
				o := object.newObject(store)
				o.(interface{ SetEClass(EClass) }).SetEClass(eClass)
				store.values[o] = map[EStructuralFeature]any{name: "v0"}
				// a value cached before, kept by the write; its reads do not pause
				store.first.Store(true)
				o.ESet(other, "o0")
				store.first.Store(false)

				read := make(chan any)
				go func() { read <- o.EGet(name) }()
				<-store.paused
				// written while the reader has v0
				write.write(o)
				close(store.release)
				<-read

				// the default value, not v0
				assert.Equal(t, "", o.EGet(name))
				// the store of the test keeps a value set to nil as set
				assert.Equal(t, store.IsSet(o, name), o.EIsSet(name))
				assert.Equal(t, "o0", o.EGet(other))
			})
		}
	}
}

// transientTestClass is a class of a name, a transient attribute and a transient list.
var transientTestClass = sync.OnceValue(func() EClass {
	c := GetFactory().CreateEClass()
	c.SetName("TransientTest")
	name := GetFactory().CreateEAttribute()
	name.SetName("name")
	name.SetEType(GetPackage().GetEString())
	tr := GetFactory().CreateEAttribute()
	tr.SetName("tr")
	tr.SetEType(GetPackage().GetEString())
	tr.SetTransient(true)
	trs := GetFactory().CreateEAttribute()
	trs.SetName("trs")
	trs.SetEType(GetPackage().GetEString())
	trs.SetUpperBound(-1)
	trs.SetTransient(true)
	c.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{name, tr, trs}))
	return c
})

// The cache is the only place of the values of the transient features, and of all the values of an
// object without store: ClearCache, SetCache and SetEStore dropped them with the values read from
// the store (audit E07).
func TestEStoreEObject_TransientValuesKept(t *testing.T) {
	class := transientTestClass()
	name, tr, trs := class.GetEStructuralFeature(0), class.GetEStructuralFeature(1), class.GetEStructuralFeature(2)
	type object interface {
		EObjectInternal
		SetEClass(EClass)
		EDynamicSet(int, any)
		ClearCache()
	}
	newStoreObject := func(cache bool, store EStore) object {
		o := NewEStoreEObjectImpl(cache)
		o.SetEClass(class)
		if store != nil {
			o.SetEStore(store)
		}
		return o
	}
	for _, test := range []struct {
		name   string
		object func(store EStore) object
		change func(o object, store EStore)
	}{
		{"compact, ClearCache", func(store EStore) object { return newTestCompactEStoreEObject(store) }, func(o object, _ EStore) { o.ClearCache() }},
		{"cache, ClearCache", func(store EStore) object { return newStoreObject(true, store) }, func(o object, _ EStore) { o.ClearCache() }},
		{"no cache, ClearCache", func(store EStore) object { return newStoreObject(false, store) }, func(o object, _ EStore) { o.ClearCache() }},
		{"no cache, SetEStore", func(EStore) object { return newStoreObject(false, nil) }, func(o object, store EStore) { o.(*EStoreEObjectImpl).SetEStore(store) }},
		{"cache, SetEStore", func(EStore) object { return newStoreObject(true, nil) }, func(o object, store EStore) { o.(*EStoreEObjectImpl).SetEStore(store) }},
		{"SetCache(false)", func(store EStore) object { return newStoreObject(true, store) }, func(o object, _ EStore) { o.(*EStoreEObjectImpl).SetCache(false) }},
		{"SetCache(true)", func(store EStore) object { return newStoreObject(false, store) }, func(o object, _ EStore) { o.(*EStoreEObjectImpl).SetCache(true) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := newHybridTestStore()
			o := test.object(store)
			o.SetEClass(class)
			o.ESet(tr, "T")
			o.EDynamicSet(2, NewBasicEList([]any{"x"}))
			test.change(o, store)
			assert.Equal(t, "T", o.EGet(tr))
			if l, _ := o.EGet(trs).(EList); assert.NotNil(t, l) {
				assert.Equal(t, []any{"x"}, l.ToArray())
			}
			assert.Nil(t, store.values[o][tr], "a transient value is not in the store")
		})
	}

	t.Run("no store, ClearCache", func(t *testing.T) {
		for _, o := range []object{newTestCompactEStoreEObject(nil), newStoreObject(false, nil), newStoreObject(true, nil)} {
			o.SetEClass(class)
			o.ESet(name, "n")
			o.ClearCache()
			assert.Equal(t, "n", o.EGet(name), "%T: the cache is the only place of the values", o)
		}
	})
}

// A list created on a miss racing a change of the cache flag of the object is created again: the
// list kept has the cache flag of the object.
func TestEStoreEObjectImpl_MissRacingSetCache(t *testing.T) {
	m := newReadBenchModel()
	for range 50 {
		o := NewEStoreEObjectImpl(true)
		o.SetEClass(m.class)
		var group sync.WaitGroup
		for range 4 {
			group.Go(func() {
				o.EGet(m.refs)
			})
		}
		for i := range 20 {
			o.SetCache(i%2 == 0)
		}
		group.Wait()
		list := o.EGet(m.refs).(*EStoreList)
		assert.Equal(t, o.IsCache(), list.IsCache())
	}
}

// A value read from the store while the store of the object changes is not cached: the reader
// reads it again from the new store.
func TestEStoreEObjectImpl_MissRacingSetEStore(t *testing.T) {
	m := newReadBenchModel()
	attribute := m.attributes[0]
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(m.class)
	oldStore := NewMockEStore(t)
	newStore := NewMockEStore(t)
	o.SetEStore(oldStore)

	reading := make(chan struct{})
	release := make(chan struct{})
	oldStore.EXPECT().Get(o, attribute, NO_INDEX).RunAndReturn(func(EObject, EStructuralFeature, int) any {
		close(reading)
		<-release
		return "old"
	}).Once()
	newStore.EXPECT().Get(o, attribute, NO_INDEX).Return("new").Once()

	var value any
	var group sync.WaitGroup
	group.Go(func() {
		value = o.EGet(attribute)
	})
	<-reading
	o.SetEStore(newStore)
	close(release)
	group.Wait()
	assert.Equal(t, "new", value)
	assert.Equal(t, "new", o.EGet(attribute))
}

// The epoch of the cache: a value read with a configuration replaced meanwhile fails to be
// cached, and ClearCache advances the epoch: a value read before it fails to be cached too
// (audit E02).
func TestEStoreEObjectImpl_CacheEpoch(t *testing.T) {
	m := newReadBenchModel()
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(m.class)
	// ClearCache clears the values of an object with a store
	o.SetEStore(newHybridTestStore())
	epoch := o.epoch.Load()
	o.SetCache(false)
	_, cached := o.cacheIfAbsentAt(epoch, 1, "stale")
	assert.False(t, cached)
	assert.Nil(t, o.getCached(1))

	current := o.epoch.Load()
	assert.Equal(t, epoch+1, current)
	value, cached := o.cacheIfAbsentAt(current, 1, "fresh")
	assert.True(t, cached)
	assert.Equal(t, "fresh", value)
	o.ClearCache()
	assert.Nil(t, o.getCached(1))
	// no cache is kept for the new epoch: the object holds it
	assert.Nil(t, o.cache.Load())
	assert.Equal(t, current+1, o.epoch.Load())
	_, cached = o.cacheIfAbsentAt(current, 1, "stale")
	assert.False(t, cached)
	_, cached = o.cacheIfAbsentAt(current+1, 1, "again")
	assert.True(t, cached)
}

// a map of a store object read before the object is added to a store writes to the store: it was
// not bound, and its entries were lost (audit E03)
func TestEStoreEObject_MapBoundToStore(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Annotated")
	details := GetFactory().CreateEReference()
	details.SetName("details")
	details.SetEType(GetPackage().GetEStringToStringMapEntry())
	details.SetContainment(true)
	details.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(details)

	for _, cache := range []bool{true, false} {
		t.Run(map[bool]string{true: "cache", false: "no cache"}[cache], func(t *testing.T) {
			o := NewEStoreEObjectImpl(cache)
			o.SetEClass(eClass)
			// read before the object is in a store: the store gets the values of the object
			// before it is bound, as a database writes the object
			m := o.EGet(details).(EMap)

			store := newHybridTestStore()
			o.SetEStore(store)
			storeMap, _ := m.(*EStoreMap)
			require.NotNil(t, storeMap)
			assert.Same(t, store, storeMap.GetEStore())

			m.Put("after", "2")
			entries := store.ToArray(o, details)
			require.Len(t, entries, 1)
			assert.Equal(t, "after", entries[0].(EMapEntry).GetKey())
			assert.Equal(t, "2", m.GetValue("after"))
		})
	}
}

// reading a stored default value does not make it set
func TestEStoreEObjectImpl_ReadDoesNotSet(t *testing.T) {
	_, eClass, count, _ := newStoreObjectsModel()
	store := NewMockEStore(t)
	store.EXPECT().SetContainer(mock.Anything, mock.Anything, mock.Anything).Maybe()
	store.EXPECT().GetContainer(mock.Anything).Return(nil, nil).Maybe()
	store.EXPECT().Get(mock.Anything, count, NO_INDEX).Return(0).Maybe()
	store.EXPECT().IsSet(mock.Anything, count).Return(false).Maybe()
	o := NewEStoreEObjectImpl(true)
	o.SetEClass(eClass)
	o.SetEStore(store)
	assert.False(t, o.EIsSet(count))
	assert.Equal(t, 0, o.EGet(count))
	assert.False(t, o.EIsSet(count))
}

// a container read before the store is set is not written as nil in the store
func TestEStoreEObjectImpl_ContainerReadBeforeStore(t *testing.T) {
	_, eClass, _, _ := newStoreObjectsModel()
	o := NewEStoreEObjectImpl(false)
	o.SetEClass(eClass)
	assert.Nil(t, o.EInternalContainer())
	container := NewEStoreEObjectImpl(false)
	containment := GetFactory().CreateEReference()
	store := NewMockEStore(t)
	store.EXPECT().GetContainer(o).Return(container, containment).Once()
	o.SetEStore(store) // no SetContainer: the store keeps its container
	assert.Equal(t, container, o.EInternalContainer())
}

// defaultingTestStore is a hybridTestStore that returns the default value of a single feature not
// set, as the sqlite store does.
type defaultingTestStore struct {
	*hybridTestStore
}

func (s *defaultingTestStore) Get(object EObject, feature EStructuralFeature, index int) any {
	if value := s.hybridTestStore.Get(object, feature, index); value != nil || index != NO_INDEX {
		return value
	}
	return feature.GetDefaultValue()
}

// an unsettable feature of an object with a store is set when the store says so: its value read
// unset, the default value, was cached and counted as set (port of soft.ts audit C05)
func TestEStoreEObject_UnsettableIsSetByStore(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Unsettable")
	count := GetFactory().CreateEAttribute()
	count.SetName("count")
	count.SetEType(GetPackage().GetEInt())
	count.SetUnsettable(true)
	eClass.GetEStructuralFeatures().Add(count)

	for _, object := range []struct {
		name      string
		newObject func(store EStore) EObjectInternal
	}{
		{"compact", func(store EStore) EObjectInternal { return newTestCompactEStoreEObject(store) }},
		{"store/cache", func(store EStore) EObjectInternal {
			o := NewEStoreEObjectImpl(true)
			o.SetEStore(store)
			return o
		}},
		{"store/no cache", func(store EStore) EObjectInternal {
			o := NewEStoreEObjectImpl(false)
			o.SetEStore(store)
			return o
		}},
	} {
		t.Run(object.name, func(t *testing.T) {
			store := &defaultingTestStore{newHybridTestStore()}
			o := object.newObject(store)
			o.(interface{ SetEClass(EClass) }).SetEClass(eClass)

			// read unset
			assert.Equal(t, 0, o.EGet(count))
			assert.False(t, o.EIsSet(count))
			// set to its default value
			o.ESet(count, 0)
			assert.True(t, o.EIsSet(count))
			// unset
			o.EUnset(count)
			assert.False(t, o.EIsSet(count))
			assert.Equal(t, 0, o.EGet(count))
			assert.False(t, o.EIsSet(count))
		})
	}
}
