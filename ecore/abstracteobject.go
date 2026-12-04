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
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// AbstractEObject is the base implementation of an EObject: the reflective API (EGet, ESet,
// EIsSet, EUnset, EInvoke) through the feature and operation IDs, the container and the resource
// of the object, the inverse references and the dynamic features. It accesses the object through
// its interfaces (AsEObject, AsEObjectInternal), so that the methods of the embedding struct
// (the generated class) are the ones called: the struct embedding AbstractEObject provides the
// storage of the container, the resource and the proxy URI (EInternalContainer,
// ESetInternalContainer...) and the access to its static features by ID (EGetFromID...).
type AbstractEObject struct {
	AbstractENotifier
}

// EDynamicProperties stores the values of the dynamic features of an object: the features of its
// class beyond its static features (EStaticFeatureCount), indexed by dynamic feature ID (the
// feature ID minus the static feature count).
type EDynamicProperties interface {
	// EDynamicGet returns the value of the dynamic feature, nil when it is not set.
	EDynamicGet(dynamicFeatureID int) any
	// EDynamicSet sets the value of the dynamic feature.
	EDynamicSet(dynamicFeatureID int, newValue any)
	// EDynamicUnset unsets the value of the dynamic feature.
	EDynamicUnset(dynamicFeatureID int)
	// EDynamicIsSet returns true when the value of the dynamic feature is set.
	EDynamicIsSet(dynamicFeatureID int) bool
}

type nilValue struct {
	name string
}

// NIL is the value a single-valued feature set to nil keeps in the EDynamicProperties that tell it
// from an unset feature (EMF DynamicValueHolder.NIL): an unsettable feature, or an attribute whose
// default value is not nil. AbstractEObject gives it to the dynamic properties of the in-memory
// objects only (DynamicEObjectImpl, ReflectiveEObjectImpl); the store-backed ones get nil, and their
// store tells whether the feature is set.
var NIL any = &nilValue{"NIL"}

// eNilDynamicProperties is implemented by the EDynamicProperties that keep NIL.
type eNilDynamicProperties interface {
	eKeepsNil()
}

// EObjectInternal is the implementation protocol of an EObject: its container and resource, the
// inverse references, the access to its features and operations by ID, and its proxy URI.
//
// It is used by the generated code, the lists and the resources of the objects, and the
// implementations of EResource or EList outside this package. It is not meant for application
// code, which uses EObject. It is exported because the generated classes, in other packages,
// implement its methods.
type EObjectInternal interface {
	EObject

	// EDynamicProperties returns the storage of the dynamic features of the object, nil when the
	// object has no dynamic features.
	EDynamicProperties() EDynamicProperties

	// EStaticClass returns the class the object is generated for. EClass returns it unless the
	// object has a dynamic class.
	EStaticClass() EClass
	// EStaticFeatureCount returns the number of features of the static class: the features with a
	// greater ID are dynamic (EDynamicProperties).
	EStaticFeatureCount() int

	// EInternalContainer returns the container of the object, without resolving it when it is a
	// proxy (EContainer resolves it).
	EInternalContainer() EObject
	// EInternalContainerFeatureID returns the feature ID of the container of the object: the ID of
	// the container reference of the object (>= 0) when the containment has an opposite, else
	// EOPPOSITE_FEATURE_BASE minus the ID of the containment reference of the container.
	EInternalContainerFeatureID() int
	// EInternalResource returns the resource the object is directly in (a root of its contents),
	// nil when it is in a resource through its container only (EResource returns both).
	EInternalResource() EResource
	// ESetInternalContainer stores the container and its feature ID, without notification nor
	// inverse update (see EBasicSetContainer).
	ESetInternalContainer(container EObject, containerFeatureID int)
	// ESetInternalResource stores the resource the object is directly in, without notification.
	ESetInternalResource(resource EResource)

	// ESetResource makes resource the resource the object is directly in, called by the contents
	// list of the resource: it removes the object from its old resource, and from its container
	// when the containment does not resolve proxies. It returns the notifications to dispatch.
	ESetResource(resource EResource, notifications ENotificationChain) ENotificationChain

	// EInverseAdd updates the feature of the object whose opposite now references otherEnd: a
	// featureID >= 0 is a feature of the object (EBasicInverseAdd), a negative one makes otherEnd
	// the container of the object. A non nil baseClass is the class featureID is the ID of the
	// feature in: the object maps it to its own class with EDerivedFeatureID, as EMF eInverseAdd
	// with eDerivedStructuralFeatureID; nil when featureID is already the ID in the class of the
	// object. It returns the notifications to dispatch.
	EInverseAdd(otherEnd EObject, featureID int, baseClass EClass, notifications ENotificationChain) ENotificationChain
	// EInverseRemove updates the feature of the object whose opposite no longer references
	// otherEnd: a featureID >= 0 is a feature of the object (EBasicInverseRemove), a negative one
	// removes the container of the object. baseClass is as for EInverseAdd. It returns the
	// notifications to dispatch.
	EInverseRemove(otherEnd EObject, featureID int, baseClass EClass, notifications ENotificationChain) ENotificationChain

	// EFeatureID returns the ID of feature in the class of the object. It panics when the class
	// has no such feature.
	EFeatureID(feature EStructuralFeature) int
	// EDerivedFeatureID returns the ID, in the class of the object, of the feature of ID featureID
	// in container (the class or the package declaring the feature).
	EDerivedFeatureID(container EObject, featureID int) int
	// EOperationID returns the ID of operation in the class of the object. It panics when the
	// class has no such operation.
	EOperationID(operation EOperation) int
	// EDerivedOperationID returns the ID, in the class of the object, of the operation of ID
	// operationID in container (the class declaring the operation).
	EDerivedOperationID(container EObject, operationID int) int
	// EGetFromID returns the value of the feature of ID featureID (EGet), resolving the proxies
	// when resolve is true.
	EGetFromID(featureID int, resolve bool) any
	// ESetFromID sets the value of the feature of ID featureID (ESet).
	ESetFromID(featureID int, newValue any)
	// EUnsetFromID unsets the feature of ID featureID (EUnset).
	EUnsetFromID(featureID int)
	// EIsSetFromID returns true when the feature of ID featureID is set (EIsSet).
	EIsSetFromID(featureID int) bool
	// EInvokeFromID invokes the operation of ID operationID with arguments (EInvoke).
	EInvokeFromID(operationID int, arguments EList) any

	// EBasicInverseAdd adds otherEnd to the feature of ID featureID (>= 0) of the object, without
	// updating otherEnd: the inverse side of EInverseAdd. It returns the notifications to dispatch.
	EBasicInverseAdd(otherEnd EObject, featureID int, notifications ENotificationChain) ENotificationChain
	// EBasicInverseRemove removes otherEnd from the feature of ID featureID (>= 0) of the object,
	// without updating otherEnd: the inverse side of EInverseRemove. It returns the notifications
	// to dispatch.
	EBasicInverseRemove(otherEnd EObject, featureID int, notifications ENotificationChain) ENotificationChain

	// EObjectForFragmentSegment returns the object a segment of a URI fragment designates among
	// the contents of the object: "@feature" or "@feature.index" (see EURIFragmentSegment).
	EObjectForFragmentSegment(string) EObject
	// EURIFragmentSegment returns the segment of URI fragment designating object in the feature of
	// the object: "@feature", or "@feature.index" for a many feature.
	EURIFragmentSegment(EStructuralFeature, EObject) string

	// EProxyURI returns the URI of the object it is a proxy of, nil when it is not a proxy.
	EProxyURI() *URI
	// ESetProxyURI sets the URI of the object it is a proxy of: a nil uri makes it a non-proxy.
	ESetProxyURI(uri *URI)
	// EResolveProxy returns the object proxy designates, resolved in the resource set of the
	// object, or proxy when it cannot be resolved.
	EResolveProxy(proxy EObject) EObject
}

// AsEObject returns the object as an EObject: its interfaces, the embedding struct.
func (o *AbstractEObject) AsEObject() EObject {
	return o.interfaces.(EObject)
}

// AsEObjectInternal returns the object as an EObjectInternal: its interfaces, the embedding struct.
func (o *AbstractEObject) AsEObjectInternal() EObjectInternal {
	return o.interfaces.(EObjectInternal)
}

// EClass returns the class of the object, its static class (EStaticClass).
func (o *AbstractEObject) EClass() EClass {
	return o.AsEObjectInternal().EStaticClass()
}

// EStaticClass returns the class the object is generated for: EObject, the generated classes
// override it.
func (o *AbstractEObject) EStaticClass() EClass {
	return GetPackage().GetEObject()
}

// EStaticFeatureCount returns the number of features of the static class (EStaticClass).
func (o *AbstractEObject) EStaticFeatureCount() int {
	return o.AsEObjectInternal().EStaticClass().GetFeatureCount()
}

// EDynamicProperties returns nil: the object has no dynamic features (see EDynamicProperties).
func (o *AbstractEObject) EDynamicProperties() EDynamicProperties {
	return nil
}

// EContainer returns the container of the object. When the container is a proxy, it resolves it,
// replaces it by the resolved object and notifies the RESOLVE when the containment has an opposite.
func (o *AbstractEObject) EContainer() EObject {
	eContainer := o.AsEObjectInternal().EInternalContainer()
	if eContainer != nil && eContainer.EIsProxy() {
		resolved := o.EResolveProxy(eContainer)
		if resolved != eContainer {
			notifications := o.EBasicRemoveFromContainer(nil)
			objectInternal := o.AsEObjectInternal()
			containerFeatureID := objectInternal.EInternalContainerFeatureID()
			objectInternal.ESetInternalContainer(resolved, containerFeatureID)
			if notifications != nil {
				notifications.Dispatch()
			}

			if o.ENotificationRequired() && containerFeatureID > EOPPOSITE_FEATURE_BASE {
				o.ENotify(NewNotificationByFeatureID(o.AsEObject(), RESOLVE, containerFeatureID, eContainer, resolved, -1))
			}
		}
		return resolved
	}
	return eContainer
}

// EContainerFeatureID returns the feature ID of the container of the object
// (EInternalContainerFeatureID).
func (o *AbstractEObject) EContainerFeatureID() int {
	return o.AsEObjectInternal().EInternalContainerFeatureID()
}

// EResource returns the resource of the object: the resource it is directly in, else the resource
// of its container.
//
// As EMF's BasicEObjectImpl.eInternalResource, the containers are walked in a loop that a
// containment cycle cannot make endless: the walk stops when it comes back to the object, and
// after maxContainmentWalk containers it starts again from the last one, in case the object leads
// to a cycle it is not part of.
func (o *AbstractEObject) EResource() EResource {
	self := o.AsEObject()
	resource := o.AsEObjectInternal().EInternalResource()
	if resource != nil {
		return resource
	}
	count := 0
	for container := o.AsEObjectInternal().EInternalContainer(); container != nil && container != self; {
		if count++; count > maxContainmentWalk {
			return container.EResource()
		}
		internal, isInternal := container.(EObjectInternal)
		if !isInternal {
			return container.EResource()
		}
		if resource = internal.EInternalResource(); resource != nil {
			return resource
		}
		container = internal.EInternalContainer()
	}
	return nil
}

// maxContainmentWalk is the number of containers a walk up the containment tree goes through
// before it starts again from the last one: a containment cycle which does not go through the
// first object is then found from an object of the cycle (EMF uses the same number).
const maxContainmentWalk = 100000

// ESetResource makes newResource the resource the object is directly in (see
// EObjectInternal.ESetResource) and returns the notifications to dispatch.
func (o *AbstractEObject) ESetResource(newResource EResource, n ENotificationChain) ENotificationChain {
	notifications := n
	oldResource := o.AsEObjectInternal().EInternalResource()
	// When setting the resource to nil we assume that detach has already been called in the resource implementation
	if oldResource != nil && newResource != nil {
		list := oldResource.GetContents().(ENotifyingList)
		notifications = list.RemoveWithNotification(o.AsEObject(), notifications)
		oldResource.Detached(o.AsEObject())
	}

	eContainer := o.AsEObjectInternal().EInternalContainer()
	if eContainer != nil {
		if o.EContainmentFeature().IsResolveProxies() {
			if eContainerInternal, _ := eContainer.(EObjectInternal); eContainerInternal != nil {
				oldContainerResource := eContainerInternal.EResource()
				if oldContainerResource != nil {
					if newResource == nil {
						// If we're not setting a new resource, attach it to the old container's resource.
						oldContainerResource.Attached(o.AsEObject())
					} else if oldResource == nil {
						// If we didn't detach it from an old resource already, detach it from the old container's resource.
						oldContainerResource.Detached(o.AsEObject())
					}
				}
			}
		} else {
			notifications = o.EBasicRemoveFromContainer(notifications)
			notifications = o.EBasicSetContainer(nil, -1, notifications)
		}
	}
	o.AsEObjectInternal().ESetInternalResource(newResource)
	return notifications
}

// EContainingFeature returns the feature of the container holding the object, nil when the object
// has no container.
func (o *AbstractEObject) EContainingFeature() EStructuralFeature {
	objectInternal := o.AsEObjectInternal()
	if container := objectInternal.EInternalContainer(); container != nil {
		containerFeatureID := objectInternal.EInternalContainerFeatureID()
		if containerFeatureID <= EOPPOSITE_FEATURE_BASE {
			return container.EClass().GetEStructuralFeature(EOPPOSITE_FEATURE_BASE - containerFeatureID)
		} else {
			return o.AsEObject().EClass().GetEStructuralFeature(containerFeatureID).(EReference).GetEOpposite()
		}
	}
	return nil
}

// EContainmentFeature returns the containment reference of the container holding the object, nil
// when the object has no container. It panics when the reference cannot be located.
func (o *AbstractEObject) EContainmentFeature() EReference {
	objectInternal := o.AsEObjectInternal()
	return eContainmentFeature(objectInternal, objectInternal.EInternalContainer(), objectInternal.EInternalContainerFeatureID())
}

// eContainmentFeature returns the containment reference holding o in container, from the feature
// ID of the container of o (see EObjectInternal.EInternalContainerFeatureID), nil when container
// is nil. It panics when the reference cannot be located.
func eContainmentFeature(o EObject, container EObject, containerFeatureID int) EReference {
	if container != nil {
		if containerFeatureID <= EOPPOSITE_FEATURE_BASE {
			feature := container.EClass().GetEStructuralFeature(EOPPOSITE_FEATURE_BASE - containerFeatureID)
			reference, isReference := feature.(EReference)
			if isReference {
				return reference
			}
		} else {
			feature := o.EClass().GetEStructuralFeature(containerFeatureID)
			if reference, isReference := feature.(EReference); isReference {
				if opposite := reference.GetEOpposite(); opposite != nil {
					return opposite
				}
			}
		}
		panic("The containment feature could not be located")
	}
	return nil
}

// EAllContents returns an iterator on the contents of the object, recursively.
func (o *AbstractEObject) EAllContents() EIterator {
	return newEAllContentsIterator(newEAllContentsFrame(o.AsEObject(), nil), nil)
}

// EFeatureID returns the ID of feature in the class of the object. It panics when the class has no
// such feature.
func (o *AbstractEObject) EFeatureID(feature EStructuralFeature) int {
	// the ID in the class of the object: under multiple inheritance, the ID of a feature of a super
	// type other than the first one differs from its ID in the class declaring it. GetFeatureID
	// searches from that ID: not a scan of all the features.
	featureID := o.AsEObject().EClass().GetFeatureID(feature)
	if featureID == -1 {
		panic("The feature '" + feature.GetName() + "' is not a valid feature")
	}
	return featureID
}

// EDerivedFeatureID converts the ID of a feature in container, a super type of the class of the
// object, into its ID in the class of the object: they differ when container is not its first
// super type. The generated classes override it for the features of their mixins.
func (o *AbstractEObject) EDerivedFeatureID(container EObject, featureID int) int {
	eClass := o.AsEObject().EClass()
	if containerClass, _ := container.(EClass); containerClass != nil && containerClass != eClass && eClass.GetEAllSuperTypes().Contains(containerClass) {
		if feature := containerClass.GetEStructuralFeature(featureID); feature != nil {
			return eClass.GetFeatureID(feature)
		}
	}
	return featureID
}

// EOperationID returns the ID of operation in the class of the object. It panics when the class
// has no such operation.
func (o *AbstractEObject) EOperationID(operation EOperation) int {
	// the ID in the class of the object, as for the features (EFeatureID)
	operationID := o.AsEObject().EClass().GetOperationID(operation)
	if operationID == -1 {
		panic("The operation '" + operation.GetName() + "' is not a valid operation")
	}
	return operationID
}

// EDerivedOperationID returns operationID: the generated classes override it for the operations
// of their mixins.
func (o *AbstractEObject) EDerivedOperationID(container EObject, operationID int) int {
	return operationID
}

// EGet returns the value of feature, resolving the proxies (EGetFromID). It panics when the class
// of the object has no such feature.
func (o *AbstractEObject) EGet(feature EStructuralFeature) any {
	return o.eGetFromFeature(feature, true)
}

// EGetResolve returns the value of feature, resolving the proxies when resolve is true
// (EGetFromID). It panics when the class of the object has no such feature.
func (o *AbstractEObject) EGetResolve(feature EStructuralFeature, resolve bool) any {
	return o.eGetFromFeature(feature, resolve)
}

// eGetFromFeature returns the value of feature (EGetFromID). It panics when the class of the object
// has no such feature.
func (o *AbstractEObject) eGetFromFeature(feature EStructuralFeature, resolve bool) any {
	internal := o.AsEObjectInternal()
	featureID := internal.EFeatureID(feature)
	if featureID >= 0 {
		return internal.EGetFromID(featureID, resolve)
	}
	panic("The feature '" + feature.GetName() + "' is not a valid feature")
}

// EGetFromID returns the value of the feature of ID featureID: the value of a dynamic feature,
// stored in EDynamicProperties, or EGetResolve for a static feature, whose value the generated
// classes return by overriding EGetFromID. It panics for an invalid featureID, or a dynamic
// feature of an object without dynamic properties.
func (o *AbstractEObject) EGetFromID(featureID int, resolve bool) any {
	internal := o.AsEObjectInternal()
	feature := internal.EClass().GetEStructuralFeature(featureID)
	if feature == nil {
		panic("Invalid featureID: " + strconv.Itoa(featureID))
	}
	dynamicFeatureID := featureID - internal.EStaticFeatureCount()
	if dynamicFeatureID < 0 {
		return internal.EGetResolve(feature, resolve)
	} else {
		properties := internal.EDynamicProperties()
		if properties != nil {
			return o.eDynamicPropertiesGet(properties, feature, dynamicFeatureID, resolve)
		} else {
			panic("EObject doesn't define any dynamic properties")
		}
	}
}

// eDynamicPropertiesGet returns the value of a dynamic feature: the container for a container
// reference, else the stored value, creating the list or the map of a many feature, the default
// value of an unset feature, and resolving a proxy when resolve is true.
func (o *AbstractEObject) eDynamicPropertiesGet(properties EDynamicProperties, dynamicFeature EStructuralFeature, dynamicFeatureID int, resolve bool) any {
	if IsContainer(dynamicFeature) {
		objInternal := o.AsEObjectInternal()
		featureID := objInternal.EClass().GetFeatureID(dynamicFeature)
		if objInternal.EInternalContainerFeatureID() == featureID {
			if resolve {
				return objInternal.EContainer()
			} else {
				return objInternal.EInternalContainer()
			}
		}
	} else {
		// retrieve value or compute it if empty
		result := properties.EDynamicGet(dynamicFeatureID)
		if result == nil {
			if dynamicFeature.IsMany() {
				result = o.eDynamicPropertiesCreateCollection(dynamicFeature)
				properties.EDynamicSet(dynamicFeatureID, result)
			} else if defaultValue := dynamicFeature.GetDefaultValue(); defaultValue != nil {
				result = defaultValue
			}
		} else if result == NIL {
			result = nil
		} else if resolve && IsProxy(dynamicFeature) {
			oldValue, _ := result.(EObject)
			if oldValue != nil && oldValue.EIsProxy() {
				newValue := o.EResolveProxy(oldValue)
				result = newValue
				if oldValue != newValue {
					properties.EDynamicSet(dynamicFeatureID, newValue)
					if IsContains(dynamicFeature) {
						var notifications ENotificationChain
						if !IsBidirectional(dynamicFeature) {
							featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
							oldObject := oldValue.(EObjectInternal)
							notifications = oldObject.EInverseRemove(o.AsEObject(), EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
							if newValue != nil {
								newObject := newValue.(EObjectInternal)
								notifications = newObject.EInverseAdd(o.AsEObject(), EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
							}
						} else {
							dynamicReference := dynamicFeature.(EReference)
							reverseFeature := dynamicReference.GetEOpposite()
							oldObject := oldValue.(EObjectInternal)
							featureID := oldObject.EClass().GetFeatureID(reverseFeature)
							notifications = oldObject.EInverseRemove(o.AsEObject(), featureID, nil, notifications)
							if newValue != nil {
								newObject := newValue.(EObjectInternal)
								featureID := newObject.EClass().GetFeatureID(reverseFeature)
								notifications = newObject.EInverseAdd(o.AsEObject(), featureID, nil, notifications)
							}
						}
						if notifications != nil {
							notifications.Dispatch()
						}
					}
					if o.ENotificationRequired() {
						o.ENotify(NewNotificationByFeature(o.AsEObject(), RESOLVE, dynamicFeature, oldValue, newValue, NO_INDEX))
					}
				}
			}
		} else if !resolve {
			// as the generated getters and EMF's basicList : a list that does not resolve its proxies
			if objects, _ := result.(EObjectList); objects != nil {
				return objects.GetUnResolvedList()
			}
		}
		return result
	}
	return nil
}

// eDynamicPropertiesCreateCollection returns the map of a dynamic map feature, or the list of
// another dynamic many feature.
func (o *AbstractEObject) eDynamicPropertiesCreateCollection(feature EStructuralFeature) EList {
	if IsMapType(feature) {
		return o.eDynamicPropertiesCreateMap(feature)
	}
	return o.eDynamicPropertiesCreateList(feature)
}

// eDynamicPropertiesCreateMap returns the map of a dynamic map feature.
func (o *AbstractEObject) eDynamicPropertiesCreateMap(feature EStructuralFeature) EMap {
	eClass := feature.GetEType().(EClass)
	reverseFeatureID := -1
	var reverseFeature EReference
	if ref, isRef := feature.(EReference); isRef {
		if reverseFeature = ref.GetEOpposite(); reverseFeature != nil {
			reverseFeatureID = reverseFeature.GetFeatureID()
		}
	}
	m := NewBasicEObjectMap(eClass, o.AsEObjectInternal(), o.AsEObject().EClass().GetFeatureID(feature), reverseFeatureID, feature.IsUnsettable())
	// the list maps the ID of the opposite in the class of each entry
	m.EList.(*basicEObjectMapList).oppositeReference = reverseFeature
	return m
}

// eDynamicPropertiesCreateList returns the list of a dynamic many feature: a list of data values
// for an attribute, a list of objects for a reference, with its containment and opposite.
func (o *AbstractEObject) eDynamicPropertiesCreateList(feature EStructuralFeature) EList {
	// the ID of the feature in the class of the object, not in the class declaring it
	featureID := o.AsEObject().EClass().GetFeatureID(feature)
	if attribute, isAttribute := feature.(EAttribute); isAttribute {
		return NewBasicEDataTypeList(o.AsEObjectInternal(), featureID, attribute.IsUnique(), attribute.IsUnsettable())
	} else if ref, isRef := feature.(EReference); isRef {
		inverse := false
		opposite := false
		containment := ref.IsContainment()
		reverseFeature := ref.GetEOpposite()
		reverseFeatureID := -1
		if containment {
			if reverseFeature != nil {
				reverseFeatureID = reverseFeature.GetFeatureID()
				inverse = true
				opposite = true
			} else {
				inverse = true
				opposite = false
			}
		} else {
			if reverseFeature != nil {
				reverseFeatureID = reverseFeature.GetFeatureID()
				inverse = true
				opposite = true
			} else {
				inverse = false
				opposite = false
			}
		}
		l := NewBasicEObjectList(o.AsEObjectInternal(), featureID, reverseFeatureID, containment, inverse, opposite, ref.IsResolveProxies(), ref.IsUnsettable())
		// reverseFeatureID is the ID in the class declaring the opposite: the list maps it in the
		// class of each element
		l.oppositeReference = reverseFeature
		return l
	}
	return nil
}

// ESet sets the value of feature (ESetFromID). It panics when the class of the object has no such
// feature.
func (o *AbstractEObject) ESet(feature EStructuralFeature, newValue any) {
	internal := o.AsEObjectInternal()
	featureID := internal.EFeatureID(feature)
	if featureID >= 0 {
		internal.ESetFromID(featureID, newValue)
	} else {
		panic("The feature '" + feature.GetName() + "' is not a valid feature")
	}
}

// panicUnhandledFeature panics for a static feature that no generated class handles in
// ESetFromID, EIsSetFromID or EUnsetFromID, such as an unchangeable feature: the package of a
// classifier, the derived attributes of a class. The generated classes handle their features in
// those methods, overriding them on the object AsEObjectInternal returns; a feature they do not
// handle reached this class. Delegating to ESet, EIsSet or EUnset, as these methods did, called
// ESetFromID, EIsSetFromID or EUnsetFromID again on that object, for the same ID: it recursed until
// the stack overflowed, a fatal error no recover catches. A malformed document, setting the
// package of a class, crashed the process decoding it. EMF throws an IllegalArgumentException.
func panicUnhandledFeature(feature EStructuralFeature, verb string) {
	panic("The feature '" + feature.GetName() + "' cannot be " + verb)
}

// ESetFromID sets the value of the feature of ID featureID: a dynamic feature in
// EDynamicProperties, updating the opposite or the container and notifying. A static feature is
// set by the generated classes, which override ESetFromID: one reaching this method is a feature
// no class sets, such as an unchangeable one, and it panics (see panicUnhandledFeature). It panics
// too for an invalid featureID, or a dynamic feature of an object without dynamic properties.
func (o *AbstractEObject) ESetFromID(featureID int, newValue any) {
	internal := o.AsEObjectInternal()
	feature := internal.EClass().GetEStructuralFeature(featureID)
	if feature == nil {
		panic("Invalid featureID: " + strconv.Itoa(featureID))
	}
	dynamicFeatureID := featureID - internal.EStaticFeatureCount()
	if dynamicFeatureID < 0 {
		panicUnhandledFeature(feature, "set")
	} else {
		properties := internal.EDynamicProperties()
		if properties != nil {
			o.eDynamicPropertiesSet(properties, feature, dynamicFeatureID, newValue)
		} else {
			panic("EObject doesn't define any dynamic properties")
		}
	}
}

// eDynamicPropertiesSet sets the value of a dynamic feature: the container for a container
// reference, updating the opposite or the containment of the old and the new value, and notifies.
func (o *AbstractEObject) eDynamicPropertiesSet(properties EDynamicProperties, dynamicFeature EStructuralFeature, dynamicFeatureID int, newValue any) {
	checkSameImplementation(o.interfaces, newValue)
	if newList, _ := newValue.(EList); newList != nil && dynamicFeature.IsMany() {
		// as the generated setters: the elements of the list of the feature are replaced, which keeps
		// its containment and opposites
		list := o.eDynamicPropertiesGet(properties, dynamicFeature, dynamicFeatureID, true).(EList)
		list.Clear()
		list.AddAll(newList)
	} else if IsContainer(dynamicFeature) {
		// container
		objInternal := o.AsEObjectInternal()
		featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
		oldContainer := objInternal.EInternalContainer()
		newContainer, _ := newValue.(EObjectInternal)
		if newContainer != oldContainer || (newContainer != nil && objInternal.EInternalContainerFeatureID() != featureID) {
			// as EMF's container setting delegate (EStructuralFeatureImpl.InverseUpdatingFeature)
			if newContainer != nil && IsAncestor(o.AsEObject(), newContainer) {
				panic("recursive containment not allowed: the new container is contained by the object")
			}
			var notifications ENotificationChain
			if oldContainer != nil {
				notifications = o.EBasicRemoveFromContainer(notifications)
			}
			if newContainer != nil {
				reverseFeature := dynamicFeature.(EReference).GetEOpposite()
				featureID := newContainer.EClass().GetFeatureID(reverseFeature)
				notifications = newContainer.EInverseAdd(o.AsEObject(), featureID, nil, notifications)
			}
			notifications = o.EBasicSetContainer(newContainer, featureID, notifications)
			if notifications != nil {
				notifications.Dispatch()
			}
		} else if o.ENotificationRequired() {
			o.ENotify(NewNotificationByFeature(o.AsEObject(), SET, dynamicFeature, newValue, newValue, NO_INDEX))
		}
	} else if IsBidirectional(dynamicFeature) || IsContains(dynamicFeature) {
		// inverse - opposite
		oldStored := properties.EDynamicGet(dynamicFeatureID)
		oldValue := oldStored
		if oldValue == NIL {
			oldValue = nil
		}
		newStored, _ := eDynamicStoredValue(properties, dynamicFeature, newValue)
		// nil set to an unset unsettable reference sets it: it has no inverse to update
		if oldValue != newValue || oldStored != newStored {
			var notifications ENotificationChain
			oldObject, _ := oldValue.(EObjectInternal)
			newObject, _ := newValue.(EObjectInternal)

			if !IsBidirectional(dynamicFeature) {
				featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
				if oldObject != nil {
					notifications = oldObject.EInverseRemove(o.AsEObject(), EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
				}
				if newObject != nil {
					notifications = newObject.EInverseAdd(o.AsEObject(), EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
				}
			} else {
				dynamicReference := dynamicFeature.(EReference)
				reverseFeature := dynamicReference.GetEOpposite()
				if oldObject != nil {
					featureID := oldObject.EClass().GetFeatureID(reverseFeature)
					notifications = oldObject.EInverseRemove(o.AsEObject(), featureID, nil, notifications)
				}
				if newObject != nil {
					featureID := newObject.EClass().GetFeatureID(reverseFeature)
					notifications = newObject.EInverseAdd(o.AsEObject(), featureID, nil, notifications)
				}
			}
			// basic set
			properties.EDynamicSet(dynamicFeatureID, newStored)

			// create notification
			if o.ENotificationRequired() {
				notification := NewNotificationByFeature(o.AsEObject(), SET, dynamicFeature, oldValue, newValue, NO_INDEX)
				if notifications != nil {
					notifications.Add(notification)
				} else {
					notifications = notification
				}
			}

			// notify
			if notifications != nil {
				notifications.Dispatch()
			}
		} else if o.ENotificationRequired() {
			// the current value: no inverse to update, but the "touch" SET is notified, as EMF's
			// InternalSettingDelegateSingleEObject.dynamicSet and the dynamic attributes (audit A14)
			o.ENotify(NewNotificationByFeature(o.AsEObject(), SET, dynamicFeature, oldValue, newValue, NO_INDEX))
		}
	} else {
		// basic set
		oldStored := properties.EDynamicGet(dynamicFeatureID)
		newStored, notifiedValue := eDynamicStoredValue(properties, dynamicFeature, newValue)
		properties.EDynamicSet(dynamicFeatureID, newStored)

		// notify
		if o.ENotificationRequired() {
			o.ENotify(NewNotificationByFeature(o.AsEObject(), SET, dynamicFeature, eDynamicValue(dynamicFeature, oldStored), notifiedValue, NO_INDEX))
		}
	}
}

// eDynamicStoredValue returns the value EDynamicSet stores for newValue set to a single-valued
// feature, and the new value to notify, as EMF does: nil set to an attribute whose type has a
// default value (a number, a bool...) stores no value, and notifies the default value of the
// feature; nil set to an unsettable feature, or to an attribute with a default value, stores NIL
// in the properties that keep it.
func eDynamicStoredValue(properties EDynamicProperties, feature EStructuralFeature, newValue any) (stored any, notified any) {
	if newValue != nil {
		return newValue, newValue
	}
	if _, isAttribute := feature.(EAttribute); isAttribute {
		if eType := feature.GetEType(); eType != nil && eType.GetDefaultValue() != nil {
			return nil, feature.GetDefaultValue()
		}
		if !feature.IsUnsettable() && feature.GetDefaultValue() == nil {
			return nil, nil
		}
	} else if !feature.IsUnsettable() {
		return nil, nil
	}
	if _, keepsNil := properties.(eNilDynamicProperties); keepsNil {
		return NIL, nil
	}
	return nil, nil
}

// eDynamicValue returns the value of a single-valued feature whose stored value is stored: nil for
// NIL, the default value of the feature for no value.
func eDynamicValue(feature EStructuralFeature, stored any) any {
	switch stored {
	case nil:
		return eDynamicDefaultValue(feature)
	case NIL:
		return nil
	}
	return stored
}

// eDynamicDefaultValue returns the default value of a single-valued feature: nil for a reference.
func eDynamicDefaultValue(feature EStructuralFeature) any {
	if _, isAttribute := feature.(EAttribute); isAttribute {
		return feature.GetDefaultValue()
	}
	return nil
}

// EIsSet returns true when feature is set (EIsSetFromID). It panics when the class of the object
// has no such feature.
func (o *AbstractEObject) EIsSet(feature EStructuralFeature) bool {
	internal := o.AsEObjectInternal()
	featureID := internal.EFeatureID(feature)
	if featureID >= 0 {
		return internal.EIsSetFromID(featureID)
	}
	panic("The feature '" + feature.GetName() + "' is not a valid feature")
}

// EIsSetFromID returns true when the feature of ID featureID is set: a dynamic feature in
// EDynamicProperties. The generated classes answer for a static feature by overriding
// EIsSetFromID: one reaching this method panics (see panicUnhandledFeature). It panics too for an
// invalid featureID, or a dynamic feature of an object without dynamic properties.
func (o *AbstractEObject) EIsSetFromID(featureID int) bool {
	internal := o.AsEObjectInternal()
	feature := internal.EClass().GetEStructuralFeature(featureID)
	if feature == nil {
		panic("Invalid featureID: " + strconv.Itoa(featureID))
	}
	dynamicFeatureID := featureID - internal.EStaticFeatureCount()
	if dynamicFeatureID < 0 {
		panicUnhandledFeature(feature, "checked")
		return false
	} else {
		properties := o.AsEObjectInternal().EDynamicProperties()
		if properties != nil {
			return o.eDynamicPropertiesIsSet(properties, feature, dynamicFeatureID)
		} else {
			panic("EObject doesn't define any dynamic properties")
		}
	}
}

// eDynamicPropertiesIsSet returns true when a dynamic feature is set: for a container reference,
// when the object has a container through it.
func (o *AbstractEObject) eDynamicPropertiesIsSet(properties EDynamicProperties, dynamicFeature EStructuralFeature, dynamicFeatureID int) bool {
	if IsContainer(dynamicFeature) {
		objInternal := o.AsEObjectInternal()
		featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
		return objInternal.EInternalContainerFeatureID() == featureID && objInternal.EInternalContainer() != nil
	} else if !properties.EDynamicIsSet(dynamicFeatureID) {
		return false
	} else if dynamicFeature.IsMany() {
		// the list of a many feature is created by its first read: as in EMF, its list tells whether
		// it is set, not its existence
		if list, _ := properties.EDynamicGet(dynamicFeatureID).(EList); list != nil {
			return isSetList(list)
		}
	}
	return true
}

// EUnset unsets feature (EUnsetFromID). It panics when the class of the object has no such feature.
func (o *AbstractEObject) EUnset(feature EStructuralFeature) {
	internal := o.AsEObjectInternal()
	featureID := internal.EFeatureID(feature)
	if featureID >= 0 {
		internal.EUnsetFromID(featureID)
	} else {
		panic("The feature '" + feature.GetName() + "' is not a valid feature")
	}
}

// EUnsetFromID unsets the feature of ID featureID: a dynamic feature in EDynamicProperties,
// updating the opposite or the container and notifying. A static feature is unset by the
// generated classes, which override EUnsetFromID: one reaching this method panics (see
// panicUnhandledFeature). It panics too for an invalid featureID, or a dynamic feature of an
// object without dynamic properties.
func (o *AbstractEObject) EUnsetFromID(featureID int) {
	internal := o.AsEObjectInternal()
	feature := internal.EClass().GetEStructuralFeature(featureID)
	if feature == nil {
		panic("Invalid featureID: " + strconv.Itoa(featureID))
	}
	dynamicFeatureID := featureID - internal.EStaticFeatureCount()
	if dynamicFeatureID < 0 {
		panicUnhandledFeature(feature, "unset")
	} else {
		properties := internal.EDynamicProperties()
		if properties != nil {
			o.eDynamicPropertiesUnset(properties, feature, dynamicFeatureID)
		} else {
			panic("EObject doesn't define any dynamic properties")
		}
	}
}

// eDynamicPropertiesUnset unsets a dynamic feature, updating the opposite or the containment of the
// old value, and notifies.
func (o *AbstractEObject) eDynamicPropertiesUnset(properties EDynamicProperties, dynamicFeature EStructuralFeature, dynamicFeatureID int) {
	if IsContainer(dynamicFeature) {
		if o.AsEObjectInternal().EInternalContainer() != nil {
			featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
			notifications := o.EBasicRemoveFromContainer(nil)
			notifications = o.EBasicSetContainer(nil, featureID, notifications)
			if notifications != nil {
				notifications.Dispatch()
			}
		} else if o.ENotificationRequired() {
			o.ENotify(NewNotificationByFeature(o.AsEObject(), SET, dynamicFeature, nil, nil, NO_INDEX))
		}
	} else if dynamicFeature.IsMany() {
		// as EMF, the list is kept and unset: cleared, which updates the containment and the opposites
		// of its elements and notifies, and for an unsettable feature made unset
		value := properties.EDynamicGet(dynamicFeatureID)
		if value == nil {
			value = o.eDynamicPropertiesCreateCollection(dynamicFeature)
			properties.EDynamicSet(dynamicFeatureID, value)
		}
		if list, _ := value.(EList); list != nil {
			unsetList(list)
		}
	} else if IsBidirectional(dynamicFeature) || IsContains(dynamicFeature) {
		// inverse - opposite
		oldValue := properties.EDynamicGet(dynamicFeatureID)
		if oldValue == NIL {
			oldValue = nil
		}
		var notifications ENotificationChain
		if oldObject, _ := oldValue.(EObjectInternal); oldObject != nil {
			if !IsBidirectional(dynamicFeature) {
				featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
				notifications = oldObject.EInverseRemove(o.AsEObject(), EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
			} else {
				reverseFeature := dynamicFeature.(EReference).GetEOpposite()
				featureID := oldObject.EClass().GetFeatureID(reverseFeature)
				notifications = oldObject.EInverseRemove(o.AsEObject(), featureID, nil, notifications)
			}
		}
		// basic unset
		properties.EDynamicUnset(dynamicFeatureID)

		// create notification: UNSET for an unsettable feature, else SET, as EMF
		if o.ENotificationRequired() {
			notification := NewNotificationByFeature(o.AsEObject(), unsetEventType(dynamicFeature), dynamicFeature, oldValue, nil, NO_INDEX)
			if notifications != nil {
				notifications.Add(notification)
			} else {
				notifications = notification
			}
		}

		// notify
		if notifications != nil {
			notifications.Dispatch()
		}
	} else {
		oldStored := properties.EDynamicGet(dynamicFeatureID)
		properties.EDynamicUnset(dynamicFeatureID)
		// as EMF: UNSET for an unsettable feature, else SET, to the default value of the feature
		if o.ENotificationRequired() {
			o.ENotify(NewNotificationByFeature(o.AsEObject(), unsetEventType(dynamicFeature), dynamicFeature, eDynamicValue(dynamicFeature, oldStored), eDynamicDefaultValue(dynamicFeature), NO_INDEX))
		}
	}
}

// unsetEventType returns the type of the notification of the unset of a single-valued feature:
// UNSET for an unsettable feature, else SET.
func unsetEventType(feature EStructuralFeature) EventType {
	if feature.IsUnsettable() {
		return UNSET
	}
	return SET
}

// EInvoke invokes operation with arguments (EInvokeFromID). It panics when the class of the object
// has no such operation.
func (o *AbstractEObject) EInvoke(operation EOperation, arguments EList) any {
	operationID := o.AsEObjectInternal().EOperationID(operation)
	if operationID >= 0 {
		return o.AsEObjectInternal().EInvokeFromID(operationID, arguments)
	}
	panic("The operation '" + operation.GetName() + "' is not a valid operation")
}

// EInvokeFromID returns nil: the generated classes override it to invoke their operations. It
// panics for an invalid operationID.
func (o *AbstractEObject) EInvokeFromID(operationID int, arguments EList) any {
	operation := o.AsEObject().EClass().GetEOperation(operationID)
	if operation == nil {
		panic("Invalid operationID: " + strconv.Itoa(operationID))
	}
	return nil
}

// EInverseAdd updates the object when the opposite of one of its features now references otherEnd
// (see EObjectInternal.EInverseAdd) and returns the notifications to dispatch.
func (o *AbstractEObject) EInverseAdd(otherEnd EObject, featureID int, baseClass EClass, n ENotificationChain) ENotificationChain {
	notifications := n
	if featureID >= 0 {
		if baseClass != nil {
			featureID = o.AsEObjectInternal().EDerivedFeatureID(baseClass, featureID)
		}
		return o.AsEObjectInternal().EBasicInverseAdd(otherEnd, featureID, notifications)
	} else {
		notifications = o.EBasicRemoveFromContainer(notifications)
		return o.EBasicSetContainer(otherEnd, featureID, notifications)
	}
}

// EInverseRemove updates the object when the opposite of one of its features no longer references
// otherEnd (see EObjectInternal.EInverseRemove) and returns the notifications to dispatch.
func (o *AbstractEObject) EInverseRemove(otherEnd EObject, featureID int, baseClass EClass, n ENotificationChain) ENotificationChain {
	if featureID >= 0 {
		if baseClass != nil {
			featureID = o.AsEObjectInternal().EDerivedFeatureID(baseClass, featureID)
		}
		return o.AsEObjectInternal().EBasicInverseRemove(otherEnd, featureID, n)
	} else {
		return o.EBasicSetContainer(nil, featureID, n)
	}
}

// EResolveProxy returns the object proxy designates, resolved in the resource set of the object,
// or proxy when it cannot be resolved.
func (o *AbstractEObject) EResolveProxy(proxy EObject) EObject {
	return ResolveInObject(proxy, o.GetInterfaces().(EObject))
}

// EBasicInverseAdd adds otherEnd to the dynamic feature of ID featureID, without updating
// otherEnd, and returns the notifications to dispatch: the generated classes override it for their
// static features. It panics for a dynamic feature of an object without dynamic properties.
func (o *AbstractEObject) EBasicInverseAdd(otherEnd EObject, featureID int, notifications ENotificationChain) ENotificationChain {
	feature := o.AsEObject().EClass().GetEStructuralFeature(featureID)
	dynamicFeatureID := featureID - o.AsEObjectInternal().EStaticFeatureCount()
	if dynamicFeatureID >= 0 {
		properties := o.AsEObjectInternal().EDynamicProperties()
		if properties != nil {
			return o.eDynamicPropertiesInverseAdd(properties, otherEnd, feature, dynamicFeatureID, notifications)
		} else {
			panic("EObject doesn't define any dynamic properties")
		}
	}
	return notifications
}

// eDynamicPropertiesInverseAdd adds otherEnd to a dynamic feature, without updating otherEnd: to
// the list of a many feature, as the container for a container reference, else as the value,
// removing the old value from its opposite.
func (o *AbstractEObject) eDynamicPropertiesInverseAdd(properties EDynamicProperties, otherEnd EObject, dynamicFeature EStructuralFeature, dynamicFeatureID int, notifications ENotificationChain) ENotificationChain {
	if dynamicFeature.IsMany() {
		value := properties.EDynamicGet(dynamicFeatureID)
		if value == nil {
			value = o.eDynamicPropertiesCreateCollection(dynamicFeature)
			properties.EDynamicSet(dynamicFeatureID, value)
		}
		if list, _ := value.(ENotifyingList); list != nil {
			return list.AddWithNotification(otherEnd, notifications)
		}
	} else if IsContainer(dynamicFeature) {
		msgs := notifications
		if o.AsEObjectInternal().EInternalContainer() != nil {
			msgs = o.EBasicRemoveFromContainer(msgs)
		}
		featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
		return o.EBasicSetContainer(otherEnd, featureID, msgs)
	} else {
		// inverse - opposite
		oldValue := properties.EDynamicGet(dynamicFeatureID)
		if oldValue == NIL {
			oldValue = nil
		}
		oldObject, _ := oldValue.(EObject)
		if oldObject != nil {
			if IsContains(dynamicFeature) {
				featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
				notifications = oldObject.(EObjectInternal).EInverseRemove(o.AsEObject(), EOPPOSITE_FEATURE_BASE-featureID, nil, notifications)
			} else if IsBidirectional(dynamicFeature) {
				dynamicReference := dynamicFeature.(EReference)
				reverseFeature := dynamicReference.GetEOpposite()
				featureID := oldObject.EClass().GetFeatureID(reverseFeature)
				notifications = oldObject.(EObjectInternal).EInverseRemove(o.AsEObject(), featureID, nil, notifications)
			}
		}

		// set current value
		properties.EDynamicSet(dynamicFeatureID, otherEnd)

		// create notification
		if o.ENotificationRequired() {
			notification := NewNotificationByFeature(o.AsEObject(), SET, dynamicFeature, oldValue, otherEnd, NO_INDEX)
			if notifications != nil {
				notifications.Add(notification)
			} else {
				notifications = notification
			}
		}
	}
	return notifications
}

// EBasicInverseRemove removes otherEnd from the dynamic feature of ID featureID, without updating
// otherEnd, and returns the notifications to dispatch: the generated classes override it for their
// static features. It panics for a dynamic feature of an object without dynamic properties.
func (o *AbstractEObject) EBasicInverseRemove(otherEnd EObject, featureID int, notifications ENotificationChain) ENotificationChain {
	feature := o.AsEObject().EClass().GetEStructuralFeature(featureID)
	dynamicFeatureID := featureID - o.AsEObjectInternal().EStaticFeatureCount()
	if dynamicFeatureID >= 0 {
		properties := o.AsEObjectInternal().EDynamicProperties()
		if properties != nil {
			return o.eDynamicPropertiesInverseRemove(properties, otherEnd, feature, dynamicFeatureID, notifications)
		} else {
			panic("EObject doesn't define any dynamic properties")
		}
	}
	return notifications
}

// eDynamicPropertiesInverseRemove removes otherEnd from a dynamic feature, without updating
// otherEnd: from the list of a many feature, as the container for a container reference, else
// unsetting the value.
func (o *AbstractEObject) eDynamicPropertiesInverseRemove(properties EDynamicProperties, otherEnd EObject, dynamicFeature EStructuralFeature, dynamicFeatureID int, notifications ENotificationChain) ENotificationChain {
	if dynamicFeature.IsMany() {
		value := properties.EDynamicGet(dynamicFeatureID)
		if value != nil {
			if list, _ := value.(ENotifyingList); list != nil {
				return list.RemoveWithNotification(otherEnd, notifications)
			}
		}
	} else if IsContainer(dynamicFeature) {
		featureID := o.AsEObject().EClass().GetFeatureID(dynamicFeature)
		return o.EBasicSetContainer(nil, featureID, notifications)
	} else {
		oldValue := properties.EDynamicGet(dynamicFeatureID)
		if oldValue == NIL {
			oldValue = nil
		}
		properties.EDynamicUnset(dynamicFeatureID)

		// create notification: UNSET for an unsettable feature, else SET, as EMF
		if o.ENotificationRequired() {
			notification := NewNotificationByFeature(o.AsEObject(), unsetEventType(dynamicFeature), dynamicFeature, oldValue, nil, NO_INDEX)
			if notifications != nil {
				notifications.Add(notification)
			} else {
				notifications = notification
			}
		}
	}
	return notifications
}

// EBasicSetContainer sets the container of the object and its feature ID, without updating the
// old or the new container: it removes the object from the resource it is directly in when the new
// containment does not resolve proxies, notifies the resources the object leaves or joins
// (Detached, Attached) and adds the SET notifications of the container features to the returned
// notifications.
func (o *AbstractEObject) EBasicSetContainer(newContainer EObject, newContainerFeatureID int, n ENotificationChain) ENotificationChain {
	checkSameImplementation(newContainer, o.interfaces)
	notifications := n
	objInternal := o.AsEObjectInternal()
	oldResource := objInternal.EInternalResource()
	oldContainer := objInternal.EInternalContainer()
	oldContainerFeatureID := objInternal.EInternalContainerFeatureID()
	oldContainerInternal, _ := oldContainer.(EObjectInternal)
	newContainerInternal, _ := newContainer.(EObjectInternal)

	// resource
	var newResource EResource
	if oldResource != nil {
		if newContainerInternal != nil && !eContainmentFeature(o.AsEObject(), newContainerInternal, newContainerFeatureID).IsResolveProxies() {
			list := oldResource.GetContents().(ENotifyingList)
			notifications = list.RemoveWithNotification(o.AsEObject(), notifications)
			objInternal.ESetInternalResource(nil)
			newResource = newContainerInternal.EResource()
		} else {
			oldResource = nil
		}
	} else {
		if oldContainerInternal != nil {
			oldResource = oldContainerInternal.EResource()
		}

		if newContainerInternal != nil {
			newResource = newContainerInternal.EResource()
		}
	}

	// detach object from resource
	// container is correctly set to the old value
	if oldResource != nil && oldResource != newResource {
		oldResource.Detached(o.AsEObject())
	}

	// internal set
	objInternal.ESetInternalContainer(newContainer, newContainerFeatureID)

	// attach object to resource
	// container is correctly set to the new value
	if newResource != nil && newResource != oldResource {
		newResource.Attached(o.AsEObject())
	}

	// notification
	if o.ENotificationRequired() {
		if oldContainer != nil && oldContainerFeatureID >= 0 && oldContainerFeatureID != newContainerFeatureID {
			notification := NewNotificationByFeatureID(o.AsEObject(), SET, oldContainerFeatureID, oldContainer, nil, -1)
			if notifications != nil {
				notifications.Add(notification)
			} else {
				notifications = notification
			}
		}
		if newContainerFeatureID >= 0 {
			var c EObject
			if oldContainerFeatureID == newContainerFeatureID {
				c = oldContainer
			}
			notification := NewNotificationByFeatureID(o.AsEObject(), SET, newContainerFeatureID, c, newContainer, -1)
			if notifications != nil {
				notifications.Add(notification)
			} else {
				notifications = notification
			}
		}
	}
	return notifications
}

// EBasicRemoveFromContainer removes the object from the feature of its container holding it
// (EInverseRemove of the container) and returns the notifications to dispatch. The container of the
// object is left unchanged (EBasicSetContainer).
func (o *AbstractEObject) EBasicRemoveFromContainer(notifications ENotificationChain) ENotificationChain {
	objInternal := o.AsEObjectInternal()
	if objInternal.EInternalContainerFeatureID() >= 0 {
		return o.EBasicRemoveFromContainerFeature(notifications)
	} else {
		if containerInternal, _ := objInternal.EInternalContainer().(EObjectInternal); containerInternal != nil {
			return containerInternal.EInverseRemove(o.AsEObject(), EOPPOSITE_FEATURE_BASE-objInternal.EInternalContainerFeatureID(), nil, notifications)
		}
	}
	return notifications
}

// EBasicRemoveFromContainerFeature removes the object from the containment reference of its
// container, the opposite of the container reference of the object, and returns the notifications
// to dispatch.
func (o *AbstractEObject) EBasicRemoveFromContainerFeature(notifications ENotificationChain) ENotificationChain {
	objInternal := o.AsEObjectInternal()
	reference, isReference := o.AsEObject().EClass().GetEStructuralFeature(objInternal.EInternalContainerFeatureID()).(EReference)
	if isReference {
		inverseFeature := reference.GetEOpposite()
		if containerInternal, _ := objInternal.EInternalContainer().(EObjectInternal); containerInternal != nil && inverseFeature != nil {
			// the ID of the opposite in the class of the container, not in the class declaring it
			featureID := containerInternal.EClass().GetFeatureID(inverseFeature)
			if featureID == -1 {
				featureID = inverseFeature.GetFeatureID()
			}
			return containerInternal.EInverseRemove(o.AsEObject(), featureID, nil, notifications)
		}
	}
	return notifications
}

// EObjectForFragmentSegment returns the object a segment of a URI fragment designates among the
// contents of the object: "@feature" or "@feature.index", nil when there is no such object. A
// segment it cannot interpret (no '@', an unknown feature, an invalid index, a value that is not an
// object) designates no object: it comes from a document, and a panic left through the getter that
// resolved a proxy, far from the load (audit A04/D03). EMF throws, and EcoreUtil.resolve ignores it.
func (o *AbstractEObject) EObjectForFragmentSegment(uriSegment string) EObject {
	if len(uriSegment) == 0 || uriSegment[0] != '@' {
		return nil
	}
	eClass := o.AsEObject().EClass()
	r, _ := utf8.DecodeLastRuneInString(uriSegment)
	if index := strings.LastIndex(uriSegment, "."); index != -1 && unicode.IsDigit(r) {
		pos, err := strconv.Atoi(uriSegment[index+1:])
		if err != nil || pos < 0 {
			return nil
		}
		eFeature := eClass.GetEStructuralFeatureFromName(uriSegment[1:index])
		if eFeature == nil {
			return nil
		}
		if list, _ := o.AsEObject().EGetResolve(eFeature, false).(EList); list != nil && pos < list.Size() {
			eObject, _ := list.Get(pos).(EObject)
			return eObject
		}
		return nil
	}
	eFeature := eClass.GetEStructuralFeatureFromName(uriSegment[1:])
	if eFeature == nil {
		return nil
	}
	eObject, _ := o.AsEObject().EGetResolve(eFeature, false).(EObject)
	return eObject
}

// EURIFragmentSegment returns the segment of URI fragment designating object in feature of the
// object: "@feature", or "@feature.index" for a many feature.
func (o *AbstractEObject) EURIFragmentSegment(feature EStructuralFeature, object EObject) string {
	s := "@"
	s += feature.GetName()
	if feature.IsMany() {
		v := o.AsEObject().EGetResolve(feature, false)
		i := v.(EList).IndexOf(object)
		s += "." + strconv.Itoa(i)
	}
	return s
}
