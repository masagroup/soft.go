// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import "sync/atomic"

// ecorePackageReady tells that the ecore package is built. While it builds, inside the sync.Once
// of GetPackage, the class of one of its objects can't be read: GetPackage would wait for itself.
var ecorePackageReady atomic.Bool

// the ecore package is built when the program starts (about half a millisecond): the code reading
// the class of an object knows from then on that it can
func init() {
	GetPackage()
	ecorePackageReady.Store(true)
}

// OppositeFeatureID returns the ID, in the class of other, of the opposite whose ID is oppositeID
// in the class oppositeClass returns: they differ when that class is a super type of the class of
// other other than its first one. The generated setters give it the other end of a bidirectional
// reference, as EMF passes the class declaring the opposite to eInverseAdd, which maps the ID with
// eDerivedStructuralFeatureID. oppositeClass is called once the ecore package is built: the
// setters of its own objects run while it builds, and none of its classes inherits a feature from
// a super type other than its first one.
func OppositeFeatureID(other EObjectInternal, oppositeClass func() EClass, oppositeID int) int {
	if !ecorePackageReady.Load() {
		return oppositeID
	}
	return other.EDerivedFeatureID(oppositeClass(), oppositeID)
}
