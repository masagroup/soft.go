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

// a fragment that designates no object finds none, and a proxy with such a fragment stays a proxy:
// each one panicked in the getter that resolved the proxy, far from the load (audit A04/D03)
func TestEObject_MalformedFragment(t *testing.T) {
	eClass, children, refs := newDynamicManyClasses()
	tags := GetFactory().CreateEAttribute()
	tags.SetName("tags")
	tags.SetEType(GetPackage().GetEString())
	tags.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(tags)
	eFactory := eClass.GetEPackage().GetEFactoryInstance()

	rs := NewEResourceSetImpl()
	target := eFactory.Create(eClass)
	target.EGet(children).(EList).Add(eFactory.Create(eClass))
	target.EGet(tags).(EList).Add("x")
	targetResource := rs.CreateResource(NewURI("target.xml"))
	targetResource.GetContents().Add(target)
	require.NotNil(t, targetResource.GetEObject("//@children.0"))

	for _, fragment := range []string{
		"//@nofeature",
		"//@nofeature.0",
		"//@children.-1",
		"//@children.x",
		"//@children.١", // a Unicode digit: Atoi refuses it, it read position 0
		"//@tags.0",     // a many attribute: its values are not objects
		"//children.0",  // no '@'
		"//",
		"/0/@children.0/",
	} {
		t.Run(fragment, func(t *testing.T) {
			require.NotPanics(t, func() { assert.Nil(t, targetResource.GetEObject(fragment)) })

			source := eFactory.Create(eClass)
			proxy := eFactory.Create(eClass).(EObjectInternal)
			proxy.ESetProxyURI(NewURI("target.xml#" + fragment))
			source.EGet(refs).(EList).Add(proxy)
			rs.CreateResource(NewURI("source.xml")).GetContents().Add(source)
			require.NotPanics(t, func() { assert.Same(t, proxy, source.EGet(refs).(EList).Get(0)) })
		})
	}
}
