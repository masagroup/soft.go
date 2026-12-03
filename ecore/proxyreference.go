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

// proxyReference is a single reference whose proxy is resolved by its getter, in place of the
// generated field of a metamodel class: a metamodel is read by concurrent goroutines once loaded,
// and the getter writes the object it resolves. Its value is never changed, but replaced.
type proxyReference[T EObject] struct {
	value atomic.Pointer[proxyReferenceValue[T]]
}

// proxyReferenceValue is a value of a proxyReference. It is never changed.
type proxyReferenceValue[T EObject] struct {
	object T
}

// get returns the object, nil for none.
func (r *proxyReference[T]) get() (object T) {
	if v := r.value.Load(); v != nil {
		object = v.object
	}
	return
}

// set replaces the object, and returns the previous one.
func (r *proxyReference[T]) set(object T) (old T) {
	var v *proxyReferenceValue[T]
	if any(object) != nil {
		v = &proxyReferenceValue[T]{object: object}
	}
	if previous := r.value.Swap(v); previous != nil {
		old = previous.object
	}
	return
}

// resolve returns the object, resolved with resolveProxy when it is a proxy. The resolved object
// replaces the proxy unless the object changed meanwhile: resolved then reports it, with the proxy.
func (r *proxyReference[T]) resolve(resolveProxy func(EObject) EObject) (object T, proxy T, resolved bool) {
	v := r.value.Load()
	if v == nil {
		return object, proxy, false
	}
	if !v.object.EIsProxy() {
		return v.object, proxy, false
	}
	newObject, _ := resolveProxy(v.object).(T)
	if any(newObject) == nil || any(newObject) == any(v.object) {
		return v.object, proxy, false
	}
	if !r.value.CompareAndSwap(v, &proxyReferenceValue[T]{object: newObject}) {
		// set, or resolved by another reader, meanwhile
		return r.get(), proxy, false
	}
	return newObject, v.object, true
}
