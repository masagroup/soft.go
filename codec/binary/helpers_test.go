// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package binary

import (
	"fmt"
	"strings"

	"github.com/masagroup/soft.go/codec/xmi"
	"github.com/masagroup/soft.go/ecore"
)

func diagnosticError(errors ecore.EList) string {
	if errors.Empty() {
		return ""
	} else {
		return errors.Get(0).(ecore.EDiagnostic).GetMessage()
	}
}

func loadPackage(packageFileName string) ecore.EPackage {
	xmiProcessor := xmi.NewProcessor()
	eResource := xmiProcessor.Load(ecore.NewURI("testdata/" + packageFileName))
	if eResource.IsLoaded() && eResource.GetContents().Size() > 0 {
		ePackage, _ := eResource.GetContents().Get(0).(ecore.EPackage)
		return ePackage
	} else {
		return nil
	}
}

// borrowModel is a library of persons and books, Person.borrowed and Book.borrowers many to many
type borrowModel struct {
	ePackage                            ecore.EPackage
	library, person, book               ecore.EClass
	persons, books, borrowed, borrowers ecore.EReference
}

// describe returns the borrowed and borrowers lists of every person and book of library
func (m *borrowModel) describe(library ecore.EObject) string {
	var b strings.Builder
	nameOf := func(o ecore.EObject) any { return o.EGet(o.EClass().GetEStructuralFeatureFromName("name")) }
	for _, pair := range []struct{ owners, list ecore.EReference }{{m.persons, m.borrowed}, {m.books, m.borrowers}} {
		for _, owner := range library.EGet(pair.owners).(ecore.EList).ToArray() {
			o := owner.(ecore.EObject)
			fmt.Fprintf(&b, "%v.%s=[", nameOf(o), pair.list.GetName())
			for _, v := range o.EGet(pair.list).(ecore.EList).ToArray() {
				fmt.Fprintf(&b, "%v ", nameOf(v.(ecore.EObject)))
			}
			b.WriteString("] ")
		}
	}
	return b.String()
}
