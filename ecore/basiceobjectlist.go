// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import "slices"

type basicEObjectList struct {
	BasicENotifyingList
	owner            EObjectInternal
	featureID        int
	inverseFeatureID int
	// the opposite of a dynamic feature, nil for a generated list (see inverseFeatureIDOf)
	oppositeReference EReference
	// the class declaring the opposite of a generated list, read at its first inverse call
	oppositeClass EClass
	containment   bool
	inverse       bool
	opposite      bool
	proxies       bool
}

func NewBasicEObjectList(owner EObjectInternal, featureID int, inverseFeatureID int, containment, inverse, opposite, proxies, unset bool) *basicEObjectList {
	l := new(basicEObjectList)
	l.interfaces = l
	l.data = []any{}
	l.isUnique = true
	l.owner = owner
	l.featureID = featureID
	l.inverseFeatureID = inverseFeatureID
	l.containment = containment
	l.inverse = inverse
	l.opposite = opposite
	l.proxies = proxies
	l.unsettable = unset
	return l
}

// GetNotifier ...
func (list *basicEObjectList) GetNotifier() ENotifier {
	return list.owner
}

// GetFeature ...
func (list *basicEObjectList) GetFeature() EStructuralFeature {
	if list.owner != nil {
		return list.owner.EClass().GetEStructuralFeature(list.featureID)
	}
	return nil
}

// GetFeatureID ...
func (list *basicEObjectList) GetFeatureID() int {
	return list.featureID
}

// GetUnResolvedList ...
func (list *basicEObjectList) GetUnResolvedList() EList {
	if list.proxies {
		return newUnResolvedBasicEObjectList(list)
	}
	return list
}

func (list *basicEObjectList) RemoveAll(collection Collection) bool {
	return list.doRemoveAll(collection, func(i int, a any) bool {
		e := list.data[i]
		return e == a || list.resolve(i, e) == a
	})
}

func (list *basicEObjectList) IndexOf(elem any) int {
	for i, value := range list.data {
		if value == elem || (list.proxies && list.resolve(i, value) == elem) {
			return i
		}
	}
	return -1
}

func (list *basicEObjectList) DoGet(index int) any {
	return list.resolve(index, list.BasicEList.DoGet(index))
}

func (list *basicEObjectList) ToArray() []any {
	if list.proxies {
		for i := range slices.Backward(list.data) {
			list.DoGet(i)
		}
	}
	return list.data
}

func (list *basicEObjectList) resolve(index int, object any) any {
	if eObject, _ := object.(EObject); eObject != nil {
		resolved := list.resolveProxy(eObject)
		if resolved != object {
			list.BasicEList.DoSet(index, resolved)
			var notifications ENotificationChain
			if list.containment {
				notifications = list.interfaces.(internalENotifyingList).InverseRemove(object, notifications)
				if resolvedInternal, _ := resolved.(EObjectInternal); resolvedInternal != nil && resolvedInternal.EInternalContainer() == nil {
					notifications = list.interfaces.(internalENotifyingList).InverseAdd(resolved, notifications)
				}
			}
			list.createAndDispatchNotification(notifications, RESOLVE, object, resolved, index)
		}
		return resolved
	}
	return object
}

func (list *basicEObjectList) resolveProxy(eObject EObject) EObject {
	if list.proxies && eObject.EIsProxy() {
		return list.owner.EResolveProxy(eObject)
	}
	return eObject
}

// inverseFeatureIDOf returns the ID of the opposite given to EInverseAdd / EInverseRemove of
// internal, and the class it is an ID in, as EMF EcoreEList. The list of a dynamic feature knows its
// opposite: it gives its ID in the class of internal, with no class. A generated list has the ID of
// the opposite in the class declaring it, and gives that class: internal maps the ID to its own
// class with EDerivedFeatureID (they differ when it inherits that class from a super type other
// than its first one).
func (list *basicEObjectList) inverseFeatureIDOf(internal EObjectInternal) (int, EClass) {
	if list.oppositeReference != nil {
		if featureID := internal.EClass().GetFeatureID(list.oppositeReference); featureID != -1 {
			return featureID, nil
		}
		return list.inverseFeatureID, nil
	}
	return list.inverseFeatureID, list.getOppositeClass()
}

// getOppositeClass returns the class declaring the opposite of a generated list, nil while the
// ecore package builds: the classes of its objects are not readable then, and no class of the
// ecore package inherits another one from a super type other than its first one
func (list *basicEObjectList) getOppositeClass() EClass {
	if list.oppositeClass == nil && ecorePackageReady.Load() {
		if eClass := list.owner.EClass(); eClass != nil {
			if eReference, _ := eClass.GetEStructuralFeature(list.featureID).(EReference); eReference != nil {
				if eOpposite := eReference.GetEOpposite(); eOpposite != nil {
					list.oppositeClass = eOpposite.GetEContainingClass()
				}
			}
		}
	}
	return list.oppositeClass
}

func (list *basicEObjectList) InverseAdd(object any, notifications ENotificationChain) ENotificationChain {
	checkSameImplementation(list.owner, object)
	internal, _ := object.(EObjectInternal)
	if internal != nil && list.inverse {
		if list.opposite {
			featureID, baseClass := list.inverseFeatureIDOf(internal)
			return internal.EInverseAdd(list.owner, featureID, baseClass, notifications)
		} else {
			return internal.EInverseAdd(list.owner, EOPPOSITE_FEATURE_BASE-list.featureID, nil, notifications)
		}
	}
	return notifications
}

func (list *basicEObjectList) InverseRemove(object any, notifications ENotificationChain) ENotificationChain {
	internal, _ := object.(EObjectInternal)
	if internal != nil && list.inverse {
		if list.opposite {
			featureID, baseClass := list.inverseFeatureIDOf(internal)
			return internal.EInverseRemove(list.owner, featureID, baseClass, notifications)
		} else {
			return internal.EInverseRemove(list.owner, EOPPOSITE_FEATURE_BASE-list.featureID, nil, notifications)
		}
	}
	return notifications
}

type unResolvedBasicEObjectList struct {
	AbstractDelegatingENotifyingList[*basicEObjectList]
}

func newUnResolvedBasicEObjectList(delegate *basicEObjectList) *unResolvedBasicEObjectList {
	l := &unResolvedBasicEObjectList{}
	l.isUnique = true
	l.delegate = delegate
	l.SetInterfaces(l)
	return l
}

func (list *unResolvedBasicEObjectList) IndexOf(elem any) int {
	return list.AbstractEList.IndexOf(elem)
}

func (list *unResolvedBasicEObjectList) RemoveWithNotification(object any, notifications ENotificationChain) ENotificationChain {
	index := list.IndexOf(object)
	if index != -1 {
		oldObject := list.delegate.BasicEList.DoRemove(index)
		return list.delegate.createAndAddNotification(notifications, REMOVE, oldObject, nil, index)
	}
	return notifications
}

func (list *unResolvedBasicEObjectList) RemoveAll(c Collection) bool {
	return list.delegate.doRemoveAll(c, func(i int, a any) bool {
		return list.delegate.data[i] == a
	})
}

func (list *unResolvedBasicEObjectList) DoGet(index int) any {
	return list.delegate.data[index]
}

func (list *unResolvedBasicEObjectList) ToArray() []any {
	return list.delegate.data
}

func (l *unResolvedBasicEObjectList) GetUnResolvedList() EList {
	return l
}
