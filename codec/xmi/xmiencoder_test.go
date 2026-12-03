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
	"os"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the options of a save of the libraries in the style of the XMI codec: the cross resource references
// are href elements and the lines are not wrapped
var xmiStyle = map[string]any{xml.OPTION_USE_ENCODED_ATTRIBUTE_STYLE: false, xml.OPTION_LINE_WIDTH: 0}

func TestXMIEncoderLibrarySimple(t *testing.T) {
	// load/save
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.simple.ecore"))
	require.NotNil(t, resource)
	result := xmiProcessor.SaveToString(resource, xmiStyle)
	// check
	bytes, err := os.ReadFile("testdata/library.simple.ecore")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(result, "\r\n", "\n"))
}

func TestXMIEncoderLibraryNoRoot(t *testing.T) {
	// load/save
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.noroot.ecore"))
	require.NotNil(t, resource)
	result := xmiProcessor.SaveToString(resource, xmiStyle)
	// check
	bytes, err := os.ReadFile("testdata/library.noroot.ecore")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(result, "\r\n", "\n"))
}

func TestXMIEncoderLibraryComplex(t *testing.T) {
	// load/save
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.complex.ecore"))
	require.NotNil(t, resource)
	result := xmiProcessor.SaveToString(resource, xmiStyle)
	// check
	bytes, err := os.ReadFile("testdata/library.complex.ecore")
	assert.Nil(t, err)
	assert.Equal(t, strings.ReplaceAll(string(bytes), "\r\n", "\n"), strings.ReplaceAll(result, "\r\n", "\n"))
}

func BenchmarkXMIEncoderLibrarySimple(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		resource := ecore.NewEResourceImpl()
		resource.SetURI(ecore.NewURI("testdata/library.simple.ecore"))
		resource.Load()

		var strbuff strings.Builder
		resource.SaveWithWriter(&strbuff, nil)
		resource = nil
	}
}

func BenchmarkXMIEncoderLibraryNoRoot(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		resource := ecore.NewEResourceImpl()
		resource.SetURI(ecore.NewURI("testdata/library.noroot.ecore"))
		resource.Load()

		var strbuff strings.Builder
		resource.SaveWithWriter(&strbuff, nil)
		resource = nil
	}
}

func TestXMIEncoderLibraryEncodedAttributeStyle(t *testing.T) {
	// load/save with the cross resource references as attributes, as EMF saves .ecore files
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.encoded.ecore"))
	require.NotNil(t, resource)
	require.True(t, resource.GetErrors().Empty())
	bytes, err := os.ReadFile("testdata/library.encoded.ecore")
	assert.Nil(t, err)
	expected := strings.ReplaceAll(string(bytes), "\r\n", "\n")
	// the default style of a .ecore resource, and with the options
	for _, options := range []map[string]any{nil, {xml.OPTION_USE_ENCODED_ATTRIBUTE_STYLE: true, xml.OPTION_LINE_WIDTH: 80}} {
		result := xmiProcessor.SaveToString(resource, options)
		assert.Equal(t, expected, strings.ReplaceAll(result, "\r\n", "\n"))
	}

	// without line width, an element on one line
	result := xmiProcessor.SaveToString(resource, map[string]any{xml.OPTION_LINE_WIDTH: 0})
	assert.Contains(t, result, `<eStructuralFeatures xsi:type="ecore:EReference" name="books" upperBound="-1" eType="#//Novel" containment="true"/>`)

	// with the options off, as href elements
	result = xmiProcessor.SaveToString(resource, xmiStyle)
	assert.Contains(t, result, `<eType xsi:type="ecore:EClass" href="library.simple.ecore#//Book"/>`)
	assert.Contains(t, result, `<eSuperTypes href="library.simple.ecore#//Book"/>`)

	// the default style of a .xmi resource is href elements
	resource.SetURI(ecore.NewURI("testdata/library.encoded.xmi"))
	result = xmiProcessor.SaveToString(resource, nil)
	assert.Contains(t, result, `<eSuperTypes href="library.simple.ecore#//Book"/>`)
}

// The contents of an annotation, a feature typed EObject, are saved with their type, as EMF saves
// them, and load back as the objects they were.
func TestXMIEncoderAnnotationContentsType(t *testing.T) {
	dir := writeDocuments(t, map[string]string{
		"notes.ecore": ecorePackage("notes", "", noteClass),
		"document.ecore": ecorePackage("document", `xmlns:notes="urn:notes" xsi:schemaLocation="urn:notes notes.ecore"`,
			`  <eAnnotations source="meta">
    <contents xsi:type="notes:Note" text="a note"/>
    <contents xsi:type="ecore:EAnnotation" source="nested"/>
  </eAnnotations>`),
	})
	resource := loadDocument(dir, "document.ecore")
	require.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))

	saved := NewProcessor().SaveToString(resource, nil)
	assert.Contains(t, saved, `<contents xsi:type="notes:Note" text="a note"/>`)
	assert.Contains(t, saved, `<contents xsi:type="ecore:EAnnotation" source="nested"/>`)

	// the saved document loads with the notes package registered, without its schema location
	resourceSet := ecore.NewEResourceSetImpl()
	notes := resource.GetResourceSet().GetPackageRegistry().GetPackage("urn:notes")
	require.NotNil(t, notes)
	resourceSet.GetPackageRegistry().RegisterPackage(notes)
	reloaded := resourceSet.CreateResource(ecore.NewURI("document.ecore"))
	reloaded.LoadWithReader(strings.NewReader(saved), nil)
	note := annotationContent(t, reloaded, 0)
	assert.Equal(t, notes, note.EClass().GetEPackage())
	assert.Equal(t, "a note", note.EGet(note.EClass().GetEStructuralFeatureFromName("text")))
	nested, _ := annotationContent(t, reloaded, 1).(ecore.EAnnotation)
	require.NotNil(t, nested)
	assert.Equal(t, "nested", nested.GetSource())
}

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

// a single root is written without xmi:XMI, as before
func TestXMIEncoder_SingleRoot(t *testing.T) {
	resource := newRootsResource()
	resource.GetContents().RemoveAt(1)
	saved := NewProcessor().SaveToString(resource, nil)
	assert.NotContains(t, saved, "xmi:XMI")
	assert.Contains(t, saved, `<ecore:EPackage xmi:version="2.0"`)
}
