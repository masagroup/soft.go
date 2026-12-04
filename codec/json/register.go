// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

// Package json implements the JSON codec of soft.go/ecore, with the standard library only: Encoder
// writes a resource as JSON and Decoder reads it back. Importing it registers the codec for the
// "json" extension in the default codec registry.
//
// encoding/json reads at most 10 000 nested objects and arrays: each single containment nests one
// object, each list containment an array and an object. The encoder reports a model nested deeper as
// an error instead of writing a document the decoder refuses.
//
// A JSON document is UTF-8 text: as encoding/json does, the encoder writes each byte of a string that
// is not valid UTF-8 as U+FFFD, so such a string is not read back as it was. The binary codec keeps
// the bytes.
package json

import "github.com/masagroup/soft.go/ecore"

func init() {
	ecore.RegisterCodec("json", &Codec{})
}
