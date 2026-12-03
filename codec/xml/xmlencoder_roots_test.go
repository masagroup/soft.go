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
	"bytes"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// an XML document holds one root, as EMF's XMLSaveImpl writes it: the roots after the first are
// not written, and the resource says so with a warning, where it was silent (audit F05)
func TestXMLEncoder_SeveralRootsWarning(t *testing.T) {
	m := newLibraryModel()
	r := m.newResourceSet().CreateResource(ecore.NewURI("file:///roots.xml"))
	r.GetContents().Add(m.create(m.library, "l1"))
	r.GetContents().Add(m.create(m.library, "l2"))
	var w bytes.Buffer
	NewEncoder(r, &w, nil).EncodeResource()
	assert.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	require.Equal(t, 1, r.GetWarnings().Size())
	assert.Contains(t, r.GetWarnings().Get(0).(ecore.EDiagnostic).GetMessage(), "2 root objects")
	assert.Contains(t, w.String(), `name="l1"`)
	assert.NotContains(t, w.String(), `name="l2"`)
}
