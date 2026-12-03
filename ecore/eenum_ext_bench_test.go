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
)

// BenchmarkEEnumExt_GetDefaultValue reads the default value of an attribute of an enum without
// default literal, as each access to an unset attribute of the enum does.
func BenchmarkEEnumExt_GetDefaultValue(b *testing.B) {
	for _, generated := range []bool{false, true} {
		b.Run(map[bool]string{false: "dynamic", true: "generated"}[generated], func(b *testing.B) {
			ePackage, _, eAttribute := colorEnum()
			if generated {
				ePackage.SetEFactoryInstance(&colorFactory{EFactoryExt: newEFactoryExt()})
			} else {
				ePackage.SetEFactoryInstance(GetFactory().CreateEFactory())
			}
			b.ReportAllocs()
			for b.Loop() {
				if eAttribute.GetDefaultValue() == nil {
					b.Fatal("no default value")
				}
			}
		})
	}
}
