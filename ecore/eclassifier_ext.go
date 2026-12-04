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

// EClassifierExt is the extesnion of the model object 'EClassifier'
type EClassifierExt struct {
	EClassifierImpl
	// classifierIDPlusOne is the classifier ID plus one, 0 for no ID, in place of the field of
	// EClassifierImpl: GetClassifierID computes and caches the ID at the first read, and a
	// metamodel is read by concurrent goroutines.
	classifierIDPlusOne atomic.Int64
}

func newEClassifierExt() *EClassifierExt {
	eClassifier := new(EClassifierExt)
	eClassifier.SetInterfaces(eClassifier)
	eClassifier.Initialize()
	return eClassifier
}

func (eClassifier *EClassifierExt) initClassifierID() int {
	if ePackage := eClassifier.GetEPackage(); ePackage != nil {
		return ePackage.GetEClassifiers().IndexOf(eClassifier.asEClassifier())
	}
	return -1
}

// GetClassifierID returns the classifier ID, else its index in its package, cached as EMF
// does, else -1.
func (eClassifier *EClassifierExt) GetClassifierID() int {
	if id := eClassifier.classifierIDPlusOne.Load(); id != 0 {
		return int(id - 1)
	}
	id := eClassifier.asInitializers().initClassifierID()
	if id != -1 && !eClassifier.classifierIDPlusOne.CompareAndSwap(0, int64(id)+1) {
		// set meanwhile
		return int(eClassifier.classifierIDPlusOne.Load() - 1)
	}
	return id
}

// SetClassifierID sets the classifier ID; -1 lets GetClassifierID compute it.
func (eClassifier *EClassifierExt) SetClassifierID(newClassifierID int) {
	oldClassifierID := int(eClassifier.classifierIDPlusOne.Swap(int64(newClassifierID)+1) - 1)
	if eClassifier.ENotificationRequired() {
		eClassifier.ENotify(NewNotificationByFeatureID(eClassifier.AsEObject(), SET, ECLASSIFIER__CLASSIFIER_ID, oldClassifierID, newClassifierID, NO_INDEX))
	}
}

// SetName sets the name and drops the classifier map of the containing package, as EMF's
// EClassifierImpl.setName: the package found the classifier by its old name. The map is dropped
// after the name is set, so that a lookup in between cannot keep the old name.
func (eClassifier *EClassifierExt) SetName(newName string) {
	eClassifier.EClassifierImpl.SetName(newName)
	if ePackage, _ := eClassifier.EInternalContainer().(ePackageClassifierCache); ePackage != nil {
		ePackage.invalidateClassifierCache()
	}
}

func (eClassifier *EClassifierExt) EIsSetFromID(featureID int) bool {
	if featureID == ECLASSIFIER__CLASSIFIER_ID {
		return eClassifier.classifierIDPlusOne.Load() != 0
	}
	return eClassifier.EClassifierImpl.EIsSetFromID(featureID)
}

func (eClassifier *EClassifierExt) GetDefaultValue() any {
	return nil
}

func (eClassifier *EClassifierExt) GetInstanceTypeName() string {
	return eClassifier.GetInstanceClassName()
}

// SetInstanceTypeName set the value of instanceTypeName
func (eClassifier *EClassifierExt) SetInstanceTypeName(newInstanceTypeName string) {
	eClassifier.SetInstanceClassName(newInstanceTypeName)
}
