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
	"math"
	"reflect"
)

type deepEqual struct {
	objects map[EObject]EObject
}

func newDeepEqual() *deepEqual {
	return &deepEqual{
		objects: make(map[EObject]EObject),
	}
}

func (dE *deepEqual) equals(eObj1 EObject, eObj2 EObject) bool {
	// If the first object is null, the second object must be null.
	if eObj1 == nil {
		return eObj2 == nil
	}

	// We know the first object isn't null, so if the second one is, it can't be equal.
	if eObj2 == nil {
		return false
	}

	// Both eObject1 and eObject2 are not null.
	// If eObject1 has been compared already...
	eObj1Mapped := dE.objects[eObj1]
	if eObj1Mapped != nil {
		// Then eObject2 must be that previous match.
		return eObj1Mapped == eObj2
	}

	// If eObject2 has been compared already...
	eObj2Mapped := dE.objects[eObj2]
	if eObj2Mapped != nil {
		// Then eObject1 must be that match.
		return eObj2Mapped == eObj1
	}

	// Neither eObject1 nor eObject2 have been compared yet.

	// If eObject1 and eObject2 are the same instance...
	if eObj1 == eObj2 {
		// Match them and return true.
		//
		dE.objects[eObj1] = eObj2
		dE.objects[eObj2] = eObj1
		return true
	}

	// If eObject1 is a proxy...
	if eObj1.EIsProxy() {
		eURI1 := eObj1.(EObjectInternal).EProxyURI()
		eURI2 := eObj2.(EObjectInternal).EProxyURI()
		if (eURI1 != nil && eURI1.Equals(eURI2)) || (eURI1 == nil && eURI2 == nil) {
			dE.objects[eObj1] = eObj2
			dE.objects[eObj2] = eObj1
			return true
		} else {
			return false
		}
	} else if eObj2.EIsProxy() {
		// If eObject1 isn't a proxy but eObject2 is, they can't be equal.
		return false
	}

	// If they don't have the same class, they can't be equal.
	eClass := eObj1.EClass()
	if eClass != eObj2.EClass() {
		return false
	}

	// Assume from now on that they match.
	dE.objects[eObj1] = eObj2
	dE.objects[eObj2] = eObj1

	// all the features, the inherited ones too, but the container: the objects are compared with
	// their contents, as Copy copies them, not with their containers
	for it := eClass.GetEAllStructuralFeatures().Iterator(); it.HasNext(); {
		if eFeature := it.Next().(EStructuralFeature); !eFeature.IsDerived() && !IsContainer(eFeature) && !dE.equalsFeature(eObj1, eObj2, eFeature) {
			delete(dE.objects, eObj1)
			delete(dE.objects, eObj2)
			return false
		}
	}

	// There's no reason they aren't equal, so they are.
	return true

}

func (dE *deepEqual) equalsObjectList(l1 EList, l2 EList) bool {
	size := l1.Size()
	if size != l2.Size() {
		return false
	}
	for i := range size {
		eObj1 := l1.Get(i).(EObject)
		eObj2 := l2.Get(i).(EObject)
		if !dE.equals(eObj1, eObj2) {
			return false
		}
	}
	return true
}

func (dE *deepEqual) equalsPrimitiveList(l1 EList, l2 EList) bool {
	size := l1.Size()
	if size != l2.Size() {
		return false
	}
	for i := range size {
		p1 := l1.Get(i)
		p2 := l2.Get(i)
		if !equalAttributeValues(p1, p2) {
			return false
		}
	}
	return true
}

func (dE *deepEqual) equalsFeature(eObj1 EObject, eObj2 EObject, eFeature EStructuralFeature) bool {
	isSet1 := eObj1.EIsSet(eFeature)
	isSet2 := eObj2.EIsSet(eFeature)
	if isSet1 && isSet2 {
		if eAttribute, isAttribute := eFeature.(EAttribute); isAttribute {
			return dE.equalsAttribute(eObj1, eObj2, eAttribute)
		} else if eReference, isReference := eFeature.(EReference); isReference {
			return dE.equalsReference(eObj1, eObj2, eReference)
		}
		panic("invalid feature type")
	}
	return isSet1 == isSet2
}

func (dE *deepEqual) equalsAttribute(eObj1 EObject, eObj2 EObject, eAttribute EAttribute) bool {
	value1 := eObj1.EGet(eAttribute)
	value2 := eObj2.EGet(eAttribute)
	if value1 == nil {
		return value2 == nil
	}
	if value2 == nil {
		return false
	}
	if eAttribute.IsMany() {
		// attribute list
		l1 := value1.(EList)
		l2 := value2.(EList)
		return dE.equalsPrimitiveList(l1, l2)
	} else {
		return equalAttributeValues(value1, value2)
	}
}

// equalAttributeValues compares two attribute values as reflect.DeepEqual, except that two NaN of
// the same float type are equal, as EMF compares the values with equals and Java's Double.equals
// (Float.equals) is true for two NaN: a NaN attribute made Equals(o, Copy(o)) false (audit B12).
func equalAttributeValues(value1 any, value2 any) bool {
	switch v1 := value1.(type) {
	case float64:
		if v2, isFloat64 := value2.(float64); isFloat64 && math.IsNaN(v1) && math.IsNaN(v2) {
			return true
		}
	case float32:
		if v2, isFloat32 := value2.(float32); isFloat32 && math.IsNaN(float64(v1)) && math.IsNaN(float64(v2)) {
			return true
		}
	}
	return reflect.DeepEqual(value1, value2)
}

func (dE *deepEqual) equalsReference(eObj1 EObject, eObj2 EObject, eReference EReference) bool {
	value1 := eObj1.EGet(eReference)
	value2 := eObj2.EGet(eReference)
	if eReference.IsMany() {
		return dE.equalsObjectList(value1.(EList), value2.(EList))
	} else {
		// nil for an unsettable reference set to nil
		eObj1, _ := value1.(EObject)
		eObj2, _ := value2.(EObject)
		return dE.equals(eObj1, eObj2)
	}
}
