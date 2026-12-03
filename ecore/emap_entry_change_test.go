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
)

// the details of an annotation edited through their entries are read with their new values, and a
// removed key is gone: the map answered with a copy made at its first read (audit B01)
func TestEAnnotation_DetailsEditedThroughEntries(t *testing.T) {
	details := GetFactory().CreateEAnnotation().GetDetails()
	details.Put("k", "v1")
	assert.Equal(t, "v1", details.GetValue("k"))

	e := details.Get(0).(EMapEntry)
	e.SetValue("v2")
	assert.Equal(t, "v2", details.GetValue("k"))
	assert.Equal(t, map[any]any{"k": "v2"}, details.ToMap())

	details.Put("k", "v3")
	assert.Equal(t, "v3", e.GetValue())
	assert.Equal(t, 1, details.Size())

	details.RemoveKey("k")
	assert.True(t, details.Empty())
	assert.False(t, details.ContainsKey("k"))
	assert.Nil(t, details.GetValue("k"))
	assert.Equal(t, map[any]any{}, details.ToMap())
}
