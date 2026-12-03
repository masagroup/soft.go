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

	"github.com/stretchr/testify/assert"
)

// A generated container setter refuses the object itself or one of its contents as container, as
// EMF ("Recursive containment not allowed"): the containment hierarchy keeps no cycle.
func TestEAnnotationSetEModelElementRecursiveContainment(t *testing.T) {
	factory := GetFactory()
	annotation := factory.CreateEAnnotation()
	eClass := factory.CreateEClass()
	annotation.GetContents().Add(eClass)

	assert.PanicsWithValue(t, "recursive containment not allowed: the new container is contained by the object", func() {
		annotation.SetEModelElement(eClass)
	})
	assert.Nil(t, annotation.GetEModelElement())
	assert.Equal(t, annotation, eClass.EContainer())

	// another model element is a valid container
	other := factory.CreateEClass()
	annotation.SetEModelElement(other)
	assert.Equal(t, other, annotation.GetEModelElement())
	assert.True(t, other.GetEAnnotations().Contains(annotation))
}
