// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package json

import (
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func getFeatureValue(eObject ecore.EObject, name string) any {
	return eObject.EGetResolve(eObject.EClass().GetEStructuralFeatureFromName(name), false)
}

func encodeObject(t *testing.T, eResource ecore.EResource, eObject ecore.EObject) []byte {
	var buffer bytes.Buffer
	require.NoError(t, NewEncoder(eResource, &buffer, nil).EncodeObject(eObject))
	return buffer.Bytes()
}

// EncodeObject writes the references to the root and its descendants relative to the root, and
// DecodeObject resolves them in the decoded object: they were fragments of the encoder's resource,
// unresolved in another resource, and linked to the original objects in the same one (audit G09)
func TestJSONCodec_EncodeDecodeObject_InternalReferences(t *testing.T) {
	xmlResource, ePackages := loadXMLResource(t, "library.complex.xml", false, "library.complex.ecore")
	eDocumentRoot := xmlResource.GetContents().Get(0).(ecore.EObject)
	eLibrary := getFeatureValue(eDocumentRoot, "library").(ecore.EObject)
	eWriter := getFeatureValue(eLibrary, "writers").(ecore.EList).Get(0).(ecore.EObject)
	writerBooks := getFeatureValue(eWriter, "books").(ecore.EList).Size()
	require.NotZero(t, writerBooks)

	data := encodeObject(t, xmlResource, eLibrary)
	assert.Contains(t, string(data), `"eRef":"#//@writers.0"`)
	assert.NotContains(t, string(data), `"eRef":"#//@library`)

	for name, eResource := range map[string]ecore.EResource{
		"another resource":  newJSONResource(ecore.NewURI("other.json"), ePackages),
		"the same resource": xmlResource,
	} {
		t.Run(name, func(t *testing.T) {
			eObject, err := NewDecoder(eResource, bytes.NewReader(data), nil).DecodeObject()
			require.NoError(t, err)
			require.NotNil(t, eObject)
			// the references of the copy are to the objects of the copy
			assert.True(t, ecore.Equals(eLibrary, eObject))
			eWriterCopy := getFeatureValue(eObject, "writers").(ecore.EList).Get(0).(ecore.EObject)
			eBooks := getFeatureValue(eWriterCopy, "books").(ecore.EList)
			require.Equal(t, writerBooks, eBooks.Size())
			for eBook := range eBooks.All() {
				assert.Equal(t, eObject, eBook.(ecore.EObject).EContainer())
			}
			// the original is not changed
			assert.Equal(t, writerBooks, getFeatureValue(eWriter, "books").(ecore.EList).Size())
		})
	}
}

// a reference to an object of the document outside the encoded object is written with the name of
// its resource, relative as the other references: DecodeObject makes it a proxy, it is not looked
// up in the decoded object nor in the decoder's resource (audit G09)
func TestJSONCodec_EncodeDecodeObject_ExternalReferences(t *testing.T) {
	xmlResource, ePackages := loadXMLResource(t, "library.complex.xml", false, "library.complex.ecore")
	eDocumentRoot := xmlResource.GetContents().Get(0).(ecore.EObject)
	eLibrary := getFeatureValue(eDocumentRoot, "library").(ecore.EObject)
	eBook := getFeatureValue(eLibrary, "books").(ecore.EList).Get(0).(ecore.EObject)
	eAuthor := getFeatureValue(eBook, "author").(ecore.EObject)
	authorFragment := xmlResource.GetURIFragment(eAuthor)

	data := encodeObject(t, xmlResource, eBook)
	assert.Contains(t, string(data), `"eRef":"library.complex.xml#`+authorFragment+`"`)

	for name, eResource := range map[string]ecore.EResource{
		"another resource":  newJSONResource(ecore.NewURI("testdata/other.json"), ePackages),
		"the same resource": xmlResource,
	} {
		t.Run(name, func(t *testing.T) {
			eObject, err := NewDecoder(eResource, bytes.NewReader(data), nil).DecodeObject()
			require.NoError(t, err)
			eAuthorCopy := getFeatureValue(eObject, "author").(ecore.EObjectInternal)
			require.True(t, eAuthorCopy.EIsProxy())
			assert.Equal(t, "testdata/library.complex.xml#"+authorFragment, eAuthorCopy.EProxyURI().String())
		})
	}

	// without a uri, the resource cannot be named: the reference is an error
	eResource := ecore.NewEResourceImpl()
	eResource.GetContents().Add(eDocumentRoot)
	var buffer bytes.Buffer
	err := NewEncoder(eResource, &buffer, nil).EncodeObject(eBook)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "outside the encoded object: its resource has no uri")
}
