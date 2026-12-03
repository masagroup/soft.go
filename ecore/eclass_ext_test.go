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
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEClassInstance(t *testing.T) {
	eClass := newEClassExt()
	eClass.SetName("eClass")
	assert.Equal(t, eClass.GetName(), "eClass")
}

func containsSubClass(eSuper *EClassExt, eClass *EClassExt) bool {
	for _, s := range eSuper.subClasses {
		if s == eClass {
			return true
		}
	}
	return false
}

func TestEClassSuperTypes(t *testing.T) {
	eClass := newEClassExt()
	eSuperClass := newEClassExt()
	eSuperClass2 := newEClassExt()
	eSuperClass3 := newEClassExt()
	eSuperSuperClass := newEClassExt()

	// build class hierarchy
	eClass.GetESuperTypes().Add(eSuperClass)
	eSuperClass.GetESuperTypes().Add(eSuperSuperClass)

	// test super types getters
	assert.Equal(t, []any{eSuperClass}, eClass.GetESuperTypes().ToArray())
	assert.Equal(t, []any{eSuperSuperClass, eSuperClass}, eClass.GetEAllSuperTypes().ToArray())
	assert.True(t, containsSubClass(eSuperClass, eClass))

	// remove super class
	eClass.GetESuperTypes().Remove(eSuperClass)
	assert.False(t, containsSubClass(eSuperClass, eClass))

	// add many super classes
	eClass.GetESuperTypes().AddAll(NewImmutableEList([]any{eSuperClass, eSuperClass2}))
	assert.True(t, containsSubClass(eSuperClass, eClass))
	assert.True(t, containsSubClass(eSuperClass2, eClass))

	// set super classes
	eClass.GetESuperTypes().Set(1, eSuperClass3)
	assert.True(t, containsSubClass(eSuperClass, eClass))
	assert.True(t, containsSubClass(eSuperClass3, eClass))

	// remove many
	eClass.GetESuperTypes().Add(eSuperClass2)
	eClass.GetESuperTypes().RemoveAll(NewImmutableEList([]any{eSuperClass, eSuperClass2}))
	assert.False(t, containsSubClass(eSuperClass, eClass))
	assert.True(t, containsSubClass(eSuperClass3, eClass))
}

func TestEClassFeaturesAdd(t *testing.T) {
	eClass := newEClassExt()
	eAttribute := newEAttributeExt()
	assert.Equal(t, -1, eAttribute.GetFeatureID())

	eFeatures := eClass.GetEStructuralFeatures()
	eFeatures.Add(eAttribute)

	assert.Equal(t, 1, eClass.GetFeatureCount())
	assert.Equal(t, 0, eAttribute.GetFeatureID())
	assert.Equal(t, eClass, eAttribute.GetEContainingClass())
}

func TestEClassFeaturesGetters(t *testing.T) {
	eClass := newEClassExt()

	eAttribute1 := newEAttributeExt()
	eAttribute2 := newEAttributeExt()
	eReference1 := newEReferenceExt()
	eReference2 := newEReferenceExt()

	eFeatures := eClass.GetEStructuralFeatures()
	eFeatures.AddAll(NewImmutableEList([]any{eAttribute1, eReference1, eAttribute2, eReference2}))

	// feature ids
	assert.Equal(t, 4, eClass.GetFeatureCount())
	assert.Equal(t, eAttribute1, eClass.GetEStructuralFeature(0))
	assert.Equal(t, eReference1, eClass.GetEStructuralFeature(1))
	assert.Equal(t, eAttribute2, eClass.GetEStructuralFeature(2))
	assert.Equal(t, eReference2, eClass.GetEStructuralFeature(3))
	assert.Equal(t, nil, eClass.GetEStructuralFeature(4))
	assert.Equal(t, 0, eAttribute1.GetFeatureID())
	assert.Equal(t, 2, eAttribute2.GetFeatureID())
	assert.Equal(t, 1, eReference1.GetFeatureID())
	assert.Equal(t, 3, eReference2.GetFeatureID())
	assert.Equal(t, 0, eClass.GetFeatureID(eAttribute1))
	assert.Equal(t, 2, eClass.GetFeatureID(eAttribute2))
	assert.Equal(t, 1, eClass.GetFeatureID(eReference1))
	assert.Equal(t, 3, eClass.GetFeatureID(eReference2))

	// collections
	assert.Equal(t, []any{eAttribute1, eReference1, eAttribute2, eReference2}, eClass.GetEAllStructuralFeatures().ToArray())
	assert.Equal(t, []any{eAttribute1, eAttribute2}, eClass.GetEAllAttributes().ToArray())
	assert.Equal(t, []any{eReference1, eReference2}, eClass.GetEAllReferences().ToArray())
	assert.Equal(t, []any{eAttribute1, eAttribute2}, eClass.GetEAttributes().ToArray())
	assert.Equal(t, []any{eReference1, eReference2}, eClass.GetEReferences().ToArray())

	// insert another attribute front
	eAttribute3 := newEAttributeExt()
	eFeatures.Insert(0, eAttribute3)
	assert.Equal(t, []any{eAttribute3, eAttribute1, eAttribute2}, eClass.GetEAllAttributes().ToArray())
	assert.Equal(t, []any{eAttribute3, eAttribute1, eAttribute2}, eClass.GetEAttributes().ToArray())

	// feature ids
	assert.Equal(t, 5, eClass.GetFeatureCount())
	assert.Equal(t, eAttribute3, eClass.GetEStructuralFeature(0))
	assert.Equal(t, eAttribute1, eClass.GetEStructuralFeature(1))
	assert.Equal(t, eReference1, eClass.GetEStructuralFeature(2))
	assert.Equal(t, eAttribute2, eClass.GetEStructuralFeature(3))
	assert.Equal(t, eReference2, eClass.GetEStructuralFeature(4))
	assert.Equal(t, 0, eAttribute3.GetFeatureID())
	assert.Equal(t, 1, eAttribute1.GetFeatureID())
	assert.Equal(t, 3, eAttribute2.GetFeatureID())
	assert.Equal(t, 2, eReference1.GetFeatureID())
	assert.Equal(t, 4, eReference2.GetFeatureID())

}

func TestEClassFeaturesGettersWithSuperType(t *testing.T) {
	eClass := newEClassExt()
	eSuperClass := newEClassExt()
	eClass.GetESuperTypes().Add(eSuperClass)

	eAttribute1 := newEAttributeExt()
	eReference1 := newEReferenceExt()
	eAttribute2 := newEAttributeExt()
	eReference2 := newEReferenceExt()
	eClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute1, eReference1}))
	eSuperClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute2, eReference2}))

	// collections
	assert.Equal(t, []any{eAttribute2, eReference2}, eSuperClass.GetEAllStructuralFeatures().ToArray())
	assert.Equal(t, []any{eAttribute2}, eSuperClass.GetEAllAttributes().ToArray())
	assert.Equal(t, []any{eReference2}, eSuperClass.GetEAllReferences().ToArray())
	assert.Equal(t, []any{eAttribute2}, eSuperClass.GetEAttributes().ToArray())
	assert.Equal(t, []any{eReference2}, eSuperClass.GetEReferences().ToArray())

	assert.Equal(t, []any{eAttribute2, eReference2, eAttribute1, eReference1}, eClass.GetEAllStructuralFeatures().ToArray())
	assert.Equal(t, []any{eAttribute2, eAttribute1}, eClass.GetEAllAttributes().ToArray())
	assert.Equal(t, []any{eReference2, eReference1}, eClass.GetEAllReferences().ToArray())
	assert.Equal(t, []any{eAttribute1}, eClass.GetEAttributes().ToArray())
	assert.Equal(t, []any{eReference1}, eClass.GetEReferences().ToArray())

	// now remove super type
	eClass.GetESuperTypes().Remove(eSuperClass)

	assert.Equal(t, []any{eAttribute1, eReference1}, eClass.GetEAllStructuralFeatures().ToArray())
	assert.Equal(t, []any{eAttribute1}, eClass.GetEAllAttributes().ToArray())
	assert.Equal(t, []any{eReference1}, eClass.GetEAllReferences().ToArray())
	assert.Equal(t, []any{eAttribute1}, eClass.GetEAttributes().ToArray())
	assert.Equal(t, []any{eReference1}, eClass.GetEReferences().ToArray())

}

func TestEClassFeaturesGetFromName(t *testing.T) {
	eClass := newEClassExt()
	eAttribute1 := newEAttributeExt()
	eAttribute1.SetName("MyAttribute1")
	eAttribute2 := newEAttributeExt()
	eAttribute2.SetName("MyAttribute2")
	eClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eAttribute1, eAttribute2}))
	assert.Equal(t, eAttribute1, eClass.GetEStructuralFeatureFromName("MyAttribute1"))
	assert.Equal(t, eAttribute2, eClass.GetEStructuralFeatureFromName("MyAttribute2"))
	assert.Equal(t, nil, eClass.GetEStructuralFeatureFromName("MyAttributeUnknown"))
}

// Readers keep finding every feature while the class changes, and see a feature added meanwhile.
func TestEClassFeaturesGetFromNameConcurrent(t *testing.T) {
	eClass := newEClassExt()
	eAttribute1 := newEAttributeExt()
	eAttribute1.SetName("MyAttribute1")
	eClass.GetEStructuralFeatures().Add(eAttribute1)
	require.Equal(t, eAttribute1, eClass.GetEStructuralFeatureFromName("MyAttribute1"))

	var group sync.WaitGroup
	for range 8 {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 1000 {
				if eClass.GetEStructuralFeatureFromName("MyAttribute1") != eAttribute1 {
					t.Error("an existing feature was not found")
					return
				}
			}
		}()
	}
	eAttribute2 := newEAttributeExt()
	eAttribute2.SetName("MyAttribute2")
	eClass.GetEStructuralFeatures().Add(eAttribute2)
	group.Wait()
	assert.Equal(t, eAttribute2, eClass.GetEStructuralFeatureFromName("MyAttribute2"))
}

// Readers keep finding the features of a class, without lock, while it changes, and see a feature
// added meanwhile.
func TestEClassGetEAllStructuralFeaturesConcurrent(t *testing.T) {
	eClass := newEClassExt()
	eAttribute1 := newEAttributeExt()
	eClass.GetEStructuralFeatures().Add(eAttribute1)
	require.Equal(t, eAttribute1, eClass.GetEStructuralFeature(0))

	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			for range 1000 {
				if features := eClass.GetEAllStructuralFeatures(); features == nil || features.Get(0) != eAttribute1 {
					t.Error("an existing feature was not found")
					return
				}
			}
		})
	}
	eAttribute2 := newEAttributeExt()
	eClass.GetEStructuralFeatures().Add(eAttribute2)
	group.Wait()
	assert.Equal(t, []any{eAttribute1, eAttribute2}, eClass.GetEAllStructuralFeatures().ToArray())
}

func BenchmarkEClassGetEStructuralFeatureFromNameParallel(b *testing.B) {
	eClass := newEClassExt()
	for i := range 20 {
		eAttribute := newEAttributeExt()
		eAttribute.SetName(fmt.Sprintf("MyAttribute%d", i))
		eClass.GetEStructuralFeatures().Add(eAttribute)
	}
	eClass.GetEStructuralFeatureFromName("MyAttribute0")
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			eClass.GetEStructuralFeatureFromName("MyAttribute10")
		}
	})
}

func TestEClassAttributeID(t *testing.T) {
	eClass := newEClassExt()
	eAttribute := newEAttributeExt()
	eClass.GetEStructuralFeatures().Add(eAttribute)

	eAttribute.SetID(true)
	assert.Equal(t, eAttribute, eClass.GetEIDAttribute())

	eAttribute.SetID(false)
	assert.Equal(t, nil, eClass.GetEIDAttribute())
}

func TestEClassOperationsGetters(t *testing.T) {
	eClass := newEClassExt()

	// add two operations
	eOperation1 := newEOperationExt()
	eOperation2 := newEOperationExt()
	eOperations := eClass.GetEOperations()
	eOperations.AddAll(NewImmutableEList([]any{eOperation1, eOperation2}))

	// feature ids
	assert.Equal(t, 2, eClass.GetOperationCount())
	assert.Equal(t, eOperation1, eClass.GetEOperation(0))
	assert.Equal(t, eOperation2, eClass.GetEOperation(1))
	assert.Equal(t, nil, eClass.GetEOperation(2))
	assert.Equal(t, 0, eOperation1.GetOperationID())
	assert.Equal(t, 1, eOperation2.GetOperationID())
	assert.Equal(t, 0, eClass.GetOperationID(eOperation1))
	assert.Equal(t, 1, eClass.GetOperationID(eOperation2))

	// collections
	assert.Equal(t, []any{eOperation1, eOperation2}, eClass.GetEAllOperations().ToArray())
	assert.Equal(t, []any{eOperation1, eOperation2}, eClass.GetEOperations().ToArray())

	// insert another one
	eOperation3 := newEOperationExt()
	eOperations.Insert(0, eOperation3)
	assert.Equal(t, []any{eOperation3, eOperation1, eOperation2}, eClass.GetEAllOperations().ToArray())
	assert.Equal(t, []any{eOperation3, eOperation1, eOperation2}, eClass.GetEOperations().ToArray())

	// feature ids
	assert.Equal(t, 3, eClass.GetOperationCount())
	assert.Equal(t, eOperation3, eClass.GetEOperation(0))
	assert.Equal(t, eOperation1, eClass.GetEOperation(1))
	assert.Equal(t, eOperation2, eClass.GetEOperation(2))
	assert.Equal(t, 0, eOperation3.GetOperationID())
	assert.Equal(t, 1, eOperation1.GetOperationID())
	assert.Equal(t, 2, eOperation2.GetOperationID())
}

func TestEClassOperationsGettersWithSuperType(t *testing.T) {
	eClass := newEClassExt()
	eSuperClass := newEClassExt()
	eClass.GetESuperTypes().Add(eSuperClass)

	eOperation1 := newEOperationExt()
	eOperation2 := newEOperationExt()
	eClass.GetEOperations().Add(eOperation1)
	eSuperClass.GetEOperations().Add(eOperation2)

	// collections
	assert.Equal(t, []any{eOperation2}, eSuperClass.GetEAllOperations().ToArray())
	assert.Equal(t, []any{eOperation2}, eSuperClass.GetEOperations().ToArray())

	assert.Equal(t, []any{eOperation2, eOperation1}, eClass.GetEAllOperations().ToArray())
	assert.Equal(t, []any{eOperation1}, eClass.GetEOperations().ToArray())

	// now remove super type
	eClass.GetESuperTypes().Remove(eSuperClass)

	assert.Equal(t, []any{eOperation1}, eClass.GetEAllOperations().ToArray())
	assert.Equal(t, []any{eOperation1}, eClass.GetEOperations().ToArray())
}

func TestEClassAllContainments(t *testing.T) {
	eClass := newEClassExt()
	eSuperClass := newEClassExt()
	eClass.GetESuperTypes().Add(eSuperClass)

	eReference0 := newEReferenceExt()
	eReference1 := newEReferenceExt()
	eReference1.SetContainment(true)
	eReference2 := newEReferenceExt()
	eReference2.SetContainment(true)

	eClass.GetEStructuralFeatures().Add(eReference0)
	eClass.GetEStructuralFeatures().Add(eReference1)
	eSuperClass.GetEStructuralFeatures().Add(eReference2)

	assert.Equal(t, []any{eReference2, eReference1}, eClass.GetEAllContainments().ToArray())

}

func TestEClassContainments(t *testing.T) {
	eClass := newEClassExt()
	// standard ref
	eReference0 := newEReferenceExt()
	// containment ref
	eReference1 := newEReferenceExt()
	eReference1.SetContainment(true)
	// no containment and derived
	eReference2 := newEReferenceExt()

	eClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eReference0, eReference1, eReference2}))

	assert.Equal(t, []any{eReference1}, eClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, []any{eReference0, eReference2}, eClass.GetECrossReferenceFeatures().ToArray())
}

func TestEClassIsSuperTypeOf(t *testing.T) {
	eClass := newEClassExt()
	eOther := newEClassExt()
	eSuperClass := newEClassExt()
	eClass.GetESuperTypes().Add(eSuperClass)

	assert.True(t, eClass.IsSuperTypeOf(eClass))
	assert.True(t, eSuperClass.IsSuperTypeOf(eClass))
	assert.False(t, eClass.IsSuperTypeOf(eSuperClass))
	assert.False(t, eOther.IsSuperTypeOf(eClass))
}

func TestEClassGetOverride(t *testing.T) {
	eClass := newEClassExt()
	eSuperClass := newEClassExt()
	eClass.GetESuperTypes().Add(eSuperClass)

	mockOperation1 := NewMockEOperation(t)
	mockOperation2 := NewMockEOperation(t)
	mockOperation1.EXPECT().EInverseAdd(eClass, EOPERATION__ECONTAINING_CLASS, GetPackage().GetEOperation(), nil).Return(nil)
	mockOperation1.EXPECT().GetOperationID().Return(-1)
	mockOperation1.EXPECT().SetOperationID(1)
	mockOperation2.EXPECT().EInverseAdd(eSuperClass, EOPERATION__ECONTAINING_CLASS, GetPackage().GetEOperation(), nil).Return(nil)
	mockOperation2.EXPECT().GetOperationID().Return(-1)
	mockOperation2.EXPECT().SetOperationID(0)
	eClass.GetEOperations().Add(mockOperation1)
	eSuperClass.GetEOperations().Add(mockOperation2)

	mockOperation1.EXPECT().IsOverrideOf(mockOperation2).Return(true)
	assert.Equal(t, mockOperation1, eClass.GetOverride(mockOperation2))
}

func TestEClassEClass(t *testing.T) {
	assert.Equal(t, GetPackage().GetEClass(), GetFactory().CreateEClass().EClass())
}

func TestEClass_GetFeatureID(t *testing.T) {
	eClass := newEClassExt()
	mockFeature := NewMockEStructuralFeature(t)
	mockFeature.EXPECT().GetFeatureID().Return(-1).Once()
	require.Equal(t, -1, eClass.GetFeatureID(mockFeature))
}

func TestEClass_GetOperationID(t *testing.T) {
	eClass := newEClassExt()
	mockOperation := NewMockEOperation(t)
	mockOperation.EXPECT().GetOperationID().Return(-1).Once()
	require.Equal(t, -1, eClass.GetOperationID(mockOperation))
}

func TestEClassContainmentsInherited(t *testing.T) {
	eSuperClass := newEClassExt()
	// containment ref of the super class
	eSuperContainment := newEReferenceExt()
	eSuperContainment.SetContainment(true)
	// cross ref of the super class
	eSuperCrossRef := newEReferenceExt()
	// container ref of the super class : neither containment nor cross reference
	eSuperContainer := newEReferenceExt()
	eSuperContainment.SetEOpposite(eSuperContainer)
	eSuperContainer.SetEOpposite(eSuperContainment)
	eSuperClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eSuperContainment, eSuperCrossRef, eSuperContainer}))

	eClass := newEClassExt()
	eClass.GetESuperTypes().Add(eSuperClass)
	eContainment := newEReferenceExt()
	eContainment.SetContainment(true)
	eCrossRef := newEReferenceExt()
	eClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eCrossRef, eContainment}))

	// like EMF , the subsets are computed from all structural features , inherited ones included
	assert.Equal(t, []any{eSuperContainment, eContainment}, eClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, []any{eSuperCrossRef, eCrossRef}, eClass.GetECrossReferenceFeatures().ToArray())
	assert.Equal(t, []any{eSuperContainment}, eSuperClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, []any{eSuperCrossRef}, eSuperClass.GetECrossReferenceFeatures().ToArray())
	// the subsets are consistent with the all lists
	assert.Equal(t, eClass.GetEAllContainments().ToArray(), eClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, eClass.GetEAllCrossReferences().ToArray(), eClass.GetECrossReferenceFeatures().ToArray())
}

func TestEClassContainmentsInvalidation(t *testing.T) {
	eSuperClass := newEClassExt()
	eSuperContainment := newEReferenceExt()
	eSuperContainment.SetContainment(true)
	eSuperCrossRef := newEReferenceExt()
	eSuperClass.GetEStructuralFeatures().AddAll(NewImmutableEList([]any{eSuperContainment, eSuperCrossRef}))

	eClass := newEClassExt()
	eContainment := newEReferenceExt()
	eContainment.SetContainment(true)
	eClass.GetEStructuralFeatures().Add(eContainment)

	// compute the subsets before the super type is set
	assert.Equal(t, []any{eContainment}, eClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, []any{}, eClass.GetECrossReferenceFeatures().ToArray())
	assert.Equal(t, []any{}, eClass.GetEAllCrossReferences().ToArray())

	// add the super type : caches must be invalidated
	eClass.GetESuperTypes().Add(eSuperClass)
	assert.Equal(t, []any{eSuperContainment, eContainment}, eClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, []any{eSuperCrossRef}, eClass.GetECrossReferenceFeatures().ToArray())
	assert.Equal(t, []any{eSuperContainment, eContainment}, eClass.GetEAllContainments().ToArray())
	assert.Equal(t, []any{eSuperCrossRef}, eClass.GetEAllCrossReferences().ToArray())

	// add a feature to the super type : sub class caches must be invalidated
	eOtherSuperCrossRef := newEReferenceExt()
	eSuperClass.GetEStructuralFeatures().Add(eOtherSuperCrossRef)
	assert.Equal(t, []any{eSuperCrossRef, eOtherSuperCrossRef}, eClass.GetECrossReferenceFeatures().ToArray())
	assert.Equal(t, []any{eSuperCrossRef, eOtherSuperCrossRef}, eClass.GetEAllCrossReferences().ToArray())

	// add a cross reference to the class itself
	eCrossRef := newEReferenceExt()
	eClass.GetEStructuralFeatures().Add(eCrossRef)
	assert.Equal(t, []any{eSuperCrossRef, eOtherSuperCrossRef, eCrossRef}, eClass.GetECrossReferenceFeatures().ToArray())
	assert.Equal(t, []any{eSuperCrossRef, eOtherSuperCrossRef, eCrossRef}, eClass.GetEAllCrossReferences().ToArray())

	// remove the super type
	eClass.GetESuperTypes().Remove(eSuperClass)
	assert.Equal(t, []any{eContainment}, eClass.GetEContainmentFeatures().ToArray())
	assert.Equal(t, []any{eCrossRef}, eClass.GetECrossReferenceFeatures().ToArray())
	assert.Equal(t, []any{eContainment}, eClass.GetEAllContainments().ToArray())
	assert.Equal(t, []any{eCrossRef}, eClass.GetEAllCrossReferences().ToArray())
}

// The operations of a class are read by concurrent readers, building the operations of the class
// or not: they do not race, and all read the one list (audit C12).
func TestEClassExtOperationsConcurrentReaders(t *testing.T) {
	for range 100 {
		c := newEClassExt()
		lists := make(chan EList, 8)
		var group sync.WaitGroup
		group.Go(func() { assert.Equal(t, 0, c.GetEAllOperations().Size()) })
		for range cap(lists) {
			group.Go(func() { lists <- c.GetEOperations() })
		}
		group.Wait()
		close(lists)
		want := <-lists
		for l := range lists {
			assert.Same(t, want, l)
		}
	}
}

// SetContainment and SetName of a feature invalidate the caches of its class, as EMF's
// EReferenceImpl.setContainment and EStructuralFeatureImpl.setName: the class kept a reference made
// a containment after a read as a cross reference, and found a renamed feature by its old name only
// (audit C04).
func TestEClassExt_FeatureChangesInvalidateCaches(t *testing.T) {
	f := GetFactory()
	c := f.CreateEClass()
	c.SetName("C")
	sub := f.CreateEClass()
	sub.SetName("Sub")
	sub.GetESuperTypes().Add(c)
	d := f.CreateEClass()
	d.SetName("D")
	r := f.CreateEReferenceFromContainer(c)
	r.SetName("ref")
	r.SetEType(d)
	a := f.CreateEAttributeFromContainer(c)
	a.SetName("attr")
	a.SetEType(GetPackage().GetEString())
	for _, class := range []EClass{c, sub} {
		require.Equal(t, 0, class.GetEContainmentFeatures().Size())
		require.Equal(t, 1, class.GetECrossReferenceFeatures().Size())
		require.Equal(t, 0, class.GetEAllContainments().Size())
		require.Same(t, a, class.GetEStructuralFeatureFromName("attr"))
	}

	r.SetContainment(true)
	a.SetName("renamed")
	for _, class := range []EClass{c, sub} {
		assert.Equal(t, 1, class.GetEContainmentFeatures().Size(), class.GetName())
		assert.Equal(t, 0, class.GetECrossReferenceFeatures().Size(), class.GetName())
		assert.Equal(t, 1, class.GetEAllContainments().Size(), class.GetName())
		assert.Equal(t, 0, class.GetEAllCrossReferences().Size(), class.GetName())
		assert.Same(t, a, class.GetEStructuralFeatureFromName("renamed"), class.GetName())
		assert.Nil(t, class.GetEStructuralFeatureFromName("attr"), class.GetName())
	}
}

// The lists of new metamodel elements are read concurrently: they exist from the construction of
// the elements, none is created by a reader.
func TestMetamodelListsConcurrentReadsOfNewElements(t *testing.T) {
	factory := GetFactory()
	for range 100 {
		eClass := factory.CreateEClass()
		eOperation := factory.CreateEOperation()
		eEnum := factory.CreateEEnum()
		ePackage := factory.CreateEPackage()
		var group sync.WaitGroup
		for range 4 {
			group.Go(func() {
				if eClass.GetEStructuralFeatures() == nil || eClass.GetESuperTypes() == nil {
					t.Error("a list of a class is missing")
				}
				if eOperation.GetEParameters() == nil || eEnum.GetELiterals() == nil || ePackage.GetEClassifiers() == nil {
					t.Error("a list of an operation, an enum or a package is missing")
				}
			})
		}
		group.Wait()
	}
}

func BenchmarkReadLocks_EClass(b *testing.B) {
	m := newReadBenchModel()
	class := m.class
	var sink int
	runSerialAndParallel(b, func() {
		sink += class.GetEAllAttributes().Size()
		sink += class.GetEAllReferences().Size()
		sink += class.GetEAllContainments().Size()
		sink += class.GetEAllCrossReferences().Size()
		sink += class.GetEAllSuperTypes().Size()
		sink += class.GetEAllOperations().Size()
		sink += class.GetEContainmentFeatures().Size()
		sink += class.GetECrossReferenceFeatures().Size()
		sink += class.GetFeatureCount()
		if class.GetEStructuralFeatureFromName("attribute3") != nil {
			sink++
		}
		if class.GetOverride(m.operation) != nil {
			sink++
		}
	})
	_ = sink
}
