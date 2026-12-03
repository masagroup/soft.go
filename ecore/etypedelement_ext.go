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

// ETypedElementExt is the extension of the model object 'ETypedElement'
type ETypedElementExt struct {
	ETypedElementImpl
	// eTypeState is the type and whether it is set, in place of the fields of ETypedElementImpl:
	// a metamodel is read by concurrent goroutines once loaded, and GetEType writes the type it
	// resolves from a proxy. It is never changed, but replaced; nil for no type, not set.
	eTypeState atomic.Pointer[eTypedElementTypeState]
}

// eTypedElementTypeState is a type of an ETypedElementExt. It is never changed.
type eTypedElementTypeState struct {
	eType EClassifier
	isSet bool
}

func newETypedElementExt() *ETypedElementExt {
	eTypedElement := new(ETypedElementExt)
	eTypedElement.SetInterfaces(eTypedElement)
	eTypedElement.Initialize()
	return eTypedElement
}

// IsMany get the value of isMany
func (eTypedElement *ETypedElementExt) IsMany() bool {
	upper := eTypedElement.GetUpperBound()
	return upper > 1 || upper == UNBOUNDED_MULTIPLICITY
}

// IsRequired get the value of isRequired
func (eTypedElement *ETypedElementExt) IsRequired() bool {
	lower := eTypedElement.GetLowerBound()
	return lower >= 1
}

// GetEType returns the type, resolved when it is a proxy. The resolved type replaces the proxy
// unless the type changed meanwhile.
func (eTypedElement *ETypedElementExt) GetEType() EClassifier {
	state := eTypedElement.eTypeState.Load()
	if state == nil || state.eType == nil || !state.eType.EIsProxy() {
		return eTypedElement.basicGetEType()
	}
	eType := state.eType
	resolved, _ := eTypedElement.EResolveProxy(eType).(EClassifier)
	if resolved == nil || resolved == eType {
		return eType
	}
	if !eTypedElement.eTypeState.CompareAndSwap(state, &eTypedElementTypeState{eType: resolved, isSet: state.isSet}) {
		// set, or resolved by another reader, meanwhile
		return eTypedElement.basicGetEType()
	}
	if eTypedElement.ENotificationRequired() {
		eTypedElement.ENotify(NewNotificationByFeatureID(eTypedElement.AsEObject(), RESOLVE, ETYPED_ELEMENT__ETYPE, eType, resolved, NO_INDEX))
	}
	return resolved
}

func (eTypedElement *ETypedElementExt) basicGetEType() EClassifier {
	if state := eTypedElement.eTypeState.Load(); state != nil {
		return state.eType
	}
	return nil
}

func (eTypedElement *ETypedElementExt) SetEType(newEType EClassifier) {
	var oldEType EClassifier
	if old := eTypedElement.eTypeState.Swap(&eTypedElementTypeState{eType: newEType, isSet: true}); old != nil {
		oldEType = old.eType
	}
	if eTypedElement.ENotificationRequired() {
		eTypedElement.ENotify(NewNotificationByFeatureID(eTypedElement.AsEObject(), SET, ETYPED_ELEMENT__ETYPE, oldEType, newEType, NO_INDEX))
	}
}

func (eTypedElement *ETypedElementExt) UnsetEType() {
	var oldEType EClassifier
	if old := eTypedElement.eTypeState.Swap(nil); old != nil {
		oldEType = old.eType
	}
	if eTypedElement.ENotificationRequired() {
		eTypedElement.ENotify(NewNotificationByFeatureID(eTypedElement.AsEObject(), UNSET, ETYPED_ELEMENT__ETYPE, oldEType, nil, NO_INDEX))
	}
}

func (eTypedElement *ETypedElementExt) IsSetEType() bool {
	state := eTypedElement.eTypeState.Load()
	return state != nil && state.isSet
}

func (eTypedElement *ETypedElementExt) EIsSetFromID(featureID int) bool {
	if featureID == ETYPED_ELEMENT__ETYPE {
		return eTypedElement.IsSetEType()
	}
	return eTypedElement.ETypedElementImpl.EIsSetFromID(featureID)
}
