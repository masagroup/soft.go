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

// ecoreClassWhenBuilt returns the class class returns, nil while the ecore package builds. The
// setters of the ecore package give the class declaring an opposite to EInverseAdd /
// EInverseRemove of the other end (see EObjectInternal.EInverseAdd), and they run while the package
// builds, inside the sync.Once of GetPackage: nil then, the ID is unchanged, which is right for the
// objects of the ecore package (none of its classes inherits a feature from a super type other
// than its first one).
func ecoreClassWhenBuilt(class func() EClass) EClass {
	if !ecorePackageReady.Load() {
		return nil
	}
	return class()
}
