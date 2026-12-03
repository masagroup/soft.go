// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// a read of a dirty object waits for a writer busy longer than the operation timeout, and returns
// the content of the store: it returned an empty content, which a caching list kept (audit I03)
func TestSQLStore_ReadWaitsForBusyWriter(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/legacy/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_OPERATION_TIMEOUT: 50 * time.Millisecond})
	require.NoError(t, err)
	defer s.Close()
	book := newLendable(t, eClass, 5)

	// a long operation, or a backlog: the writer is busy 4 timeouts
	release := blockWriter(t, s)
	time.AfterFunc(200*time.Millisecond, release)
	s.Add(book, eFeature, 3, "c34") // the book is dirty
	assert.Equal(t, 4, s.Size(book, eFeature))
	assert.Equal(t, []any{"c31", "c32", "c33", "c34"}, s.ToArray(book, eFeature))
	require.NoError(t, s.Flush(context.Background()))
}

// an operation gives up after the operation timeout once the writer waits for the lock of an
// object, which the caller may hold
func TestSQLStore_OperationGivesUpWhenWriterWaitsForLock(t *testing.T) {
	timeout := 50 * time.Millisecond
	s, _, _, _ := newWriterTestStore(t, map[string]any{OPTION_OPERATION_TIMEOUT: timeout})
	defer s.Close()

	release := blockWriter(t, s)
	// as encodeObject waiting for the lock of an object
	s.lockWaitStart.Store(time.Now().UnixNano())
	start := time.Now()
	require.ErrorIs(t, s.ExecuteQuery(context.Background(), "UPDATE lendable SET copies=5 WHERE lendableID=6", nil), ErrStoreOperationTimeout)
	assert.Less(t, time.Since(start), maxOperationTimeouts*timeout)
	s.lockWaitStart.Store(0)
	release()
	require.ErrorIs(t, s.Flush(context.Background()), ErrStoreOperationTimeout)
}

// Flush and Close wait for a writer busy longer than the operation timeout, and return the errors
// of the operations: they returned ErrStoreOperationTimeout, and the flush, executed later, took
// the errors nobody read (audit I06)
func TestSQLStore_FlushWaitsAndReportsErrors(t *testing.T) {
	timeout := 20 * time.Millisecond
	for _, close := range []bool{false, true} {
		s, _, _, _ := newWriterTestStore(t, map[string]any{OPTION_OPERATION_TIMEOUT: timeout})
		s.AddRoot(nil) // a failing write
		release := blockWriter(t, s)
		time.AfterFunc(2*maxOperationTimeouts*timeout, release)
		var err error
		if close {
			err = s.Close()
		} else {
			err = s.Flush(context.Background())
		}
		assert.Error(t, err, "close %v", close)
		assert.NotErrorIs(t, err, ErrStoreOperationTimeout, "close %v", close)
		if !close {
			assert.NoError(t, s.Flush(context.Background()), "reported once")
			require.NoError(t, s.Close())
		}
	}
}
