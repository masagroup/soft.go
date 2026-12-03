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
	"path/filepath"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func diagnosticError(errors ecore.EList) string {
	if errors.Empty() {
		return ""
	} else {
		return errors.Get(0).(ecore.EDiagnostic).GetMessage()
	}
}

// ecorePackage is an .ecore document of a package named name with the namespace urn:<name>, its
// root element carrying the attributes attrs, holding body.
func ecorePackage(name, attrs, body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<ecore:EPackage xmi:version="2.0" xmlns:xmi="http://www.omg.org/XMI" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
    xmlns:ecore="http://www.eclipse.org/emf/2002/Ecore" ` + attrs + `
    name="` + name + `" nsURI="urn:` + name + `" nsPrefix="` + name + `">
` + body + `
</ecore:EPackage>
`
}

// writeDocuments writes the documents by file name in a temporary directory, which it returns.
func writeDocuments(t *testing.T, documents map[string]string) string {
	dir := t.TempDir()
	for name, document := range documents {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(document), 0o600))
	}
	return dir
}

// loadDocument loads the document name of dir in a new resource set.
func loadDocument(dir, name string) ecore.EResource {
	return NewProcessor().Load(ecore.CreateFileURI(filepath.Join(dir, name)))
}

// annotationContent is the content i of the annotation of the package of resource.
func annotationContent(t *testing.T, resource ecore.EResource, i int) ecore.EObject {
	require.True(t, resource.GetErrors().Empty(), diagnosticError(resource.GetErrors()))
	ePackage := resource.GetContents().Get(0).(ecore.EPackage)
	annotation := ePackage.GetEAnnotation("meta")
	require.NotNil(t, annotation)
	return annotation.GetContents().Get(i).(ecore.EObject)
}

const noteClass = `  <eClassifiers xsi:type="ecore:EClass" name="Note">
    <eStructuralFeatures xsi:type="ecore:EAttribute" name="text" eType="ecore:EDataType http://www.eclipse.org/emf/2002/Ecore#//EString"/>
  </eClassifiers>`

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
