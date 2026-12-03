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
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/require"
)

// goroutines reading the store in the body of an All loop, as many as the connections of the pool,
// all end: each took a second connection while it held one, and they waited for each other for ever
// (audit I02)
func TestSQLStore_NestedReadsInAll(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/legacy/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()
	book := newLendable(t, eClass, 5)
	// the types of the features are resolved before the goroutines read: the proxies of a
	// metamodel are resolved without synchronization (ecore GetEType)
	require.Len(t, s.ToArray(book, eFeature), 3)

	const n = 10 // the connections of the pool
	var inside, done sync.WaitGroup
	inside.Add(n)
	sizes := make([][]int, n)
	for g := range n {
		done.Go(func() {
			first := true
			for range s.All(book, eFeature) {
				if first {
					// the goroutines are all in their loop body, each holding a connection
					first = false
					inside.Done()
					inside.Wait()
				}
				sizes[g] = append(sizes[g], s.Size(book, eFeature))
			}
		})
	}
	ended := make(chan struct{})
	go func() {
		done.Wait()
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "the goroutines reading the store in an All loop wait for each other")
	}
	for g := range n {
		require.Equal(t, []int{3, 3, 3}, sizes[g])
	}
}
