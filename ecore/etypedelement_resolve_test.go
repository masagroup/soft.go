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
)

// the proxy type of an attribute is resolved by concurrent readers: GetEType wrote the type it
// resolved while the others read it, a data race the race detector reports, on a metamodel read by
// many goroutines once loaded
func TestETypedElement_GetETypeResolvedConcurrently(t *testing.T) {
	for range 20 {
		proxy := GetFactory().CreateEDataType()
		proxy.(EObjectInternal).ESetProxyURI(NewURI("http://www.eclipse.org/emf/2002/Ecore#//EString"))
		attribute := GetFactory().CreateEAttribute()
		attribute.SetName("name")
		attribute.SetEType(proxy)

		types := make([]EClassifier, 8)
		var group sync.WaitGroup
		for g := range types {
			group.Go(func() {
				types[g] = attribute.GetEType()
				_ = attribute.(EObjectInternal).EGetFromID(ETYPED_ELEMENT__ETYPE, false)
				_ = attribute.(EObjectInternal).EIsSetFromID(ETYPED_ELEMENT__ETYPE)
			})
		}
		group.Wait()
		for _, eType := range types {
			assert.Same(t, GetPackage().GetEString(), eType)
		}
		assert.Same(t, GetPackage().GetEString(), attribute.(EObjectInternal).EGetFromID(ETYPED_ELEMENT__ETYPE, false))
		assert.True(t, attribute.IsSetEType())
	}
}
