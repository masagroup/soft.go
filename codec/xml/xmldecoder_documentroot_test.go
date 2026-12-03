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
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a root element of simple type is a value of the document root, which is kept when the document
// root is suppressed: the decoder dereferenced a nil object (audit F07)
func TestXMLDecoder_SuppressedDocumentRootOfSimpleType(t *testing.T) {
	m := newDocumentRootModel()
	f := ecore.GetFactory()
	title := f.CreateEAttribute()
	title.SetName("title")
	title.SetEType(ecore.GetPackage().GetEString())
	eAnnotation := f.CreateEAnnotation()
	eAnnotation.SetSource(annotationURI)
	eAnnotation.GetDetails().Put("name", "title")
	eAnnotation.GetDetails().Put("namespace", "##targetNamespace")
	title.GetEAnnotations().Add(eAnnotation)
	m.documentRoot.GetEStructuralFeatures().Add(title)

	document := `<lib:title xmlns:lib="http://lib">hello</lib:title>`
	options := map[string]any{OPTION_EXTENDED_META_DATA: NewExtendedMetaData(), OPTION_SUPPRESS_DOCUMENT_ROOT: true}
	eResource := m.newResourceSet().CreateResource(ecore.NewURI("title.xml"))
	var root ecore.EObject
	require.NotPanics(t, func() { root = decodeResource(t, eResource, document, options) })
	require.Same(t, m.documentRoot, root.EClass())
	assert.Equal(t, "hello", root.EGet(title))
}
