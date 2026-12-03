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

func TestEClassifierExtClassifierID(t *testing.T) {
	c := newEClassifierExt()
	assert.Equal(t, -1, c.GetClassifierID())

	mockPackage := NewMockEPackage(t)
	mockClassifiers := NewMockEList(t)
	c.ESetInternalContainer(mockPackage, ECLASSIFIER__EPACKAGE)
	mockPackage.EXPECT().GetEClassifiers().Return(mockClassifiers).Once()
	mockPackage.EXPECT().EIsProxy().Return(false).Once()
	mockClassifiers.EXPECT().IndexOf(c).Return(0).Once()
	assert.Equal(t, 0, c.GetClassifierID())
	mock.AssertExpectationsForObjects(t, mockPackage, mockClassifiers)
}

func TestEClassifierExtGetDefaultValue(t *testing.T) {
	c := newEClassifierExt()
	assert.Nil(t, c.GetDefaultValue())
}

// The classifiers of a dynamic package compute their ID at the first read: concurrent first
// readers do not race, and all read the index of the classifier (audit C08).
func TestEClassifierExtClassifierIDConcurrentReaders(t *testing.T) {
	ePackage := newEPackageExt()
	for range 4 {
		ePackage.GetEClassifiers().Add(newEClassExt())
	}
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			for i, eClassifier := range ePackage.GetEClassifiers().ToArray() {
				assert.Equal(t, i, eClassifier.(EClassifier).GetClassifierID())
			}
		})
	}
	group.Wait()
}

func TestEClassifierExtSetClassifierID(t *testing.T) {
	c := newEClassifierExt()
	assert.False(t, c.EIsSetFromID(ECLASSIFIER__CLASSIFIER_ID))
	c.SetClassifierID(3)
	assert.Equal(t, 3, c.GetClassifierID())
	assert.True(t, c.EIsSetFromID(ECLASSIFIER__CLASSIFIER_ID))
	c.EUnsetFromID(ECLASSIFIER__CLASSIFIER_ID)
	assert.False(t, c.EIsSetFromID(ECLASSIFIER__CLASSIFIER_ID))
	assert.Equal(t, -1, c.GetClassifierID())

	mockAdapter := NewMockEAdapter(t)
	mockAdapter.EXPECT().SetTarget(c).Once()
	c.EAdapters().Add(mockAdapter)
	mockAdapter.EXPECT().NotifyChanged(mock.MatchedBy(func(n ENotification) bool {
		return n.GetEventType() == SET && n.GetOldValue() == -1 && n.GetNewValue() == 2
	})).Once()
	c.SetClassifierID(2)
	assert.Equal(t, 2, c.EGetFromID(ECLASSIFIER__CLASSIFIER_ID, true))
}
