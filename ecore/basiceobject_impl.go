// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

type basicEObjectImplProperties struct {
	proxyURI        *URI
	contents        *eContentsList
	crossReferences *eContentsList
}

type BasicEObjectImpl struct {
	AbstractEObject
	adapters           EList
	resource           EResource
	container          EObject
	properties         *basicEObjectImplProperties
	containerFeatureID int
	deliver            bool
	proxy              bool
}

func (o *BasicEObjectImpl) Initialize() {
	o.deliver = true
	o.containerFeatureID = -1
}

func (o *BasicEObjectImpl) getObjectProperties() *basicEObjectImplProperties {
	if o.properties == nil {
		o.properties = new(basicEObjectImplProperties)
	}
	return o.properties
}

func (o *BasicEObjectImpl) EDeliver() bool {
	return o.deliver
}

func (o *BasicEObjectImpl) ESetDeliver(deliver bool) {
	o.deliver = deliver
}

func (o *BasicEObjectImpl) EAdapters() EList {
	if o.adapters == nil {
		o.adapters = newNotifierAdapterList(&o.AbstractENotifier)
	}
	return o.adapters
}

// EBasicHasAdapters is true when the object has at least one adapter, as EMF's
// BasicNotifierImpl.eBasicHasAdapters: the empty list created by a mere read is no adapter.
func (o *BasicEObjectImpl) EBasicHasAdapters() bool {
	return o.adapters != nil && !o.adapters.Empty()
}

func (o *BasicEObjectImpl) EBasicAdapters() EList {
	return o.adapters
}

// EIsProxy ...
func (o *BasicEObjectImpl) EIsProxy() bool {
	return o.proxy
}

// EProxyURI ...
func (o *BasicEObjectImpl) EProxyURI() *URI {
	if o.proxy {
		return o.getObjectProperties().proxyURI
	} else {
		return nil
	}
}

// ESetProxyURI ...
func (o *BasicEObjectImpl) ESetProxyURI(uri *URI) {
	o.proxy = uri != nil
	o.getObjectProperties().proxyURI = uri
}

// EContents returns a view of the values of the containment features of the class, as the
// compact objects. The view is kept while the features are those of the current class: a new
// class (SetEClass) or a change of the features of the class rebuilds it (audit A13).
func (o *BasicEObjectImpl) EContents() EList {
	properties := o.getObjectProperties()
	eObject := o.AsEObject()
	features := eObject.EClass().GetEContainmentFeatures()
	if properties.contents == nil || properties.contents.features != features {
		properties.contents = newEContentsList(eObject, features, true)
	}
	return properties.contents
}

// ECrossReferences returns a view of the values of the cross reference features of the class, as
// the compact objects. The view is kept while the features are those of the current class.
func (o *BasicEObjectImpl) ECrossReferences() EList {
	properties := o.getObjectProperties()
	eObject := o.AsEObject()
	features := eObject.EClass().GetECrossReferenceFeatures()
	if properties.crossReferences == nil || properties.crossReferences.features != features {
		properties.crossReferences = newEContentsList(eObject, features, true)
	}
	return properties.crossReferences
}

// ESetContainer ...
func (o *BasicEObjectImpl) ESetInternalContainer(newContainer EObject, newContainerFeatureID int) {
	o.container = newContainer
	o.containerFeatureID = newContainerFeatureID
}

func (o *BasicEObjectImpl) EInternalContainer() EObject {
	return o.container
}

func (o *BasicEObjectImpl) EInternalContainerFeatureID() int {
	return o.containerFeatureID
}

// EInternalResource ...
func (o *BasicEObjectImpl) EInternalResource() EResource {
	return o.resource
}

// ESetInternalResource ...
func (o *BasicEObjectImpl) ESetInternalResource(resource EResource) {
	o.resource = resource
}
