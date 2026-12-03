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
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const previousContent = "previous content"

// saveFile returns a file of a new folder holding previousContent, and the folder
func saveFile(t *testing.T, name string) (string, string) {
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(p, []byte(previousContent), 0o644))
	return p, dir
}

// requireOnlyFile checks that dir holds the file p only, with content: no temporary file is left
func requireOnlyFile(t *testing.T, dir string, p string, content string) {
	b, err := os.ReadFile(p)
	require.NoError(t, err)
	assert.Equal(t, content, string(b))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, filepath.Base(p), entries[0].Name())
}

// saveCodec is a codec whose encoders encode a resource with encode
type saveCodec struct {
	ECodec
	t      *testing.T
	encode func(w io.Writer, r EResource)
}

func (c *saveCodec) NewEncoder(r EResource, w io.Writer, _ map[string]any) EEncoder {
	encoder := NewMockEEncoder(c.t)
	encoder.EXPECT().EncodeResource().Run(func() { c.encode(w, r) }).Once()
	return encoder
}

// newSaveResource returns a resource of the file p in a resource set whose codec of the extension
// "test" encodes with encode
func newSaveResource(t *testing.T, p string, encode func(w io.Writer, r EResource)) EResource {
	registry := NewECodecRegistryImpl()
	registry.GetExtensionToCodecMap()["test"] = &saveCodec{t: t, encode: encode}
	rs := NewEResourceSetImpl()
	rs.SetCodecRegistry(registry)
	return rs.CreateResource(CreateFileURI(p))
}

func TestAtomicFileWriter_SaveReplaces(t *testing.T) {
	p, dir := saveFile(t, "model.test")
	r := newSaveResource(t, p, func(w io.Writer, _ EResource) {
		_, _ = w.Write([]byte("new content"))
	})
	r.Save()
	assert.True(t, r.GetErrors().Empty())
	requireOnlyFile(t, dir, p, "new content")
}

func TestAtomicFileWriter_SaveNewFile(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "model.test")
	r := newSaveResource(t, p, func(w io.Writer, _ EResource) {
		_, _ = w.Write([]byte("new content"))
	})
	r.Save()
	assert.True(t, r.GetErrors().Empty())
	requireOnlyFile(t, dir, p, "new content")
}

func TestAtomicFileWriter_NoCodecKeepsFile(t *testing.T) {
	p, dir := saveFile(t, "model.unknownext")
	r := NewEResourceImpl()
	r.SetURI(CreateFileURI(p))
	r.Save()
	assert.Equal(t, 1, r.GetErrors().Size())
	requireOnlyFile(t, dir, p, previousContent)
}

func TestAtomicFileWriter_FailedSaveKeepsFile(t *testing.T) {
	p, dir := saveFile(t, "model.test")
	r := newSaveResource(t, p, func(w io.Writer, r EResource) {
		_, _ = w.Write([]byte("half"))
		r.GetErrors().Add(NewEDiagnosticImpl("encoding failed", "", 0, 0))
	})
	r.Save()
	assert.Equal(t, 1, r.GetErrors().Size())
	requireOnlyFile(t, dir, p, previousContent)
}

func TestAtomicFileWriter_PanicKeepsFile(t *testing.T) {
	p, dir := saveFile(t, "model.test")
	r := newSaveResource(t, p, func(w io.Writer, _ EResource) {
		_, _ = w.Write([]byte("half"))
		panic("encoder panic")
	})
	require.Panics(t, func() { r.Save() })
	requireOnlyFile(t, dir, p, previousContent)
}

func TestAtomicFileWriter_KeepsPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no unix permissions")
	}
	p, _ := saveFile(t, "model.test")
	require.NoError(t, os.Chmod(p, 0o640))
	w, err := newAtomicFileWriter(p)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	info, err := os.Stat(p)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
}

func TestAtomicFileWriter_FollowsSymlink(t *testing.T) {
	p, dir := saveFile(t, "target.test")
	link := filepath.Join(dir, "link.test")
	if err := os.Symlink(p, link); err != nil {
		t.Skip("no symbolic link: " + err.Error())
	}
	w, err := newAtomicFileWriter(link)
	require.NoError(t, err)
	_, err = w.Write([]byte("new content"))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	b, err := os.ReadFile(p)
	require.NoError(t, err)
	assert.Equal(t, "new content", string(b))
	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
}

func TestAtomicFileWriter_CloseTwice(t *testing.T) {
	p, dir := saveFile(t, "model.test")
	w, err := newAtomicFileWriter(p)
	require.NoError(t, err)
	require.NoError(t, w.Abort())
	assert.ErrorIs(t, w.Close(), os.ErrClosed)
	assert.ErrorIs(t, w.Abort(), os.ErrClosed)
	requireOnlyFile(t, dir, p, previousContent)
}

func TestAtomicFileWriter_NotRegular(t *testing.T) {
	_, err := newAtomicFileWriter(t.TempDir())
	assert.Error(t, err)
}
