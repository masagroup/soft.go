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
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// writerAborter is a writer that can drop what it wrote: EResourceImpl.SaveWithOptions aborts the
// writer of a save that failed instead of closing it, so that the previous content stays
type writerAborter interface {
	Abort() error
}

// atomicFileWriter writes a file through a temporary file of the same folder: Close renames the
// temporary file to the file, Abort removes it. The file keeps its content until a save succeeds.
type atomicFileWriter struct {
	*os.File
	name string
	done bool
}

// newAtomicFileWriter creates the temporary file of name, with the permissions of name if it
// exists. A symbolic link is followed: its target is replaced, not the link.
func newAtomicFileWriter(name string) (*atomicFileWriter, error) {
	perm := fs.FileMode(0o666)
	if info, err := os.Lstat(name); err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			if name, err = filepath.EvalSymlinks(name); err != nil {
				return nil, err
			}
			if info, err = os.Stat(name); err != nil {
				return nil, err
			}
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("'" + name + "' is not a regular file")
		}
		perm = info.Mode().Perm()
	}
	for {
		var suffix [6]byte
		if _, err := rand.Read(suffix[:]); err != nil {
			return nil, err
		}
		tmp := filepath.Join(filepath.Dir(name), "."+filepath.Base(name)+"."+hex.EncodeToString(suffix[:])+".tmp")
		// the umask applies to a new file, as for os.Create
		f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
		if errors.Is(err, fs.ErrExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		return &atomicFileWriter{File: f, name: name}, nil
	}
}

// Close closes the temporary file and renames it to the file
func (w *atomicFileWriter) Close() error {
	if w.done {
		return os.ErrClosed
	}
	w.done = true
	tmp := w.Name()
	if err := w.File.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, w.name); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Abort closes and removes the temporary file: the file keeps its content
func (w *atomicFileWriter) Abort() error {
	if w.done {
		return os.ErrClosed
	}
	w.done = true
	tmp := w.Name()
	closeErr := w.File.Close()
	if err := os.Remove(tmp); err != nil {
		return err
	}
	return closeErr
}
