// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

// EGenericTypeExt is the extension of the model object 'EGenericType'
type EGenericTypeExt struct {
	EGenericTypeImpl
	// eClassifier is the classifier, in place of the field of EGenericTypeImpl: GetEClassifier
	// resolves a proxy while other goroutines read it
	eClassifier proxyReference[EClassifier]
}

func newEGenericTypeExt() *EGenericTypeExt {
	eGenericType := new(EGenericTypeExt)
	eGenericType.SetInterfaces(eGenericType)
	eGenericType.Initialize()
	return eGenericType
}

// GetEClassifier returns the classifier, resolved when it is a proxy.
func (eGenericType *EGenericTypeExt) GetEClassifier() EClassifier {
	eClassifier, proxy, resolved := eGenericType.eClassifier.resolve(eGenericType.EResolveProxy)
	if resolved && eGenericType.ENotificationRequired() {
		eGenericType.ENotify(NewNotificationByFeatureID(eGenericType.AsEObject(), RESOLVE, EGENERIC_TYPE__ECLASSIFIER, proxy, eClassifier, NO_INDEX))
	}
	return eClassifier
}

func (eGenericType *EGenericTypeExt) basicGetEClassifier() EClassifier {
	return eGenericType.eClassifier.get()
}

func (eGenericType *EGenericTypeExt) SetEClassifier(newEClassifier EClassifier) {
	oldEClassifier := eGenericType.eClassifier.set(newEClassifier)
	if eGenericType.ENotificationRequired() {
		eGenericType.ENotify(NewNotificationByFeatureID(eGenericType.AsEObject(), SET, EGENERIC_TYPE__ECLASSIFIER, oldEClassifier, newEClassifier, NO_INDEX))
	}
}

func (eGenericType *EGenericTypeExt) EIsSetFromID(featureID int) bool {
	if featureID == EGENERIC_TYPE__ECLASSIFIER {
		return eGenericType.eClassifier.get() != nil
	}
	return eGenericType.EGenericTypeImpl.EIsSetFromID(featureID)
}
