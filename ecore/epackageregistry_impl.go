// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import "sync"

// EPackageRegistryImpl is safe for concurrent use: lookups take no lock, and a supplied package
// is made once, by the first lookup of its nsURI.
type EPackageRegistryImpl struct {
	packages  sync.Map // nsURI -> EPackage or *packageSupplier
	factories sync.Map // nsURI -> EFactory
	delegate  EPackageRegistry
}

// packageSupplier is a supplier registered with PutSupplier. Its first successful call makes the
// package that replaces it in the registry; concurrent lookups wait for that call.
type packageSupplier struct {
	mutex    sync.Mutex
	supplier func() EPackage
	pack     EPackage
}

func NewEPackageRegistryImpl() *EPackageRegistryImpl {
	return &EPackageRegistryImpl{}
}

func NewEPackageRegistryImplWithDelegate(delegate EPackageRegistry) *EPackageRegistryImpl {
	return &EPackageRegistryImpl{delegate: delegate}
}

func (r *EPackageRegistryImpl) RegisterPackage(pack EPackage) {
	r.packages.Store(pack.GetNsURI(), pack)
}

// UnregisterPackage removes pack, not another package of its nsURI, and finds it under the nsURI
// it was registered with when its nsURI changed since: it removed the entry of the nsURI of pack,
// whichever package it held, and left pack under its old nsURI (port of soft.ts audit D14).
func (r *EPackageRegistryImpl) UnregisterPackage(pack EPackage) {
	if r.packages.CompareAndDelete(pack.GetNsURI(), pack) {
		return
	}
	r.packages.Range(func(nsURI, value any) bool {
		if value == pack {
			r.packages.CompareAndDelete(nsURI, pack)
		}
		return true
	})
}

func (r *EPackageRegistryImpl) PutPackage(nsURI string, pack EPackage) {
	r.packages.Store(nsURI, pack)
}

func (r *EPackageRegistryImpl) PutSupplier(nsURI string, supplier func() EPackage) {
	r.packages.Store(nsURI, &packageSupplier{supplier: supplier})
}

func (r *EPackageRegistryImpl) RemovePackage(nsURI string) {
	r.packages.Delete(nsURI)
}

func (r *EPackageRegistryImpl) doGetPackage(nsURI string) EPackage {
	switch p := r.loadPackage(nsURI).(type) {
	case EPackage:
		return p
	case *packageSupplier:
		p.mutex.Lock()
		defer p.mutex.Unlock()
		if p.pack == nil {
			// the supplied package replaces its supplier: the next lookups return the same package
			if p.pack = p.supplier(); p.pack != nil {
				r.packages.CompareAndSwap(nsURI, p, p.pack)
			}
		}
		return p.pack
	}
	return nil
}

func (r *EPackageRegistryImpl) loadPackage(nsURI string) any {
	p, _ := r.packages.Load(nsURI)
	return p
}

func (r *EPackageRegistryImpl) GetPackage(nsURI string) EPackage {
	if p := r.doGetPackage(nsURI); p != nil {
		return p
	} else if r.delegate != nil {
		return r.delegate.GetPackage(nsURI)
	}
	return nil
}

func (r *EPackageRegistryImpl) PutFactory(nsURI string, factory EFactory) {
	r.factories.Store(nsURI, factory)
}

func (r *EPackageRegistryImpl) RemoveFactory(nsURI string) {
	r.factories.Delete(nsURI)
}

func (r *EPackageRegistryImpl) RegisterFactory(factory EFactory) {
	r.PutFactory(getFactoryNsURI(factory), factory)
}

func (r *EPackageRegistryImpl) UnregisterFactory(factory EFactory) {
	r.RemoveFactory(getFactoryNsURI(factory))
}

// getFactoryNsURI returns the nsURI of the package of factory: a factory registered by its package
// has one.
func getFactoryNsURI(factory EFactory) string {
	pack := factory.GetEPackage()
	if pack == nil {
		panic("the factory has no package")
	}
	return pack.GetNsURI()
}

// GetFactory returns the factory registered for nsURI (PutFactory), else the factory instance of
// the package of nsURI, else the factory of the delegate registry.
func (r *EPackageRegistryImpl) GetFactory(nsURI string) EFactory {
	if f, _ := r.factories.Load(nsURI); f != nil {
		return f.(EFactory)
	} else if p := r.doGetPackage(nsURI); p != nil {
		return p.GetEFactoryInstance()
	} else if r.delegate != nil {
		return r.delegate.GetFactory(nsURI)
	}
	return nil
}
