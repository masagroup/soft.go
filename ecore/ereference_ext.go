// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

// EReferenceExt is the extension of the model object 'EReference'
type EReferenceExt struct {
	EReferenceImpl
	// eOpposite is the opposite, in place of the field of EReferenceImpl: GetEOpposite resolves a
	// proxy while other goroutines read it
	eOpposite proxyReference[EReference]
}

func newEReferenceExt() *EReferenceExt {
	eReference := new(EReferenceExt)
	eReference.SetInterfaces(eReference)
	eReference.Initialize()
	return eReference
}

func (eReference *EReferenceExt) IsContainer() bool {
	opposite := eReference.interfaces.(EReference).GetEOpposite()
	return opposite != nil && opposite.IsContainment()
}

// SetContainment sets whether the reference is a containment and invalidates the caches of the
// containing class, as EMF's EReferenceImpl.setContainment: the class kept the reference in its
// cross references (audit C04).
func (eReference *EReferenceExt) SetContainment(newIsContainment bool) {
	eReference.EReferenceImpl.SetContainment(newIsContainment)
	eReference.setClassModified(ECLASS__EREFERENCES)
}

func (eReference *EReferenceExt) GetEReferenceType() EClass {
	eReferenceType, _ := eReference.GetEType().(EClass)
	return eReferenceType
}

func (eReference *EReferenceExt) basicGetEReferenceType() EClass {
	eReferenceType, _ := eReference.basicGetEType().(EClass)
	return eReferenceType
}

// GetEOpposite returns the opposite, resolved when it is a proxy.
func (eReference *EReferenceExt) GetEOpposite() EReference {
	eOpposite, proxy, resolved := eReference.eOpposite.resolve(eReference.EResolveProxy)
	if resolved && eReference.ENotificationRequired() {
		eReference.ENotify(NewNotificationByFeatureID(eReference.AsEObject(), RESOLVE, EREFERENCE__EOPPOSITE, proxy, eOpposite, NO_INDEX))
	}
	return eOpposite
}

func (eReference *EReferenceExt) basicGetEOpposite() EReference {
	return eReference.eOpposite.get()
}

func (eReference *EReferenceExt) SetEOpposite(newEOpposite EReference) {
	oldEOpposite := eReference.eOpposite.set(newEOpposite)
	if eReference.ENotificationRequired() {
		eReference.ENotify(NewNotificationByFeatureID(eReference.AsEObject(), SET, EREFERENCE__EOPPOSITE, oldEOpposite, newEOpposite, NO_INDEX))
	}
}

func (eReference *EReferenceExt) EIsSetFromID(featureID int) bool {
	if featureID == EREFERENCE__EOPPOSITE {
		return eReference.eOpposite.get() != nil
	}
	return eReference.EReferenceImpl.EIsSetFromID(featureID)
}
