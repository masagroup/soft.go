// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package xml

import (
	"fmt"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
)

func diagnosticError(errors ecore.EList) string {
	if errors.Empty() {
		return ""
	} else {
		return errors.Get(0).(ecore.EDiagnostic).GetMessage()
	}
}

// libraryModel is a dynamic model covering the feature kinds of the codec: containments, single
// and many references, with and without opposite, unsettable features and an abstract type.
type libraryModel struct {
	ePackage  ecore.EPackage
	named     ecore.EClass
	library   ecore.EClass
	book      ecore.EClass
	novel     ecore.EClass
	writer    ecore.EClass
	name      ecore.EAttribute
	pages     ecore.EAttribute
	tags      ecore.EAttribute
	nick      ecore.EAttribute
	books     ecore.EReference
	writers   ecore.EReference
	main      ecore.EReference
	optional  ecore.EReference
	best      ecore.EReference
	favorites ecore.EReference
	any       ecore.EReference
	maybe     ecore.EReference
	others    ecore.EReference
	author    ecore.EReference
	written   ecore.EReference
}

func newLibraryModel() *libraryModel {
	f := ecore.GetFactory()
	ecorePackage := ecore.GetPackage()
	m := &libraryModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("lib")
	m.ePackage.SetNsURI("http://lib")
	m.ePackage.SetNsPrefix("lib")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())

	newClass := func(name string, superTypes ...ecore.EClass) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		for _, superType := range superTypes {
			eClass.GetESuperTypes().Add(superType)
		}
		m.ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newAttribute := func(eClass ecore.EClass, name string, eType ecore.EDataType) ecore.EAttribute {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(eType)
		eClass.GetEStructuralFeatures().Add(eAttribute)
		return eAttribute
	}
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass, containment bool, many bool) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(containment)
		if many {
			eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}

	m.named = newClass("Named")
	m.named.SetAbstract(true)
	m.name = newAttribute(m.named, "name", ecorePackage.GetEString())
	m.book = newClass("Book", m.named)
	m.pages = newAttribute(m.book, "pages", ecorePackage.GetEInt())
	m.novel = newClass("Novel", m.book)
	m.writer = newClass("Writer", m.named)
	m.library = newClass("Library", m.named)
	m.tags = newAttribute(m.library, "tags", ecorePackage.GetEString())
	m.tags.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	m.nick = newAttribute(m.library, "nick", ecorePackage.GetEString())
	m.nick.SetUnsettable(true)
	m.books = newReference(m.library, "books", m.book, true, true)
	m.writers = newReference(m.library, "writers", m.writer, true, true)
	m.main = newReference(m.library, "main", m.writer, true, false)
	m.optional = newReference(m.library, "optional", m.writer, true, false)
	m.optional.SetUnsettable(true)
	m.best = newReference(m.library, "best", m.book, false, false)
	m.favorites = newReference(m.library, "favorites", m.book, false, true)
	m.any = newReference(m.library, "any", m.named, false, false)
	m.maybe = newReference(m.library, "maybe", m.book, false, false)
	m.maybe.SetUnsettable(true)
	m.others = newReference(m.library, "others", m.book, false, true)
	m.others.SetUnsettable(true)
	m.author = newReference(m.book, "author", m.writer, false, false)
	m.written = newReference(m.writer, "books", m.book, false, true)
	m.author.SetEOpposite(m.written)
	m.written.SetEOpposite(m.author)
	return m
}

func (m *libraryModel) create(eClass ecore.EClass, name string) ecore.EObject {
	eObject := m.ePackage.GetEFactoryInstance().Create(eClass)
	eObject.ESet(m.name, name)
	return eObject
}

func (m *libraryModel) newResourceSet() ecore.EResourceSet {
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(m.ePackage)
	return rs
}

type longListModel struct {
	pkg   ecore.EPackage
	items ecore.EReference
	name  ecore.EAttribute
}

func (m *longListModel) load(tb testing.TB, document string) ecore.EList {
	processor := NewProcessor(ProcessorPackages([]ecore.EPackage{m.pkg}))
	resource := processor.GetResourceSet().CreateResource(ecore.NewURI("long.xml"))
	resource.LoadWithReader(strings.NewReader(document), nil)
	require.True(tb, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	return resource.GetContents().Get(0).(ecore.EObject).EGet(m.items).(ecore.EList)
}

type tagListModel struct {
	pkg  ecore.EPackage
	tags ecore.EAttribute
}

func (m *tagListModel) load(tb testing.TB, document string) ecore.EList {
	processor := NewProcessor(ProcessorPackages([]ecore.EPackage{m.pkg}))
	resource := processor.GetResourceSet().CreateResource(ecore.NewURI("tags.xml"))
	resource.LoadWithReader(strings.NewReader(document), nil)
	require.True(tb, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	return resource.GetContents().Get(0).(ecore.EObject).EGet(m.tags).(ecore.EList)
}

// decodeWithErrors decodes document in a new resource of m and returns it, whatever its errors
func decodeWithErrors(t *testing.T, m *libraryModel, document string, options map[string]any) ecore.EResource {
	t.Helper()
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("file:///decoded.xml"))
	require.NotPanics(t, func() {
		NewDecoder(eResource, strings.NewReader(document), options).DecodeResource()
	})
	return eResource
}

// names returns the names of the objects of a list of the library model
func names(m *libraryModel, value any) []string {
	result := []string{}
	for _, eObject := range value.(ecore.EList).ToArray() {
		result = append(result, fmt.Sprint(eObject.(ecore.EObject).EGet(m.name)))
	}
	return result
}

// floatModel is a dynamic model with single and many float attributes.
type floatModel struct {
	ePackage ecore.EPackage
	sample   ecore.EClass
	d1       ecore.EAttribute
	d2       ecore.EAttribute
	d3       ecore.EAttribute
	f1       ecore.EAttribute
	finite   ecore.EAttribute
	label    ecore.EAttribute
	ds       ecore.EAttribute
}

func newFloatModel() *floatModel {
	f := ecore.GetFactory()
	ecorePackage := ecore.GetPackage()
	m := &floatModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("floats")
	m.ePackage.SetNsURI("http://floats")
	m.ePackage.SetNsPrefix("floats")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	m.sample = f.CreateEClass()
	m.sample.SetName("Sample")
	m.ePackage.GetEClassifiers().Add(m.sample)
	newAttribute := func(name string, eType ecore.EDataType) ecore.EAttribute {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(eType)
		m.sample.GetEStructuralFeatures().Add(eAttribute)
		return eAttribute
	}
	m.d1 = newAttribute("d1", ecorePackage.GetEDouble())
	m.d2 = newAttribute("d2", ecorePackage.GetEDouble())
	m.d3 = newAttribute("d3", ecorePackage.GetEDouble())
	m.f1 = newAttribute("f1", ecorePackage.GetEFloat())
	m.finite = newAttribute("finite", ecorePackage.GetEDouble())
	m.label = newAttribute("label", ecorePackage.GetEString())
	m.ds = newAttribute("ds", ecorePackage.GetEDouble())
	m.ds.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	return m
}

func (m *floatModel) newResource() ecore.EResource {
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(m.ePackage)
	return rs.CreateResource(ecore.NewURI("floats.xml"))
}

type kindsModel struct {
	pkg                            ecore.EPackage
	root, target, note             ecore.EClass
	ref, refs, children, notes     ecore.EReference
	targetName, noteText, category ecore.EAttribute
}

func (m *kindsModel) roundTrip(t *testing.T, root ecore.EObject) (string, ecore.EObject) {
	t.Helper()
	processor := NewProcessor(ProcessorPackages([]ecore.EPackage{m.pkg}))
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData()}
	resource := processor.GetResourceSet().CreateResource(ecore.NewURI("root.xml"))
	resource.GetContents().Add(root)
	encoded := processor.SaveToString(resource, options)
	require.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	reloaded := processor.GetResourceSet().CreateResource(ecore.NewURI("reloaded.xml"))
	reloaded.LoadWithReader(strings.NewReader(encoded), options)
	require.True(t, reloaded.GetErrors().Empty(), diagnosticError(reloaded.GetErrors()))
	require.Equal(t, 1, reloaded.GetContents().Size())
	return encoded, reloaded.GetContents().Get(0).(ecore.EObject)
}

// newUnqualifiedDocumentRootModel is the document root model of a schema without target namespace:
// its package is not qualified, and documents without namespace find it under "".
func newUnqualifiedDocumentRootModel() (*documentRootModel, ecore.EResourceSet) {
	m := newDocumentRootModel()
	eAnnotation := ecore.GetFactory().CreateEAnnotation()
	eAnnotation.SetSource(annotationURI)
	eAnnotation.GetDetails().Put("qualified", "false")
	m.ePackage.GetEAnnotations().Add(eAnnotation)
	rs := m.newResourceSet()
	rs.GetPackageRegistry().PutPackage("", m.ePackage)
	return m, rs
}
