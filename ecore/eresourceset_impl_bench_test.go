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
	"fmt"
	"testing"
)

// BenchmarkEResourceSet_ResolveAll measures ResolveAllInResourceSet on resource sets of
// a growing number of resources, with a constant total number of cross references
// (proxies) to resolve, so that the cost per resolution shows how GetResource grows
// with the number of resources in the set.
func BenchmarkEResourceSet_ResolveAll(b *testing.B) {
	const nbProxies = 4096
	m := newCrossReferencedModel()
	for _, nbResources := range []int{4, 16, 64, 256} {
		nbNodes := nbProxies / nbResources
		b.Run(fmt.Sprintf("resources=%d", nbResources), func(b *testing.B) {
			for b.Loop() {
				b.StopTimer()
				rs := m.newResourceSet(nbResources, nbNodes)
				b.StartTimer()
				ResolveAllInResourceSet(rs)
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(nbProxies), "ns/proxy")
		})
	}
}

// BenchmarkEResourceSet_GetResource measures a lookup of an already loaded resource
// by URI, for resource sets of a growing number of resources, with the uri of the
// resource (same), with a uri the converter maps to it (mapped), or with the
// nsURI of a registered package, which no resource of the set has (package).
func BenchmarkEResourceSet_GetResource(b *testing.B) {
	for _, kind := range []string{"same", "mapped", "package"} {
		for _, nbResources := range []int{4, 16, 64, 256} {
			b.Run(fmt.Sprintf("%s/resources=%d", kind, nbResources), func(b *testing.B) {
				rs := NewEResourceSetImpl()
				rs.GetURIConverter().GetURIMap()[*NewURI("bench:/")] = *NewURI("memory:/bench/")
				uris := make([]*URI, nbResources)
				for i := range nbResources {
					resourceURI := NewURI(fmt.Sprintf("memory:/bench/doc%d.xml", i))
					rs.CreateResource(resourceURI)
					switch kind {
					case "mapped":
						uris[i] = NewURI(fmt.Sprintf("bench:/doc%d.xml", i))
					case "package":
						uris[i] = NewURI(NS_URI)
					default:
						uris[i] = resourceURI
					}
				}
				i := 0
				for b.Loop() {
					if rs.GetResource(uris[i%nbResources], false) == nil {
						b.Fatal("resource not found")
					}
					i++
				}
			})
		}
	}
}
