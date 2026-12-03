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
	"testing"

	"github.com/stretchr/testify/require"
)

// a database above the allocation limit is serialized by the writer, after a write or in memory:
// the backup was refused in the transaction of the writer, and left the store unable to close
// (audit I05)
func TestSQLStore_SerializeBigByWriter(t *testing.T) {
	for _, memory := range []bool{false, true} {
		t.Run(map[bool]string{false: "file", true: "memory"}[memory], func(t *testing.T) {
			s, _, eClass, eFeature := newWriterTestStore(t, map[string]any{
				OPTION_MAX_ALLOC_SIZE:     0,
				OPTION_IN_MEMORY_DATABASE: memory,
			})
			ctx := context.Background()
			bytes, err := s.Serialize(ctx).Await(ctx)
			require.NoError(t, err)
			require.NotEmpty(t, bytes)

			// pending write: the writer serializes
			s.Set(newLendable(t, eClass, 6), eFeature, -1, 9, false)
			bytes, err = s.Serialize(ctx).Await(ctx)
			require.NoError(t, err)
			require.NotEmpty(t, bytes)
			require.NoError(t, s.Close())
		})
	}
}
