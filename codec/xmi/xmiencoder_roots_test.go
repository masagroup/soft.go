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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRootsResource returns a resource holding two packages, the class B of the second extending
// the class A of the first
func newRootsResource() ecore.EResource {
	f := ecore.GetFactory()
	newPackage := func(name string, className string) (ecore.EPackage, ecore.EClass) {
		ePackage := f.CreateEPackage()
		ePackage.SetName(name)
		ePackage.SetNsURI("urn:" + name)
		ePackage.SetNsPrefix(name)
		eClass := f.CreateEClass()
		eClass.SetName(className)
		ePackage.GetEClassifiers().Add(eClass)
		return ePackage, eClass
	}
	p1, a := newPackage("p1", "A")
	p2, b := newPackage("p2", "B")
	b.GetESuperTypes().Add(a)
	resource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///roots.xmi"))
	resource.GetContents().Add(p1)
	resource.GetContents().Add(p2)
	return resource
}

// requireRoots checks that resource holds the two packages of newRootsResource, B extending A
func requireRoots(t *testing.T, resource ecore.EResource) {
	require.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	require.Equal(t, 2, resource.GetContents().Size())
	p1 := resource.GetContents().Get(0).(ecore.EPackage)
	p2 := resource.GetContents().Get(1).(ecore.EPackage)
	assert.Equal(t, "p1", p1.GetName())
	assert.Equal(t, "p2", p2.GetName())
	b := p2.GetEClassifier("B").(ecore.EClass)
	require.Equal(t, 1, b.GetESuperTypes().Size())
	assert.Equal(t, p1.GetEClassifier("A"), b.GetESuperTypes().Get(0))
}

// a resource with several roots is written in xmi:XMI, and read back with every root: the second
// root was lost (audit F05)
func TestXMIEncoder_SeveralRoots(t *testing.T) {
	resource := newRootsResource()
	saved := NewProcessor().SaveToString(resource, nil)
	require.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, strings.HasPrefix(strings.SplitN(saved, "\n", 2)[1], `<xmi:XMI xmi:version="2.0"`), saved)
	assert.Contains(t, saved, `<ecore:EPackage name="p1"`)
	assert.Contains(t, saved, `<ecore:EPackage name="p2"`)
	assert.True(t, strings.HasSuffix(strings.TrimSpace(saved), "</xmi:XMI>"), saved)

	decoded := NewProcessor().LoadWithReader(strings.NewReader(saved), nil)
	requireRoots(t, decoded)
}

// a document written by EMF with several roots in xmi:XMI loads with no error: the decoder
// reported the xmi package not found
func TestXMIDecoder_XMIElement(t *testing.T) {
	document := `<?xml version="1.0" encoding="UTF-8"?>
<xmi:XMI xmi:version="2.0" xmlns:xmi="http://www.omg.org/XMI" xmlns:ecore="http://www.eclipse.org/emf/2002/Ecore">
  <ecore:EPackage name="p1" nsURI="urn:p1" nsPrefix="p1">
    <eClassifiers xsi:type="ecore:EClass" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="A"/>
  </ecore:EPackage>
  <ecore:EPackage name="p2" nsURI="urn:p2" nsPrefix="p2">
    <eClassifiers xsi:type="ecore:EClass" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="B" eSuperTypes="/0/A"/>
  </ecore:EPackage>
</xmi:XMI>`
	requireRoots(t, NewProcessor().LoadWithReader(strings.NewReader(document), nil))
}

// a single root is written without xmi:XMI, as before
func TestXMIEncoder_SingleRoot(t *testing.T) {
	resource := newRootsResource()
	resource.GetContents().RemoveAt(1)
	saved := NewProcessor().SaveToString(resource, nil)
	assert.NotContains(t, saved, "xmi:XMI")
	assert.Contains(t, saved, `<ecore:EPackage xmi:version="2.0"`)
}
