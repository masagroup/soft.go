package ecore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a file uri without path is an error, not a panic
func TestFileURIHandler_EmptyPath(t *testing.T) {
	r := NewEResourceImpl()
	r.SetURI(NewURI(""))
	require.NotPanics(t, func() { r.Load() })
	assert.Equal(t, 1, r.GetErrors().Size())
}

// the file of a uri with a host is a UNC path, as EMF's toFileString; localhost is the local machine
// (audit D12)
func TestFileURIHandler_FileNameWithHost(t *testing.T) {
	for text, expected := range map[string]string{
		"file://srv/share/f.xml":       "//srv/share/f.xml",
		"file://srv/share/my%20f.xml":  "//srv/share/my f.xml",
		"file://localhost/share/f.xml": "/share/f.xml",
		"file:///share/f.xml":          "/share/f.xml",
	} {
		name, err := fileName(NewURI(text))
		require.NoError(t, err, text)
		assert.Equal(t, expected, name, text)
	}
}
