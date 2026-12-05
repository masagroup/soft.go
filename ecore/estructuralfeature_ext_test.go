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
	"github.com/stretchr/testify/require"
)

func TestEStructuralFeatureExtGetDefaultValue(t *testing.T) {
	{
		o := newEStructuralFeatureExt()
		assert.Nil(t, o.GetDefaultValue())
	}
	{
		// with a type & no literal
		o := newEStructuralFeatureExt()
		mockType := NewMockEDataType(t)
		o.SetEType(mockType)

		mockDefaultValue := NewMockEObject(t)
		mockType.EXPECT().EIsProxy().Return(false).Once()
		mockType.EXPECT().GetDefaultValue().Return(mockDefaultValue).Once()
		assert.Equal(t, mockDefaultValue, o.GetDefaultValue())
		mock.AssertExpectationsForObjects(t, mockType, mockDefaultValue)
	}
	{
		// with a type & no literal & many
		o := newEStructuralFeatureExt()
		mockType := NewMockEDataType(t)
		o.SetEType(mockType)
		o.SetUpperBound(UNBOUNDED_MULTIPLICITY)

		mockType.EXPECT().EIsProxy().Return(false).Once()
		assert.Nil(t, o.GetDefaultValue())
		mock.AssertExpectationsForObjects(t, mockType)
	}
	{
		// with a type & literal
		o := newEStructuralFeatureExt()
		mockType := NewMockEDataType(t)
		mockDefaultValue := NewMockEObject(t)
		mockPackage := NewMockEPackage(t)
		mockFactory := NewMockEFactory(t)
		o.SetEType(mockType)
		o.SetDefaultValueLiteral("defaultLiteralValue")
		mockType.EXPECT().EIsProxy().Return(false).Once()
		mockType.EXPECT().GetEPackage().Return(mockPackage).Once()
		mockType.EXPECT().IsSerializable().Return(true).Once()
		mockPackage.EXPECT().GetEFactoryInstance().Return(mockFactory).Once()
		mockFactory.EXPECT().CreateFromString(mockType, "defaultLiteralValue").Return(mockDefaultValue).Once()
		assert.Equal(t, mockDefaultValue, o.GetDefaultValue())
		mock.AssertExpectationsForObjects(t, mockType, mockDefaultValue, mockPackage, mockFactory)
	}
}

// the default value follows the data type of the feature: a type changed in the same package kept the
// default value created for the former one (port of soft.ts audit D11)
func TestEStructuralFeatureExtGetDefaultValue_TypeChanged(t *testing.T) {
	a := GetFactory().CreateEAttribute()
	a.SetEType(GetPackage().GetEInt())
	a.SetDefaultValueLiteral("1")
	assert.Equal(t, 1, a.GetDefaultValue())
	a.SetEType(GetPackage().GetEString())
	assert.Equal(t, "1", a.GetDefaultValue())
}

func TestEStructuralFeatureExtSetDefaultValue(t *testing.T) {
	{
		o := newEStructuralFeatureExt()
		assert.Panics(t, func() {
			o.SetDefaultValue(nil)
		})
	}
	{
		o := newEStructuralFeatureExt()
		mockType := NewMockEDataType(t)
		mockDefaultValue := NewMockEObject(t)
		mockPackage := NewMockEPackage(t)
		mockFactory := NewMockEFactory(t)
		o.SetEType(mockType)
		mockType.EXPECT().EIsProxy().Return(false).Once()
		mockType.EXPECT().GetEPackage().Return(mockPackage).Once()
		mockPackage.EXPECT().GetEFactoryInstance().Return(mockFactory).Once()
		mockFactory.EXPECT().ConvertToString(mockType, mockDefaultValue).Return("defaultValueLiteral").Once()
		o.SetDefaultValue(mockDefaultValue)
		mock.AssertExpectationsForObjects(t, mockType, mockDefaultValue, mockPackage, mockFactory)
	}
}

// an invalid default literal gives the default value of the data type, at each read
func TestEStructuralFeatureExt_InvalidDefaultLiteral(t *testing.T) {
	m := newFeaturesRegressionsModel()
	count := GetFactory().CreateEAttribute()
	count.SetName("count")
	count.SetEType(m.eInt)
	count.SetDefaultValueLiteral("1.5")
	m.eClass.GetEStructuralFeatures().Add(count)
	o := m.ePackage.GetEFactoryInstance().Create(m.eClass)
	require.NotPanics(t, func() { assert.Equal(t, 0, o.EGet(count)) })
	count.SetDefaultValueLiteral("7")
	assert.Equal(t, 7, o.EGet(count))
}

// the default value is read by concurrent goroutines (checked with -race)
func TestEStructuralFeatureExt_ConcurrentDefaultValue(t *testing.T) {
	m := newFeaturesRegressionsModel()
	count := GetFactory().CreateEAttribute()
	count.SetName("count")
	count.SetEType(GetPackage().GetEInt())
	count.SetDefaultValueLiteral("7")
	m.eClass.GetEStructuralFeatures().Add(count)
	o := m.ePackage.GetEFactoryInstance().Create(m.eClass)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.Equal(t, 7, o.EGet(count))
		}()
	}
	wg.Wait()
}
