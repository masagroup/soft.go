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
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestEcoreUtilsConvertToString(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockDataType := NewMockEDataType(t)
	mockPackage := NewMockEPackage(t)
	mockFactory := NewMockEFactory(t)
	mockDataType.EXPECT().GetEPackage().Once().Return(mockPackage)
	mockPackage.EXPECT().GetEFactoryInstance().Once().Return(mockFactory)
	mockFactory.EXPECT().ConvertToString(mockDataType, mockObject).Once().Return("test")
	assert.Equal(t, "test", ConvertToString(mockDataType, mockObject))
	mock.AssertExpectationsForObjects(t, mockObject, mockDataType, mockPackage, mockFactory)
}

func TestEcoreUtilsCreateFromString(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockDataType := NewMockEDataType(t)
	mockPackage := NewMockEPackage(t)
	mockFactory := NewMockEFactory(t)
	mockDataType.EXPECT().GetEPackage().Once().Return(mockPackage)
	mockPackage.EXPECT().GetEFactoryInstance().Once().Return(mockFactory)
	mockFactory.EXPECT().CreateFromString(mockDataType, "test").Once().Return(mockObject)
	assert.Equal(t, mockObject, CreateFromString(mockDataType, "test"))
	mock.AssertExpectationsForObjects(t, mockObject, mockDataType, mockPackage, mockFactory)
}

func TestEcoreUtilsGetObjectID(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockAttribute := NewMockEAttribute(t)
	mockClass := NewMockEClass(t)
	mockDataType := NewMockEDataType(t)
	mockPackage := NewMockEPackage(t)
	mockFactory := NewMockEFactory(t)
	mockValue := NewMockEObject(t)

	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockClass.EXPECT().GetEIDAttribute().Return(nil).Once()
	assert.Equal(t, "", GetEObjectID(mockObject))
	mock.AssertExpectationsForObjects(t, mockObject, mockClass)

	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockObject.EXPECT().EIsSet(mockAttribute).Return(false).Once()
	mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute).Once()
	assert.Equal(t, "", GetEObjectID(mockObject))
	mock.AssertExpectationsForObjects(t, mockObject, mockClass)

	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockObject.EXPECT().EIsSet(mockAttribute).Return(true).Once()
	mockObject.EXPECT().EGet(mockAttribute).Return(mockValue).Once()
	mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEPackage().Once().Return(mockPackage)
	mockPackage.EXPECT().GetEFactoryInstance().Once().Return(mockFactory)
	mockFactory.EXPECT().ConvertToString(mockDataType, mockValue).Once().Return("test")
	assert.Equal(t, "test", GetEObjectID(mockObject))
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockDataType, mockPackage, mockFactory, mockValue)
}

func TestEcoreUtilsSetObjectID(t *testing.T) {
	mockObject := NewMockEObject(t)
	mockAttribute := NewMockEAttribute(t)
	mockClass := NewMockEClass(t)
	mockDataType := NewMockEDataType(t)
	mockPackage := NewMockEPackage(t)
	mockFactory := NewMockEFactory(t)
	mockValue := NewMockEObject(t)

	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockClass.EXPECT().GetEIDAttribute().Return(nil).Once()
	assert.Panics(t, func() { SetEObjectID(mockObject, "test") })
	mock.AssertExpectationsForObjects(t, mockObject, mockClass)

	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockObject.EXPECT().EUnset(mockAttribute).Once()
	mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute).Once()
	SetEObjectID(mockObject, "")
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockAttribute)

	mockObject.EXPECT().EClass().Return(mockClass).Once()
	mockObject.EXPECT().ESet(mockAttribute, mockValue).Once()
	mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute).Once()
	mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
	mockDataType.EXPECT().GetEPackage().Once().Return(mockPackage)
	mockPackage.EXPECT().GetEFactoryInstance().Once().Return(mockFactory)
	mockFactory.EXPECT().CreateFromString(mockDataType, "test").Once().Return(mockValue)
	SetEObjectID(mockObject, "test")
	mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockDataType, mockPackage, mockFactory, mockValue)
}

func TestEcoreUtilsCopyNil(t *testing.T) {
	assert.Nil(t, Copy(nil))
}

func TestEcoreUtilsEqualsNil(t *testing.T) {
	assert.True(t, Equals(nil, nil))
	assert.False(t, Equals(nil, NewMockEObject(t)))
	assert.False(t, Equals(NewMockEObject(t), nil))
}

func TestEcoreUtilsEqualsProxy(t *testing.T) {

	obj1 := NewMockEObjectInternal(t)
	obj2 := NewMockEObjectInternal(t)
	obj1.EXPECT().EIsProxy().Once().Return(true)
	obj1.EXPECT().EProxyURI().Once().Return(NewURI("test"))
	obj2.EXPECT().EProxyURI().Once().Return(NewURI("test"))
	assert.True(t, Equals(obj1, obj2))

	obj1.EXPECT().EIsProxy().Once().Return(true)
	obj1.EXPECT().EProxyURI().Once().Return(NewURI("test1"))
	obj2.EXPECT().EProxyURI().Once().Return(NewURI("test2"))
	assert.False(t, Equals(obj1, obj2))

	obj1.EXPECT().EIsProxy().Once().Return(true)
	obj1.EXPECT().EProxyURI().Once().Return(NewURI("test"))
	obj2.EXPECT().EProxyURI().Once().Return(nil)
	assert.False(t, Equals(obj1, obj2))

	obj1.EXPECT().EIsProxy().Once().Return(false)
	obj2.EXPECT().EIsProxy().Once().Return(true)
	assert.False(t, Equals(obj1, obj2))

	mock.AssertExpectationsForObjects(t, obj1, obj2)
}

func TestEcoreUtilsEqualsClass(t *testing.T) {
	obj1 := NewMockEObjectInternal(t)
	obj2 := NewMockEObjectInternal(t)
	obj1.EXPECT().EIsProxy().Once().Return(false)
	obj2.EXPECT().EIsProxy().Once().Return(false)
	obj1.EXPECT().EClass().Once().Return(NewMockEClass(t))
	obj2.EXPECT().EClass().Once().Return(NewMockEClass(t))
	assert.False(t, Equals(obj1, obj2))
	mock.AssertExpectationsForObjects(t, obj1, obj2)
}

func TestEcoreUtilsCopyAttribute(t *testing.T) {
	ecoreFactory := GetFactory()
	ecorePackage := GetPackage()

	// the meta model
	ePackage := ecoreFactory.CreateEPackage()
	eFactory := ecoreFactory.CreateEFactory()
	eClass := ecoreFactory.CreateEClass()
	ePackage.SetEFactoryInstance(eFactory)
	ePackage.GetEClassifiers().Add(eClass)
	eAttribute1 := ecoreFactory.CreateEAttribute()
	eAttribute1.SetName("attribute1")
	eAttribute1.SetEType(ecorePackage.GetEInt())
	eAttribute2 := ecoreFactory.CreateEAttribute()
	eAttribute2.SetName("attribute2")
	eAttribute2.SetEType(ecorePackage.GetEString())
	eClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute1, eAttribute2}))

	// the model
	eObject := eFactory.Create(eClass)
	eObject.ESet(eAttribute1, 2)
	eObject.ESet(eAttribute2, "test")

	eObjectCopy := Copy(eObject)
	assert.True(t, Equals(eObject, eObjectCopy))

	eObject.ESet(eAttribute2, "test2")
	assert.False(t, Equals(eObject, eObjectCopy))
}

func TestEcoreUtilsCopyAllAttribute(t *testing.T) {
	ecoreFactory := GetFactory()
	ecorePackage := GetPackage()

	// the meta model
	ePackage := ecoreFactory.CreateEPackage()
	eFactory := ecoreFactory.CreateEFactory()
	eClass := ecoreFactory.CreateEClass()
	ePackage.SetEFactoryInstance(eFactory)
	ePackage.GetEClassifiers().Add(eClass)
	eAttribute1 := ecoreFactory.CreateEAttribute()
	eAttribute1.SetName("attribute1")
	eAttribute1.SetEType(ecorePackage.GetEInt())
	eAttribute2 := ecoreFactory.CreateEAttribute()
	eAttribute2.SetName("attribute2")
	eAttribute2.SetEType(ecorePackage.GetEString())
	eClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute1, eAttribute2}))

	// the model
	eObject1 := eFactory.Create(eClass)
	eObject1.ESet(eAttribute1, 2)
	eObject1.ESet(eAttribute2, "test")

	eObject2 := eFactory.Create(eClass)
	eObject2.ESet(eAttribute1, 3)
	eObject2.ESet(eAttribute2, "test3")

	list := NewImmutableEList([]any{eObject1, eObject2})
	listCopy := CopyAll(list)
	assert.True(t, EqualsAll(list, listCopy))
}

func TestEcoreUtilsCopyContainment(t *testing.T) {
	ecoreFactory := GetFactory()
	ecorePackage := GetPackage()

	// the meta model
	ePackage := ecoreFactory.CreateEPackage()
	eFactory := ecoreFactory.CreateEFactory()
	eClass1 := ecoreFactory.CreateEClass()
	eClass2 := ecoreFactory.CreateEClass()
	ePackage.SetEFactoryInstance(eFactory)
	ePackage.GetEClassifiers().AddAll(NewImmutableEList([]any{eClass1, eClass2}))

	eAttribute1 := ecoreFactory.CreateEAttribute()
	eAttribute1.SetName("attribute1")
	eAttribute1.SetEType(ecorePackage.GetEInt())
	eAttribute2 := ecoreFactory.CreateEAttribute()
	eAttribute2.SetName("attribute2")
	eAttribute2.SetEType(ecorePackage.GetEString())
	eClass2.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute1, eAttribute2}))

	eReference1 := ecoreFactory.CreateEReference()
	eReference1.SetName("reference1")
	eReference1.SetContainment(true)
	eReference1.SetEType(eClass2)
	eClass1.GetEStructuralFeatures().Add(eReference1)

	// the model
	eObject1 := eFactory.Create(eClass1)
	eObject2 := eFactory.Create(eClass2)
	eObject2.ESet(eAttribute1, 2)
	eObject2.ESet(eAttribute2, "test")
	eObject1.ESet(eReference1, eObject2)

	eObject1Copy := Copy(eObject1)
	assert.True(t, Equals(eObject1, eObject1Copy))

	eObject2.ESet(eAttribute2, "test2")
	assert.False(t, Equals(eObject1, eObject1Copy))
}

func TestEcoreUtilsCopyReferences(t *testing.T) {
	ecoreFactory := GetFactory()
	ecorePackage := GetPackage()

	// the meta model
	ePackage := ecoreFactory.CreateEPackage()
	eFactory := ecoreFactory.CreateEFactory()
	eClass1 := ecoreFactory.CreateEClass()
	eClass2 := ecoreFactory.CreateEClass()
	ePackage.SetEFactoryInstance(eFactory)
	ePackage.GetEClassifiers().AddAll(NewImmutableEList([]any{eClass1, eClass2}))

	eAttribute1 := ecoreFactory.CreateEAttribute()
	eAttribute1.SetName("attribute1")
	eAttribute1.SetEType(ecorePackage.GetEInt())
	eAttribute2 := ecoreFactory.CreateEAttribute()
	eAttribute2.SetName("attribute2")
	eAttribute2.SetEType(ecorePackage.GetEString())
	eClass2.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute1, eAttribute2}))

	eReference1 := ecoreFactory.CreateEReference()
	eReference1.SetName("reference1")
	eReference1.SetContainment(true)
	eReference1.SetEType(eClass2)
	eReference2 := ecoreFactory.CreateEReference()
	eReference2.SetName("reference2")
	eReference2.SetContainment(false)
	eReference2.SetEType(eClass2)
	eClass1.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eReference1, eReference2}))

	// the model
	eObject1 := eFactory.Create(eClass1)
	eObject2 := eFactory.Create(eClass2)
	eObject2.ESet(eAttribute1, 2)
	eObject2.ESet(eAttribute2, "test")
	eObject1.ESet(eReference1, eObject2)
	eObject1.ESet(eReference2, eObject2)

	eObject1Copy := Copy(eObject1)
	assert.True(t, Equals(eObject1, eObject1Copy))

	eObject2.ESet(eAttribute2, "test2")
	assert.False(t, Equals(eObject1, eObject1Copy))
}

func TestEcoreUtilsCopyProxy(t *testing.T) {
	// the meta model
	ecoreFactory := GetFactory()

	// the meta model
	ePackage := ecoreFactory.CreateEPackage()
	eFactory := ecoreFactory.CreateEFactory()
	eClass := ecoreFactory.CreateEClass()
	ePackage.SetEFactoryInstance(eFactory)
	ePackage.GetEClassifiers().Add(eClass)

	// the model
	eObject := eFactory.Create(eClass)
	eObject.(EObjectInternal).ESetProxyURI(NewURI("testPath"))

	eObjectCopy := Copy(eObject)
	assert.True(t, Equals(eObject, eObjectCopy))
}

func TestEcoreUtilsCopyReal(t *testing.T) {
	eClass := GetPackage().GetEClass()
	eClassCopy := Copy(eClass)
	assert.True(t, Equals(eClass, eClassCopy))
}

func TestEcoreUtils_GetURI(t *testing.T) {
	mockURI, _ := ParseURI("test://file.t")
	mockEObject := NewMockEObjectInternal(t)
	mockEObject.EXPECT().EIsProxy().Return(true).Once()
	mockEObject.EXPECT().EProxyURI().Return(mockURI).Once()
	assert.Equal(t, mockURI, GetURI(mockEObject))
}

func TestEcoreUtils_Remove(t *testing.T) {
	mockObject := NewMockEObjectInternal(t)
	mockReference := NewMockEReference(t)
	mockContainer := NewMockEObject(t)

	// resource - container - feature single
	mockObject.EXPECT().EInternalContainer().Return(mockContainer).Once()
	mockObject.EXPECT().EContainmentFeature().Return(mockReference).Once()
	mockReference.EXPECT().IsMany().Return(false).Once()
	mockContainer.EXPECT().EUnset(mockReference).Once()
	mockObject.EXPECT().EInternalResource().Return(nil).Once()
	Remove(mockObject)
	mock.AssertExpectationsForObjects(t, mockObject, mockReference, mockContainer)

	// resource - container - feature many
	mockList := NewMockEList(t)
	mockObject.EXPECT().EInternalContainer().Return(mockContainer).Once()
	mockObject.EXPECT().EContainmentFeature().Return(mockReference).Once()
	mockReference.EXPECT().IsMany().Return(true).Once()
	mockContainer.EXPECT().EGet(mockReference).Return(mockList).Once()
	mockList.EXPECT().Remove(mockObject).Return(true).Once()
	mockObject.EXPECT().EInternalResource().Return(nil).Once()
	Remove(mockObject)
	mock.AssertExpectationsForObjects(t, mockObject, mockReference, mockContainer)

	// resource - no container
	mockResource := NewMockEResource(t)
	mockObject.EXPECT().EInternalContainer().Return(nil).Once()
	mockObject.EXPECT().EInternalResource().Return(mockResource).Once()
	mockResource.EXPECT().GetContents().Return(mockList).Once()
	mockList.EXPECT().Remove(mockObject).Return(true).Once()
	Remove(mockObject)
	mock.AssertExpectationsForObjects(t, mockObject, mockReference, mockContainer, mockResource)
}

func TestEcoreUtils_GetAncestor(t *testing.T) {

	mockObject0 := NewMockEObject(t)
	mockObject1 := NewMockEObject(t)
	mockObject2 := NewMockEObject(t)
	mockClass := NewMockEClass(t)
	mockOtherClass := NewMockEClass(t)

	mockObject0.EXPECT().EClass().Return(mockOtherClass).Once()
	mockObject0.EXPECT().EContainer().Return(mockObject1).Once()
	mockObject1.EXPECT().EClass().Return(mockOtherClass).Once()
	mockObject1.EXPECT().EContainer().Return(mockObject2).Once()
	mockObject2.EXPECT().EClass().Return(mockClass).Once()
	assert.Equal(t, mockObject2, GetAncestor(mockObject0, mockClass))
	mock.AssertExpectationsForObjects(t, mockObject0, mockObject1, mockObject2, mockClass, mockOtherClass)

	mockObject0.EXPECT().EClass().Return(mockOtherClass).Once()
	mockObject0.EXPECT().EContainer().Return(mockObject1).Once()
	mockObject1.EXPECT().EClass().Return(mockOtherClass).Once()
	mockObject1.EXPECT().EContainer().Return(mockObject2).Once()
	mockObject2.EXPECT().EClass().Return(mockOtherClass).Once()
	mockObject2.EXPECT().EContainer().Return(nil).Once()
	assert.Equal(t, nil, GetAncestor(mockObject0, mockClass))
	mock.AssertExpectationsForObjects(t, mockObject0, mockObject1, mockObject2, mockClass, mockOtherClass)

	assert.Equal(t, nil, GetAncestor(nil, mockClass))
	mock.AssertExpectationsForObjects(t, mockClass)

	mockObject0.EXPECT().EClass().Return(mockClass).Once()
	assert.Equal(t, mockObject0, GetAncestor(mockObject0, mockClass))
	mock.AssertExpectationsForObjects(t, mockObject0, mockClass)
}

func TestEcoreUtils_IsAncestor(t *testing.T) {

	mockObject0 := NewMockEObject(t)
	mockObject1 := NewMockEObject(t)
	mockObject2 := NewMockEObject(t)

	assert.True(t, IsAncestor(nil, nil))

	mockObject0.EXPECT().EContainer().Return(mockObject1).Once()
	mockObject1.EXPECT().EContainer().Return(mockObject2).Once()
	assert.True(t, IsAncestor(mockObject2, mockObject0))
	mock.AssertExpectationsForObjects(t, mockObject0, mockObject1, mockObject2)

	mockObject0.EXPECT().EContainer().Return(mockObject1).Once()
	mockObject1.EXPECT().EContainer().Return(nil).Once()
	assert.False(t, IsAncestor(mockObject2, mockObject0))
	mock.AssertExpectationsForObjects(t, mockObject0, mockObject1, mockObject2)
}

func TestEcoreUtils_Delete(t *testing.T) {
	// load package
	ePackage := newDeletePackage()
	assert.NotNil(t, ePackage)

	// load resource
	eResource := newDeleteResource(ePackage)
	require.NotNil(t, eResource)
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	root := eResource.GetContents().Get(0).(EObject)
	classRoot := ePackage.GetEClassifier("Root").(EClass)

	refA := classRoot.GetEStructuralFeatureFromName("a")
	listA, _ := root.EGet(refA).(EList)
	require.NotNil(t, listA)
	a1, _ := listA.Get(0).(EObject)
	require.NotNil(t, a1)

	refO := classRoot.GetEStructuralFeatureFromName("o")
	listO, _ := root.EGet(refO).(EList)
	require.NotNil(t, listO)
	o1, _ := listO.Get(0).(EObject)
	require.NotNil(t, o1)

	// check that a1 is referenced by o1
	classO, _ := ePackage.GetEClassifier("O").(EClass)
	require.NotNil(t, classO)
	classO_A := classO.GetEStructuralFeatureFromName("a")
	require.NotNil(t, classO_A)
	classO_Name := classO.GetEStructuralFeatureFromName("name")
	require.NotNil(t, classO_Name)
	o1_aList := o1.EGet(classO_A).(EList)
	require.Equal(t, 2, o1_aList.Size())

	// delete a1
	Delete(a1)

	// check that a1 is not referenced anymore
	require.Equal(t, 1, o1_aList.Size())

	// C
	classC, _ := ePackage.GetEClassifier("C").(EClass)
	require.NotNil(t, classO)
	classC_M := classC.GetEStructuralFeatureFromName("m")
	require.NotNil(t, classC_M)
	classC_Name := classC.GetEStructuralFeatureFromName("name")
	require.NotNil(t, classC_Name)

	refC := classRoot.GetEStructuralFeatureFromName("c")
	listC, _ := root.EGet(refC).(EList)
	require.NotNil(t, listC)
	require.Equal(t, 3, listC.Size())

	// retrieve c1 & c2 & check origin values
	c1, _ := listC.Get(0).(EObject)
	require.NotNil(t, c1)
	require.Equal(t, "c1", c1.EGet(classC_Name))
	require.Equal(t, nil, c1.EGet(classC_M))

	c2, _ := listC.Get(1).(EObject)
	require.NotNil(t, c2)
	require.Equal(t, c1, c2.EGet(classC_M))

	// delete c1
	Delete(c1)

	// check c2 ref no more c1
	require.Equal(t, nil, c2.EGet(classC_M))
}

func TestEcoreUtils_DeleteRecursive(t *testing.T) {
	// load package
	ePackage := newDeletePackage()
	assert.NotNil(t, ePackage)

	// load resource
	eResource := newDeleteResource(ePackage)
	require.NotNil(t, eResource)
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	root := eResource.GetContents().Get(0).(EObject)
	classRoot := ePackage.GetEClassifier("Root").(EClass)

	refA := classRoot.GetEStructuralFeatureFromName("a")
	listA, _ := root.EGet(refA).(EList)
	require.NotNil(t, listA)
	a1, _ := listA.Get(0).(EObject)
	require.NotNil(t, a1)

	refB := classRoot.GetEStructuralFeatureFromName("b")
	listB, _ := root.EGet(refB).(EList)
	require.NotNil(t, listB)

	refO := classRoot.GetEStructuralFeatureFromName("o")
	listO, _ := root.EGet(refO).(EList)
	require.NotNil(t, listO)
	o1, _ := listO.Get(0).(EObject)
	require.NotNil(t, o1)

	// check that a1 is referenced by o1
	classO, _ := ePackage.GetEClassifier("O").(EClass)
	require.NotNil(t, classO)
	classO_A := classO.GetEStructuralFeatureFromName("a")
	require.NotNil(t, classO_A)
	classO_Name := classO.GetEStructuralFeatureFromName("name")
	require.NotNil(t, classO_Name)
	o1_aList := o1.EGet(classO_A).(EList)
	require.Equal(t, 2, o1_aList.Size())

	//
	classA, _ := ePackage.GetEClassifier("A").(EClass)
	require.NotNil(t, classA)
	classA_B := classA.GetEStructuralFeatureFromName("b")
	require.NotNil(t, classA_B)
	b1 := a1.EGet(classA_B).(EObject)
	require.NotNil(t, b1)
	require.True(t, listB.Contains(b1))
	require.Equal(t, 3, listA.Size())
	require.True(t, listA.Contains(a1))

	// delete a1
	DeleteRecursive(a1, true)

	// check that a1 and its children are no longer referenced or contained
	require.Equal(t, 1, o1_aList.Size())
	require.False(t, o1_aList.Contains(a1))
	require.Equal(t, 2, listB.Size())
	require.False(t, listB.Contains(b1))
	require.Equal(t, 2, listA.Size())
	require.False(t, listA.Contains(a1))
	require.Nil(t, a1.EContainer())
	require.Nil(t, a1.EResource())
}

func TestEcoreUtils_DeleteRecursive_False(t *testing.T) {
	ePackage := newDeletePackage()
	require.NotNil(t, ePackage)

	eResource := newDeleteResource(ePackage)
	require.NotNil(t, eResource)

	root := eResource.GetContents().Get(0).(EObject)
	classRoot := ePackage.GetEClassifier("Root").(EClass)

	refA := classRoot.GetEStructuralFeatureFromName("a")
	listA, _ := root.EGet(refA).(EList)
	require.NotNil(t, listA)
	a1, _ := listA.Get(0).(EObject)
	require.NotNil(t, a1)

	refB := classRoot.GetEStructuralFeatureFromName("b")
	listB, _ := root.EGet(refB).(EList)
	require.NotNil(t, listB)

	refO := classRoot.GetEStructuralFeatureFromName("o")
	listO, _ := root.EGet(refO).(EList)
	require.NotNil(t, listO)
	o1, _ := listO.Get(0).(EObject)
	require.NotNil(t, o1)

	classO, _ := ePackage.GetEClassifier("O").(EClass)
	classO_A := classO.GetEStructuralFeatureFromName("a")
	o1_aList := o1.EGet(classO_A).(EList)
	require.Equal(t, 2, o1_aList.Size())

	classA, _ := ePackage.GetEClassifier("A").(EClass)
	classA_B := classA.GetEStructuralFeatureFromName("b")
	b1 := a1.EGet(classA_B).(EObject)
	require.NotNil(t, b1)
	require.True(t, listB.Contains(b1))
	require.Equal(t, 3, listB.Size())

	// Non-recursive delete
	DeleteRecursive(a1, false)

	// a1 is removed from container and referencing feature o1.a
	require.Equal(t, 1, o1_aList.Size())
	require.False(t, o1_aList.Contains(a1))
	require.Equal(t, 2, listA.Size())
	require.False(t, listA.Contains(a1))
	// But contained child b1 was NOT in the deleted object set, so root.b still holds it
	require.Equal(t, 3, listB.Size())
	require.True(t, listB.Contains(b1))
}

func TestEcoreUtils_DeleteRecursive_NoResource(t *testing.T) {
	ePackage := newDeletePackage()
	require.NotNil(t, ePackage)

	eFactory := ePackage.GetEFactoryInstance()
	classRoot := ePackage.GetEClassifier("Root").(EClass)
	classA := ePackage.GetEClassifier("A").(EClass)
	classB := ePackage.GetEClassifier("B").(EClass)
	classO := ePackage.GetEClassifier("O").(EClass)

	refRootA := classRoot.GetEStructuralFeatureFromName("a")
	refRootB := classRoot.GetEStructuralFeatureFromName("b")
	refRootO := classRoot.GetEStructuralFeatureFromName("o")
	refAB := classA.GetEStructuralFeatureFromName("b")
	refOA := classO.GetEStructuralFeatureFromName("a")

	root := eFactory.Create(classRoot)
	a1 := eFactory.Create(classA)
	b1 := eFactory.Create(classB)
	o1 := eFactory.Create(classO)

	a1.ESet(refAB, b1)
	root.EGet(refRootA).(EList).Add(a1)
	root.EGet(refRootB).(EList).Add(b1)
	o1.EGet(refOA).(EList).Add(a1)
	root.EGet(refRootO).(EList).Add(o1)

	require.Nil(t, root.EResource())
	require.Equal(t, 1, root.EGet(refRootA).(EList).Size())
	require.Equal(t, 1, root.EGet(refRootB).(EList).Size())
	require.Equal(t, 1, o1.EGet(refOA).(EList).Size())

	// Delete a1 recursively on standalone hierarchy without a resource
	DeleteRecursive(a1, true)

	require.Equal(t, 0, root.EGet(refRootA).(EList).Size())
	require.Equal(t, 0, root.EGet(refRootB).(EList).Size())
	require.Equal(t, 0, o1.EGet(refOA).(EList).Size())
	require.Nil(t, a1.EContainer())
}

func TestEcoreUtils_DeleteRecursive_ResourceSet(t *testing.T) {
	ePackage := newDeletePackage()
	require.NotNil(t, ePackage)

	eFactory := ePackage.GetEFactoryInstance()
	classRoot := ePackage.GetEClassifier("Root").(EClass)
	classA := ePackage.GetEClassifier("A").(EClass)
	classB := ePackage.GetEClassifier("B").(EClass)
	classO := ePackage.GetEClassifier("O").(EClass)

	refRootA := classRoot.GetEStructuralFeatureFromName("a")
	refRootB := classRoot.GetEStructuralFeatureFromName("b")
	refAB := classA.GetEStructuralFeatureFromName("b")
	refOA := classO.GetEStructuralFeatureFromName("a")

	rs := NewEResourceSetImpl()
	r1 := rs.CreateResource(NewURI("memory://res1.xmi"))
	r2 := rs.CreateResource(NewURI("memory://res2.xmi"))

	root1 := eFactory.Create(classRoot)
	r1.GetContents().Add(root1)

	a1 := eFactory.Create(classA)
	b1 := eFactory.Create(classB)
	a1.ESet(refAB, b1)
	root1.EGet(refRootA).(EList).Add(a1)
	root1.EGet(refRootB).(EList).Add(b1)

	// Object in r2 referencing a1 in r1
	o2 := eFactory.Create(classO)
	o2.EGet(refOA).(EList).Add(a1)
	r2.GetContents().Add(o2)

	require.Equal(t, 1, o2.EGet(refOA).(EList).Size())
	require.Equal(t, 1, root1.EGet(refRootB).(EList).Size())

	// Delete a1 across ResourceSet
	DeleteRecursive(a1, true)

	require.Equal(t, 0, o2.EGet(refOA).(EList).Size())
	require.Equal(t, 0, root1.EGet(refRootA).(EList).Size())
	require.Equal(t, 0, root1.EGet(refRootB).(EList).Size())
}

func TestEcoreUtils_DeleteRecursive_DirectResourceChild(t *testing.T) {
	ePackage := newDeletePackage()
	require.NotNil(t, ePackage)

	eFactory := ePackage.GetEFactoryInstance()
	classRoot := ePackage.GetEClassifier("Root").(EClass)
	classA := ePackage.GetEClassifier("A").(EClass)
	classB := ePackage.GetEClassifier("B").(EClass)

	refRootA := classRoot.GetEStructuralFeatureFromName("a")
	refAB := classA.GetEStructuralFeatureFromName("b")

	rs := NewEResourceSetImpl()
	r1 := rs.CreateResource(NewURI("memory://res1.xmi"))
	rChild := rs.CreateResource(NewURI("memory://child.xmi"))

	root := eFactory.Create(classRoot)
	r1.GetContents().Add(root)

	a1 := eFactory.Create(classA)
	root.EGet(refRootA).(EList).Add(a1)

	b1 := eFactory.Create(classB)
	a1.ESet(refAB, b1)

	// Set child b1 to have an internal resource
	b1.(EObjectInternal).ESetResource(rChild, nil)
	require.NotNil(t, b1.(EObjectInternal).EInternalResource())

	// Delete a1 recursively
	DeleteRecursive(a1, true)

	// Direct child should have been removed from containing feature
	require.Nil(t, a1.EGet(refAB))
	require.Equal(t, 0, root.EGet(refRootA).(EList).Size())
}

func TestEcoreUtils_DeleteRecursive_Root(t *testing.T) {
	ePackage := newDeletePackage()
	require.NotNil(t, ePackage)

	eResource := newDeleteResource(ePackage)
	require.NotNil(t, eResource)

	root := eResource.GetContents().Get(0).(EObject)
	require.Equal(t, 1, eResource.GetContents().Size())

	DeleteRecursive(root, true)

	require.Equal(t, 0, eResource.GetContents().Size())
	require.Nil(t, root.EResource())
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

func TestGetURINoResource(t *testing.T) {
	mm := createDynamicMetaModel()
	m := instanciateDynamicModel(mm)
	assert.Equal(t, NewURI("#//"), GetURI(m.bookStoreObject))
	assert.Equal(t, NewURI("#//@books.0"), GetURI(m.bookObject))
}

func TestGetURIResource(t *testing.T) {
	mm := createDynamicMetaModel()
	m := instanciateDynamicModel(mm)
	r := NewEResourceImpl()
	r.SetURI(NewURI("file:/a.test"))
	c := r.GetContents()
	c.Add(m.bookStoreObject)
	assert.Equal(t, NewURI("file:/a.test#/"), GetURI(m.bookStoreObject))
	assert.Equal(t, NewURI("file:/a.test#//@books.0"), GetURI(m.bookObject))
}

func TestGetEObjectFromRoot(t *testing.T) {
	mm := createDynamicMetaModel()
	m := instanciateDynamicModel(mm)
	assert.Equal(t, m.bookObject, GetEObject(m.bookStoreObject, "@books.0"))
}

// a path segment designating no object gives no object
func TestGetEObject_MissingSegment(t *testing.T) {
	ePackage := GetFactory().CreateEPackage()
	assert.NotPanics(t, func() { assert.Nil(t, GetEObject(ePackage, "@eClassifiers.5")) })
}

// proxies resolving to each other are left unresolved instead of recursing forever
func TestResolveInResourceSet_ProxyCycle(t *testing.T) {
	f := GetFactory()
	rs := NewEResourceSetImpl()
	ra := rs.CreateResource(NewURI("memory:/a"))
	rb := rs.CreateResource(NewURI("memory:/b"))
	proxyA := f.CreateEClass()
	proxyA.(EObjectInternal).ESetProxyURI(NewURI("memory:/a#/"))
	proxyB := f.CreateEClass()
	proxyB.(EObjectInternal).ESetProxyURI(NewURI("memory:/b#/"))
	// proxyA resolves to proxyB (root of a), which resolves to proxyA (root of b)
	ra.GetContents().Add(proxyB)
	rb.GetContents().Add(proxyA)
	var resolved EObject
	require.NotPanics(t, func() { resolved = ResolveInResourceSet(proxyA, rs) })
	assert.Equal(t, proxyA, resolved)
}

func TestCrossReferencedResourceSetResolves(t *testing.T) {
	m := newCrossReferencedModel()
	rs := m.newResourceSet(4, 3)
	require.Equal(t, 12, m.countProxies(rs))
	ResolveAllInResourceSet(rs)
	require.Equal(t, 0, m.countProxies(rs))
	for i := range 4 {
		root := rs.GetResources().Get(i).(EResource).GetContents().Get(0).(EObject)
		targetRoot := rs.GetResources().Get((i + 1) % 4).(EResource).GetContents().Get(0).(EObject)
		for j := range 3 {
			node := root.EGet(m.nodes).(EList).Get(j).(EObject)
			require.Equal(t, targetRoot.EGet(m.nodes).(EList).Get(j), node.EGet(m.ref), "resource %d node %d", i, j)
		}
	}
}

// newDeletePackage is the package of testdata/delete.ecore in soft.go/codec/xml.
func newDeletePackage() EPackage {
	ePackage := newTestPackage("delete", "http:///org/eclipse/emf/examples/delete/delete.ecore/1.0.0", "delete")
	eRoot := newTestClass(ePackage, "Root")
	eA := newTestClass(ePackage, "A")
	eB := newTestClass(ePackage, "B")
	eO := newTestClass(ePackage, "O")
	eC := newTestClass(ePackage, "C")
	eString := GetPackage().GetEString()
	newTestReference(eRoot, "a", eA, true, true, false)
	newTestReference(eRoot, "b", eB, true, false, true)
	newTestReference(eRoot, "o", eO, true, true, false)
	newTestReference(eRoot, "c", eC, true, true, false)
	newTestAttribute(eA, "name", eString)
	newTestReference(eA, "b", eB, false, true, false)
	newTestAttribute(eB, "name", eString)
	newTestAttribute(eO, "name", eString)
	newTestReference(eO, "a", eA, true, false, true)
	newTestAttribute(eC, "name", eString)
	newTestReference(eC, "m", eC, false, false, true)
	return ePackage
}

// newDeleteResource is the resource of testdata/delete.xmi in soft.go/codec/xml.
func newDeleteResource(ePackage EPackage) EResource {
	root := newTestObject(ePackage, "Root", "")
	as := []EObject{}
	for _, n := range []string{"1", "2", "3"} {
		a := newTestObject(ePackage, "A", "a"+n)
		b := newTestObject(ePackage, "B", "b"+n)
		a.ESet(a.EClass().GetEStructuralFeatureFromName("b"), b)
		addTestValue(root, "a", a)
		as = append(as, a)
	}
	for _, a := range as {
		addTestValue(root, "b", a.EGet(a.EClass().GetEStructuralFeatureFromName("b")).(EObject))
	}
	o1 := newTestObject(ePackage, "O", "o1")
	addTestValue(o1, "a", as[0])
	addTestValue(o1, "a", as[1])
	addTestValue(root, "o", o1)
	c1 := newTestObject(ePackage, "C", "c1")
	c2 := newTestObject(ePackage, "C", "c2")
	c3 := newTestObject(ePackage, "C", "c3")
	cM := c1.EClass().GetEStructuralFeatureFromName("m")
	c2.ESet(cM, c1)
	c3.ESet(cM, c1)
	addTestValue(root, "c", c1)
	addTestValue(root, "c", c2)
	addTestValue(root, "c", c3)

	eResourceSet := NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := eResourceSet.CreateResource(NewURI("memory://delete.xmi"))
	eResource.GetContents().Add(root)
	return eResource
}

func TestEcoreUtilsEqualsNaN(t *testing.T) {
	// two NaN of the same type are equal, as Java's Double.equals used by EMF (audit B12)
	ePackage := GetFactory().CreateEPackage()
	ePackage.SetName("measures")
	ePackage.SetNsURI("http://measures")
	ePackage.SetEFactoryInstance(GetFactory().CreateEFactory())
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Measure")
	ePackage.GetEClassifiers().Add(eClass)
	newAttribute := func(name string, eType EClassifier, upperBound int) EAttribute {
		a := GetFactory().CreateEAttribute()
		a.SetName(name)
		a.SetEType(eType)
		a.SetUpperBound(upperBound)
		eClass.GetEStructuralFeatures().Add(a)
		return a
	}
	double := newAttribute("double", GetPackage().GetEDouble(), 1)
	float := newAttribute("float", GetPackage().GetEFloat(), 1)
	doubles := newAttribute("doubles", GetPackage().GetEDouble(), UNBOUNDED_MULTIPLICITY)
	o := ePackage.GetEFactoryInstance().Create(eClass)
	o.ESet(double, math.NaN())
	o.ESet(float, float32(math.NaN()))
	o.EGet(doubles).(EList).AddAll(NewImmutableEList([]any{1.0, math.NaN()}))
	assert.True(t, Equals(o, Copy(o)))

	other := Copy(o)
	other.ESet(double, 1.0)
	assert.False(t, Equals(o, other))
}
