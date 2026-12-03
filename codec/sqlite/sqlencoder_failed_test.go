// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package sqlite

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
)

// a failed encoding writes nothing to the writer: the database written so far held the objects
// encoded before the error, and loaded without error with part of the model (audit H11)
func TestSQLEncoder_FailedWritesNothing(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("failed")
	ePackage.SetNsPrefix("failed")
	ePackage.SetNsURI("http://failed")
	eEnum := f.CreateEEnum()
	eEnum.SetName("E")
	a := f.CreateEEnumLiteral()
	a.SetName("a")
	a.SetLiteral("a")
	eEnum.GetELiterals().Add(a)
	eClass := f.CreateEClass()
	eClass.SetName("C")
	eAttribute := f.CreateEAttribute()
	eAttribute.SetName("e")
	eAttribute.SetEType(eEnum)
	eClass.GetEStructuralFeatures().Add(eAttribute)
	ePackage.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{eEnum, eClass}))

	// a literal of no enum: the encoding of the second root fails
	unknown := f.CreateEEnumLiteral()
	unknown.SetName("unknown")
	unknown.SetLiteral("unknown")

	for _, inMemory := range []bool{true, false} {
		eResource := ecore.NewEResourceImpl()
		eResource.SetURI(ecore.NewURI("file:///failed.sqlite"))
		first := ePackage.GetEFactoryInstance().Create(eClass)
		first.ESet(eAttribute, a)
		second := ePackage.GetEFactoryInstance().Create(eClass)
		second.ESet(eAttribute, unknown)
		eResource.GetContents().AddAll(ecore.NewImmutableEList([]any{first, second}))

		var buffer bytes.Buffer
		NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: inMemory}).EncodeResource()
		assert.False(t, eResource.GetErrors().Empty(), "in memory %v", inMemory)
		assert.Zero(t, buffer.Len(), "in memory %v: nothing written", inMemory)
	}
}
