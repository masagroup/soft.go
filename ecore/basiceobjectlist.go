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
	// the opposite of the feature of a generated list, read at its first Contains (see
	// getOppositeReference)
	featureOpposite     EReference
	featureOppositeRead bool
	containment         bool
	inverse             bool
	opposite            bool
	proxies             bool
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

// RemoveAll removes the elements of collection, a proxy of the list matching its resolution. Each
// proxy is resolved once to be compared, and replaced in the list only when it is removed: the
// other proxies stay unresolved (audit B08).
func (list *basicEObjectList) RemoveAll(collection Collection) bool {
	resolvedIndex, resolved := -1, any(nil)
	return list.doRemoveAll(collection, func(i int, a any) bool {
		e := list.data[i]
		if e == a {
			return true
		}
		if !list.proxies {
			return false
		}
		if resolvedIndex != i {
			resolvedIndex, resolved = i, list.resolveToCompare(e)
		}
		if resolved != a {
			return false
		}
		// the removed element is the resolved object, as its inverse and its notification
		if resolved != e {
			list.setResolved(i, e, resolved)
		}
		return true
	})
}

// Contains tells whether elem is in the list. As EMF EcoreEList.contains, a list of more than 4
// objects answers without scanning its elements when the object tells it: the elements of a
// containment list are the objects whose container is the owner through the feature of the list,
// and the elements of a list whose opposite is single valued are the objects whose opposite is the
// owner. Add and Insert call it on each element of a unique list.
func (list *basicEObjectList) Contains(elem any) bool {
	if len(list.data) > 4 {
		if internal, _ := elem.(EObjectInternal); internal != nil {
			if contains, known := list.containsFromObject(internal); known {
				return contains
			}
		}
	}
	return list.IndexOf(elem) != -1
}

// containsFromObject tells whether internal is in the list from the container or the opposite of
// internal, with known false when they do not tell it and the list must be scanned: a container
// or an opposite that is a proxy, a containment of a proxy list whose object is directly in a
// resource (it may be the resolution of a proxy of the list, as EMF), an object without the
// opposite.
func (list *basicEObjectList) containsFromObject(internal EObjectInternal) (contains bool, known bool) {
	if !list.inverse || !ecorePackageReady.Load() {
		return false, false
	}
	if list.containment {
		eContainer := internal.EInternalContainer()
		if eContainer == nil {
			return false, !list.proxies || internal.EInternalResource() == nil
		}
		if eContainer != list.owner {
			return false, !eContainer.EIsProxy()
		}
		if !list.opposite {
			return EOPPOSITE_FEATURE_BASE-internal.EInternalContainerFeatureID() == list.featureID, true
		}
		featureID, baseClass := list.inverseFeatureIDOf(internal)
		if baseClass != nil {
			featureID = internal.EDerivedFeatureID(baseClass, featureID)
		}
		return internal.EInternalContainerFeatureID() == featureID, true
	}
	if !list.opposite {
		return false, false
	}
	eOpposite := list.getOppositeReference()
	if eOpposite == nil || eOpposite.IsMany() {
		return false, false
	}
	featureID := internal.EClass().GetFeatureID(eOpposite)
	if featureID == -1 {
		return false, false
	}
	switch opposite := internal.EGetFromID(featureID, false).(type) {
	case nil:
		return false, true
	case EObject:
		if opposite == list.owner {
			return true, true
		}
		return false, !opposite.EIsProxy()
	}
	return false, false
}

// getOppositeReference returns the opposite of the feature of the list, nil when it has none or
// while the ecore package builds.
func (list *basicEObjectList) getOppositeReference() EReference {
	if list.oppositeReference != nil {
		return list.oppositeReference
	}
	if !list.featureOppositeRead && ecorePackageReady.Load() {
		if eClass := list.owner.EClass(); eClass != nil {
			if eReference, _ := eClass.GetEStructuralFeature(list.featureID).(EReference); eReference != nil {
				list.featureOpposite = eReference.GetEOpposite()
			}
			list.featureOppositeRead = true
		}
	}
	return list.featureOpposite
}

// IndexOf returns the index of elem, as EMF's EcoreEList.indexOf: the elements are compared first,
// then the resolutions of the proxies, which are resolved to be compared but not replaced in the
// list. A scan, such as the Contains of an Add to a unique list, does not resolve the list (audit
// B08).
func (list *basicEObjectList) IndexOf(elem any) int {
	if index := slices.Index(list.data, elem); index != -1 || !list.proxies {
		return index
	}
	for i, value := range list.data {
		if list.resolveToCompare(value) == elem {
			return i
		}
	}
	return -1
}

// Remove removes elem. A proxy matching elem by its resolution is replaced by it first, as the
// RemoveAll: the inverse and the notification of the removal are those of the resolved object.
func (list *basicEObjectList) Remove(elem any) bool {
	index := list.IndexOf(elem)
	if index == -1 {
		return false
	}
	if e := list.data[index]; e != elem {
		list.setResolved(index, e, elem)
	}
	list.asInternal().DoRemove(index)
	return true
}

// resolveToCompare returns the resolution of a proxy element, without changing the list
func (list *basicEObjectList) resolveToCompare(value any) any {
	if eObject, _ := value.(EObject); eObject != nil {
		return list.resolveProxy(eObject)
	}
	return value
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
			list.setResolved(index, object, resolved)
		}
		return resolved
	}
	return object
}

// setResolved replaces the proxy object at index by its resolution resolved, and notifies it
func (list *basicEObjectList) setResolved(index int, object any, resolved any) {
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
