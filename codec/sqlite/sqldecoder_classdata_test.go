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
	"fmt"
	"sync"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
)

// the class data of the decoder of a store are read and added by concurrent readers: the map had
// no lock, and the process crashed on the first reads of a database (audit I04)
func TestSQLDecoder_ClassDataConcurrently(t *testing.T) {
	ePackage := ecore.GetFactory().CreateEPackage()
	ePackage.SetNsURI("http://classdata")
	ePackage.SetEFactoryInstance(ecore.GetFactory().CreateEFactory())
	classes := make([]ecore.EClass, 3000)
	for i := range classes {
		classes[i] = ecore.GetFactory().CreateEClass()
		classes[i].SetName(fmt.Sprintf("C%d", i))
		ePackage.GetEClassifiers().Add(classes[i])
	}

	d := &sqlDecoder{classDataMap: map[ecore.EClass]*sqlDecoderClassData{}}
	results := make([][]*sqlDecoderClassData, 8)
	var group sync.WaitGroup
	for g := range results {
		results[g] = make([]*sqlDecoderClassData, len(classes))
		group.Go(func() {
			for i := range classes {
				// each goroutine in another order
				i = (i + g*len(classes)/len(results)) % len(classes)
				results[g][i] = d.getDecoderClassData(classes[i])
			}
		})
	}
	group.Wait()
	for g := range results {
		for i, classData := range results[g] {
			assert.Same(t, results[0][i], classData)
			assert.Equal(t, classes[i], classData.eClass)
		}
	}
}
