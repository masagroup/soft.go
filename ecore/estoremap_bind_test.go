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
	"github.com/stretchr/testify/require"
)

// a map of a store object read before the object is added to a store writes to the store: it was
// not bound, and its entries were lost (audit E03)
func TestEStoreEObject_MapBoundToStore(t *testing.T) {
	eClass := GetFactory().CreateEClass()
	eClass.SetName("Annotated")
	details := GetFactory().CreateEReference()
	details.SetName("details")
	details.SetEType(GetPackage().GetEStringToStringMapEntry())
	details.SetContainment(true)
	details.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(details)

	for _, cache := range []bool{true, false} {
		t.Run(map[bool]string{true: "cache", false: "no cache"}[cache], func(t *testing.T) {
			o := NewEStoreEObjectImpl(cache)
			o.SetEClass(eClass)
			// read before the object is in a store: the store gets the values of the object
			// before it is bound, as a database writes the object
			m := o.EGet(details).(EMap)

			store := newHybridTestStore()
			o.SetEStore(store)
			storeMap, _ := m.(*EStoreMap)
			require.NotNil(t, storeMap)
			assert.Same(t, store, storeMap.GetEStore())

			m.Put("after", "2")
			entries := store.ToArray(o, details)
			require.Len(t, entries, 1)
			assert.Equal(t, "after", entries[0].(EMapEntry).GetKey())
			assert.Equal(t, "2", m.GetValue("after"))
		})
	}
}
