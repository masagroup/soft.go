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
	"path/filepath"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestXMIDecoderLibrarySimple(t *testing.T) {
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.simple.ecore"))
	require.NotNil(t, resource)
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))

	contents := resource.GetContents()
	assert.Equal(t, 1, contents.Size())

	ePackage, _ := contents.Get(0).(ecore.EPackage)
	assert.NotNil(t, ePackage)
	assert.Equal(t, "library", ePackage.GetName())
	assert.Equal(t, "lib", ePackage.GetNsPrefix())
	assert.Equal(t, "http:///org/eclipse/emf/examples/library/library.simple.ecore/1.0.0", ePackage.GetNsURI())

	eClassifiers := ePackage.GetEClassifiers()
	assert.Equal(t, 2, eClassifiers.Size())

	eLibrary, _ := eClassifiers.Get(0).(ecore.EClassifier)
	assert.NotNil(t, eLibrary)
	assert.Equal(t, "Library", eLibrary.GetName())

	eLibraryClass, _ := eLibrary.(ecore.EClass)
	assert.NotNil(t, eLibraryClass)
	assert.Equal(t, 3, eLibraryClass.GetFeatureCount())

	eOwnerFeature := eLibraryClass.GetEStructuralFeature(0)
	assert.Equal(t, "owner", eOwnerFeature.GetName())
	eOwnerAttribute, _ := eOwnerFeature.(ecore.EAttribute)
	assert.NotNil(t, eOwnerAttribute)
	eOwnerAttributeType := eOwnerAttribute.GetEAttributeType()
	assert.Equal(t, "EString", eOwnerAttributeType.GetName())

	eLocationFeature := eLibraryClass.GetEStructuralFeature(1)
	assert.Equal(t, "location", eLocationFeature.GetName())
	eLocationAttribute, _ := eLocationFeature.(ecore.EAttribute)
	assert.NotNil(t, eLocationAttribute)
	eLocationType := eLocationAttribute.GetEAttributeType()
	assert.NotNil(t, eLocationType)

	eBooksFeature := eLibraryClass.GetEStructuralFeature(2)
	assert.Equal(t, "books", eBooksFeature.GetName())
	eBooksReference, _ := eBooksFeature.(ecore.EReference)
	assert.NotNil(t, eBooksReference)

	eBook := eClassifiers.Get(1).(ecore.EClassifier)
	assert.NotNil(t, eBook)
	assert.Equal(t, "Book", eBook.GetName())
	eBookClass, _ := eBook.(ecore.EClass)
	assert.NotNil(t, eBookClass)
	assert.Equal(t, 2, eBookClass.GetFeatureCount())

	eNameFeature := eBookClass.GetEStructuralFeature(0)
	assert.Equal(t, "name", eNameFeature.GetName())
	eNameAttribute, _ := eNameFeature.(ecore.EAttribute)
	assert.NotNil(t, eNameAttribute)

	eISBNFeature := eBookClass.GetEStructuralFeature(1)
	assert.Equal(t, "isbn", eISBNFeature.GetName())
	eISBNAttribute, _ := eISBNFeature.(ecore.EAttribute)
	assert.NotNil(t, eISBNAttribute)

	// check resolved reference
	assert.Equal(t, eBookClass, eBooksReference.GetEReferenceType())
}

func TestXMIDecoderLibraryNoRoot(t *testing.T) {
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.noroot.ecore"))
	require.NotNil(t, resource)
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))

	contents := resource.GetContents()
	assert.Equal(t, 1, contents.Size())

	ePackage, _ := contents.Get(0).(ecore.EPackage)
	assert.NotNil(t, ePackage)

	eClassifiers := ePackage.GetEClassifiers()
	eBook, _ := eClassifiers.Get(0).(ecore.EClassifier)
	assert.NotNil(t, eBook)
	assert.Equal(t, "Book", eBook.GetName())

	eBookClass, _ := eBook.(ecore.EClass)
	assert.NotNil(t, eBookClass)
	superTypes := eBookClass.GetESuperTypes()
	assert.Equal(t, 1, superTypes.Size())
	eCirculationItemClass := superTypes.Get(0).(ecore.EClass)
	assert.Equal(t, "CirculatingItem", eCirculationItemClass.GetName())

	eWriter, _ := eClassifiers.Get(2).(ecore.EClass)
	assert.NotNil(t, eWriter)
	assert.False(t, eWriter.GetEAnnotations().Empty())
	eAnnotation := eWriter.GetEAnnotation("http://net.masagroup/soft/2019/GenGo")
	assert.NotNil(t, eAnnotation)
	assert.Equal(t, "true", eAnnotation.GetDetails().GetValue("extension"))
}

func TestXMIDecoderLibraryComplex(t *testing.T) {
	xmiProcessor := NewProcessor()
	resource := xmiProcessor.Load(ecore.NewURI("testdata/library.complex.ecore"))
	require.NotNil(t, resource)
	assert.True(t, resource.IsLoaded())
	assert.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	assert.True(t, resource.GetWarnings().Empty(), diagnosticError(resource.GetWarnings()))

	contents := resource.GetContents()
	assert.Equal(t, 1, contents.Size())

	ePackage, _ := contents.Get(0).(ecore.EPackage)
	assert.NotNil(t, ePackage)

	eClassifiers := ePackage.GetEClassifiers()
	eDocumentRootClass, _ := eClassifiers.Get(0).(ecore.EClass)
	assert.NotNil(t, eDocumentRootClass)

	eXMNLSPrefixFeature, _ := eDocumentRootClass.GetEStructuralFeatureFromName("xMLNSPrefixMap").(ecore.EReference)
	assert.NotNil(t, eXMNLSPrefixFeature)

	eType := eXMNLSPrefixFeature.GetEType()
	assert.NotNil(t, eType)
	assert.Equal(t, "EStringToStringMapEntry", eType.GetName())
	assert.False(t, eType.EIsProxy())
}

// cyclePackage is a package of the classes A, B and C, with the super types given by class
func cyclePackage(superTypes map[string]string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<ecore:EPackage xmi:version="2.0" xmlns:xmi="http://www.omg.org/XMI" xmlns:ecore="http://www.eclipse.org/emf/2002/Ecore" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" name="cycle" nsURI="http://example.com/cycle" nsPrefix="cycle">
`)
	for _, name := range []string{"A", "B", "C"} {
		b.WriteString(`  <eClassifiers xsi:type="ecore:EClass" name="` + name + `"`)
		if supers := superTypes[name]; supers != "" {
			b.WriteString(` eSuperTypes="` + supers + `"`)
		}
		b.WriteString(`>
    <eStructuralFeatures xsi:type="ecore:EAttribute" name="` + strings.ToLower(name) + `">
      <eType xsi:type="ecore:EDataType" href="http://www.eclipse.org/emf/2002/Ecore#//EString"/>
    </eStructuralFeatures>
  </eClassifiers>
`)
	}
	b.WriteString("</ecore:EPackage>\n")
	return b.String()
}

// a package whose super types close a cycle loads with an error, without recursing without end
func TestXMIDecoder_SuperTypesCycle(t *testing.T) {
	for name, superTypes := range map[string]map[string]string{
		"self":             {"A": "#//A"},
		"two classes":      {"A": "#//B", "B": "#//A"},
		"forward and back": {"B": "#//C", "C": "#//B"},
		"three classes":    {"A": "#//B", "B": "#//C", "C": "#//A"},
		"above a cycle":    {"A": "#//B", "B": "#//A", "C": "#//A"},
	} {
		t.Run(name, func(t *testing.T) {
			resource := NewProcessor().LoadWithReader(strings.NewReader(cyclePackage(superTypes)), nil)
			require.NotNil(t, resource)
			require.Equal(t, 1, resource.GetErrors().Size(), diagnosticError(resource.GetErrors()))
			assert.Contains(t, resource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "cycle of super types")
		})
	}
}

// a hierarchy without cycle, diamond included, loads without error
func TestXMIDecoder_SuperTypesDiamond(t *testing.T) {
	resource := NewProcessor().LoadWithReader(strings.NewReader(cyclePackage(map[string]string{"B": "#//A", "C": "#//A #//B"})), nil)
	require.NotNil(t, resource)
	require.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	c := resource.GetContents().Get(0).(ecore.EPackage).GetEClassifier("C").(ecore.EClass)
	assert.Equal(t, 3, c.GetEAllAttributes().Size())
}

// an xmi resource whose objects have ids (EMF's xmi:id) references them by id
func TestXMIDecoder_XMIIDs(t *testing.T) {
	doc := `<?xml version="1.0" encoding="UTF-8"?>
<ecore:EPackage xmi:version="2.0" xmlns:xmi="http://www.omg.org/XMI" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" xmlns:ecore="http://www.eclipse.org/emf/2002/Ecore" xmi:id="_p" name="p">
  <eClassifiers xsi:type="ecore:EClass" xmi:id="_a" name="A" eSuperTypes="_b"/>
  <eClassifiers xsi:type="ecore:EClass" xmi:id="_b" name="B"/>
</ecore:EPackage>`
	// an id manager of string ids, which registers the xmi ids
	newStringIDManager := func() ecore.EObjectIDManager {
		return ecore.NewUniqueIDManager(
			func() string { return "" },
			func(id string) bool { return id != "" },
			func(id any) (string, error) { s, _ := id.(string); return s, nil },
			func(string) {})
	}
	for name, withIDManager := range map[string]bool{"without id manager": false, "with id manager": true} {
		r := ecore.NewEResourceImpl()
		r.SetURI(ecore.NewURI("file:///p.ecore"))
		if withIDManager {
			r.SetObjectIDManager(newStringIDManager())
		}
		NewDecoder(r, strings.NewReader(doc), nil).DecodeResource()
		require.True(t, r.GetErrors().Empty(), name)
		ePackage := r.GetContents().Get(0).(ecore.EPackage)
		a := ePackage.GetEClassifier("A").(ecore.EClass)
		b := ePackage.GetEClassifier("B").(ecore.EClass)
		assert.Equal(t, []any{b}, a.GetESuperTypes().ToArray(), name)
		if manager := r.GetObjectIDManager(); manager != nil {
			assert.Equal(t, "_b", manager.GetID(b), name)
		}
	}
}

// DecodeObject reads the output of EncodeObject of an object in no resource, whose references to
// its own tree are fragment paths: they were unresolved references (audit F11)
func TestXMIDecoder_DecodeObjectReferences(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("p")
	ePackage.SetNsURI("urn:p")
	ePackage.SetNsPrefix("p")
	a := f.CreateEClass()
	a.SetName("A")
	b := f.CreateEClass()
	b.SetName("B")
	ePackage.GetEClassifiers().Add(a)
	ePackage.GetEClassifiers().Add(b)
	b.GetESuperTypes().Add(a)

	var w strings.Builder
	require.NoError(t, NewEncoder(ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///p.ecore")), &w, nil).EncodeObject(ePackage))
	decoded, err := NewDecoder(ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///p.ecore")), strings.NewReader(w.String()), nil).DecodeObject()
	require.NoError(t, err, w.String())
	decodedPackage := decoded.(ecore.EPackage)
	decodedA := decodedPackage.GetEClassifier("A")
	decodedB := decodedPackage.GetEClassifier("B").(ecore.EClass)
	require.NotNil(t, decodedA)
	assert.Equal(t, []any{decodedA}, decodedB.GetESuperTypes().ToArray())
}

// A package named by xsi:schemaLocation loads from its location, relative to the document, when the
// registry does not know its namespace, and is registered in the registry of the resource set.
func TestXMIDecoderSchemaLocation(t *testing.T) {
	dir := writeDocuments(t, map[string]string{
		"notes.ecore": ecorePackage("notes", "", noteClass),
		"document.ecore": ecorePackage("document", `xmlns:notes="urn:notes" xsi:schemaLocation="urn:notes notes.ecore"`,
			`  <eAnnotations source="meta"><contents xsi:type="notes:Note" text="a note"/></eAnnotations>`),
	})
	resource := loadDocument(dir, "document.ecore")
	note := annotationContent(t, resource, 0)
	assert.Equal(t, "Note", note.EClass().GetName())
	assert.Equal(t, "a note", note.EGet(note.EClass().GetEStructuralFeatureFromName("text")))

	resourceSet := resource.GetResourceSet()
	notes := resourceSet.GetPackageRegistry().GetPackage("urn:notes")
	require.NotNil(t, notes)
	assert.Equal(t, note.EClass().GetEPackage(), notes)
	assert.Equal(t, 2, resourceSet.GetResources().Size())
}

// The package of a schema location loads with its own schema locations.
func TestXMIDecoderSchemaLocationChained(t *testing.T) {
	dir := writeDocuments(t, map[string]string{
		"c.ecore": ecorePackage("c", "", noteClass),
		"b.ecore": ecorePackage("b", `xmlns:c="urn:c" xsi:schemaLocation="urn:c c.ecore"`, noteClass+`
  <eAnnotations source="meta"><contents xsi:type="c:Note" text="in b"/></eAnnotations>`),
		"a.ecore": ecorePackage("a", `xmlns:b="urn:b" xsi:schemaLocation="urn:b b.ecore"`,
			`  <eAnnotations source="meta"><contents xsi:type="b:Note" text="in a"/></eAnnotations>`),
	})
	resource := loadDocument(dir, "a.ecore")
	note := annotationContent(t, resource, 0)
	assert.Equal(t, "urn:b", note.EClass().GetEPackage().GetNsURI())

	b := resource.GetResourceSet().GetResource(ecore.CreateFileURI(filepath.Join(dir, "b.ecore")), false)
	require.NotNil(t, b)
	assert.Equal(t, "urn:c", annotationContent(t, b, 0).EClass().GetEPackage().GetNsURI())
}

// Two packages naming each other in xsi:schemaLocation load once each: the package being loaded is
// the one of the cycle.
func TestXMIDecoderSchemaLocationCycle(t *testing.T) {
	dir := writeDocuments(t, map[string]string{
		"a.ecore": ecorePackage("a", `xmlns:b="urn:b" xsi:schemaLocation="urn:b b.ecore"`, noteClass+`
  <eAnnotations source="meta"><contents xsi:type="b:Note" text="in a"/></eAnnotations>`),
		"b.ecore": ecorePackage("b", `xmlns:a="urn:a" xsi:schemaLocation="urn:a a.ecore"`, noteClass+`
  <eAnnotations source="meta"><contents xsi:type="a:Note" text="in b"/></eAnnotations>`),
	})
	resource := loadDocument(dir, "a.ecore")
	a := resource.GetContents().Get(0).(ecore.EPackage)
	note := annotationContent(t, resource, 0)
	assert.Equal(t, "urn:b", note.EClass().GetEPackage().GetNsURI())

	resourceSet := resource.GetResourceSet()
	assert.Equal(t, 2, resourceSet.GetResources().Size())
	b := resourceSet.GetResource(ecore.CreateFileURI(filepath.Join(dir, "b.ecore")), false)
	require.NotNil(t, b)
	assert.Equal(t, a, annotationContent(t, b, 0).EClass().GetEPackage())
}

// A schema location that does not load leaves the namespace unknown, the diagnostic naming the
// location, and is not kept in the resource set.
func TestXMIDecoderSchemaLocationMissing(t *testing.T) {
	dir := writeDocuments(t, map[string]string{
		"document.ecore": ecorePackage("document", `xmlns:notes="urn:notes" xsi:schemaLocation="urn:notes gone.ecore"`,
			`  <eAnnotations source="meta"><contents xsi:type="notes:Note" text="a note"/></eAnnotations>`),
	})
	resource := loadDocument(dir, "document.ecore")
	require.False(t, resource.GetErrors().Empty())
	message := diagnosticError(resource.GetErrors())
	assert.Contains(t, message, "Package {'notes'='urn:notes'} not found")
	assert.Contains(t, message, "gone.ecore")
	assert.Equal(t, 1, resource.GetResourceSet().GetResources().Size())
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
