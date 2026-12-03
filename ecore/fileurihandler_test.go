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
