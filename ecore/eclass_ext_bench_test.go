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
	"testing"
)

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
