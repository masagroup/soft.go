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
)

func TestEModelElementGetAnnotation(t *testing.T) {
	m := newEModelElementExt()
	a1 := NewMockEAnnotation(t)
	a1.EXPECT().EInverseAdd(m, EANNOTATION__EMODEL_ELEMENT, GetPackage().GetEAnnotationClass(), nil).Return(nil)
	a1.EXPECT().GetSource().Return("a1")
	a2 := NewMockEAnnotation(t)
	a2.EXPECT().EInverseAdd(m, EANNOTATION__EMODEL_ELEMENT, GetPackage().GetEAnnotationClass(), nil).Return(nil)
	a2.EXPECT().GetSource().Return("a2")
	m.GetEAnnotations().Add(a1)
	m.GetEAnnotations().Add(a2)
	assert.Equal(t, a2, m.GetEAnnotation("a2"))
	assert.Equal(t, nil, m.GetEAnnotation("a"))
	mock.AssertExpectationsForObjects(t, a1, a2)
}

// The annotations of a model element are created at the first access: concurrent first readers
// do not race, and all read the one list (audit C12).
func TestEModelElementExtAnnotationsConcurrentReaders(t *testing.T) {
	e := newEDataTypeExt()
	lists := make(chan EList, 8)
	var group sync.WaitGroup
	for range cap(lists) {
		group.Go(func() {
			assert.Nil(t, e.GetEAnnotation("source"))
			lists <- e.GetEAnnotations()
			assert.Nil(t, e.GetEAnnotation("source"))
		})
	}
	group.Wait()
	close(lists)
	want := <-lists
	for l := range lists {
		assert.Same(t, want, l)
	}
}

func TestEModelElementExtAnnotationsIsSet(t *testing.T) {
	e := newEModelElementExt()
	assert.False(t, e.EIsSetFromID(EMODEL_ELEMENT__EANNOTATIONS))
	assert.Equal(t, 0, e.GetEAnnotations().Size())
	assert.False(t, e.EIsSetFromID(EMODEL_ELEMENT__EANNOTATIONS))
	a := newEAnnotationImpl()
	a.SetSource("source")
	e.GetEAnnotations().Add(a)
	assert.True(t, e.EIsSetFromID(EMODEL_ELEMENT__EANNOTATIONS))
	assert.Same(t, a, e.GetEAnnotation("source"))
	assert.Equal(t, e.GetEAnnotations(), e.EGetFromID(EMODEL_ELEMENT__EANNOTATIONS, true))
	e.EUnsetFromID(EMODEL_ELEMENT__EANNOTATIONS)
	assert.Nil(t, e.GetEAnnotation("source"))
}
