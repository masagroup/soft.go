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

func BenchmarkEPackageExt_GetEClassifierMiss(b *testing.B) {
	ePackage := GetFactory().CreateEPackage()
	for i := range 500 {
		eClass := GetFactory().CreateEClass()
		eClass.SetName(fmt.Sprintf("C%d", i))
		ePackage.GetEClassifiers().Add(eClass)
	}
	for b.Loop() {
		ePackage.GetEClassifier("unknown")
	}
}
