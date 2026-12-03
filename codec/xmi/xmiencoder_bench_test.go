// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package xmi

import (
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
)

func BenchmarkXMIEncoderLibrarySimple(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		resource := ecore.NewEResourceImpl()
		resource.SetURI(ecore.NewURI("testdata/library.simple.ecore"))
		resource.Load()

		var strbuff strings.Builder
		resource.SaveWithWriter(&strbuff, nil)
		resource = nil
	}
}

func BenchmarkXMIEncoderLibraryNoRoot(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		resource := ecore.NewEResourceImpl()
		resource.SetURI(ecore.NewURI("testdata/library.noroot.ecore"))
		resource.Load()

		var strbuff strings.Builder
		resource.SaveWithWriter(&strbuff, nil)
		resource = nil
	}
}
