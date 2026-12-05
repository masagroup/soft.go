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
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMockEPackageRegistryImpl_RegisterPackage(t *testing.T) {
	rp := NewEPackageRegistryImpl()
	p := NewMockEPackage(t)
	p.EXPECT().GetNsURI().Return("uri").Once()
	rp.RegisterPackage(p)
	mock.AssertExpectationsForObjects(t, p)
}

func TestMockEPackageRegistryImpl_UnRegisterPackage(t *testing.T) {
	rp := NewEPackageRegistryImpl()
	p := NewMockEPackage(t)
	p.EXPECT().GetNsURI().Return("uri").Once()
	rp.UnregisterPackage(p)
	mock.AssertExpectationsForObjects(t, p)
}

// UnregisterPackage removes the package given, not another package of its nsURI, and finds it under
// the nsURI it was registered with (port of soft.ts audit D14)
func TestEPackageRegistryImpl_UnregisterPackageGiven(t *testing.T) {
	newPackage := func(nsURI string) EPackage {
		p := GetFactory().CreateEPackage()
		p.SetNsURI(nsURI)
		return p
	}
	rp := NewEPackageRegistryImpl()
	registered := newPackage("uri")
	rp.RegisterPackage(registered)
	// another package of the same nsURI leaves the registered one
	rp.UnregisterPackage(newPackage("uri"))
	assert.Equal(t, registered, rp.GetPackage("uri"))
	// a package whose nsURI changed after its registration is found under its old nsURI
	registered.SetNsURI("changed")
	rp.UnregisterPackage(registered)
	assert.Nil(t, rp.GetPackage("uri"))
	assert.Nil(t, rp.GetPackage("changed"))
	// the package of its nsURI is removed
	other := newPackage("other")
	rp.RegisterPackage(other)
	rp.UnregisterPackage(other)
	assert.Nil(t, rp.GetPackage("other"))
}

func TestMockEPackageRegistryImpl_RegisterPutPackage(t *testing.T) {
	rp := NewEPackageRegistryImpl()
	p := NewMockEPackage(t)
	rp.PutPackage("nsURI", p)
	assert.Equal(t, p, rp.GetPackage("nsURI"))
}

func TestMockEPackageRegistryImpl_RegisterPutSupplier(t *testing.T) {
	rp := NewEPackageRegistryImpl()
	p := NewMockEPackage(t)
	f := func() EPackage {
		return p
	}
	rp.PutSupplier("nsURI", f)
	assert.Equal(t, p, rp.GetPackage("nsURI"))
}

func TestMockEPackageRegistryImpl_RemovePackage(t *testing.T) {
	rp := NewEPackageRegistryImpl()
	p := NewMockEPackage(t)
	rp.PutPackage("nsURI", p)
	assert.Equal(t, p, rp.GetPackage("nsURI"))
	rp.RemovePackage("nsURI")
	assert.Nil(t, rp.GetPackage("nsURI"))
}

func TestMockEPackageRegistryImpl_GetPackage(t *testing.T) {
	{
		rp := NewEPackageRegistryImpl()
		assert.Nil(t, rp.GetPackage("uri"))
	}
	{
		rp := NewEPackageRegistryImpl()
		p := NewMockEPackage(t)
		p.EXPECT().GetNsURI().Return("uri").Once()
		rp.RegisterPackage(p)
		mock.AssertExpectationsForObjects(t, p)
		assert.Equal(t, p, rp.GetPackage("uri"))
	}
	{
		delegate := &MockEPackageRegistry{}
		p := NewMockEPackage(t)
		rp := NewEPackageRegistryImplWithDelegate(delegate)
		delegate.EXPECT().GetPackage("uri").Return(p).Once()
		assert.Equal(t, p, rp.GetPackage("uri"))
		mock.AssertExpectationsForObjects(t, p, delegate)
	}
}

func TestMockEPackageRegistryImpl_GetFactory(t *testing.T) {
	{
		rp := NewEPackageRegistryImpl()
		assert.Nil(t, rp.GetFactory("uri"))
	}
	{
		rp := NewEPackageRegistryImpl()
		p := NewMockEPackage(t)
		p.EXPECT().GetNsURI().Return("uri").Once()
		rp.RegisterPackage(p)
		mock.AssertExpectationsForObjects(t, p)

		f := NewMockEFactory(t)
		p.EXPECT().GetEFactoryInstance().Return(f).Once()
		assert.Equal(t, f, rp.GetFactory("uri"))
		mock.AssertExpectationsForObjects(t, p, f)
	}
	{
		delegate := &MockEPackageRegistry{}
		p := NewMockEPackage(t)
		f := NewMockEFactory(t)
		rp := NewEPackageRegistryImplWithDelegate(delegate)
		delegate.EXPECT().GetFactory("uri").Return(f).Once()
		assert.Equal(t, f, rp.GetFactory("uri"))
		mock.AssertExpectationsForObjects(t, p, delegate)
	}
}

func TestEPackageRegistryImpl_PutRemoveFactory(t *testing.T) {
	p := NewMockEPackage(t)
	packageFactory := NewMockEFactory(t)
	f := NewMockEFactory(t)
	rp := NewEPackageRegistryImpl()
	rp.PutPackage("uri", p)

	// the registered factory, before the factory instance of the package
	rp.PutFactory("uri", f)
	assert.Equal(t, f, rp.GetFactory("uri"))

	// removed: the factory instance of the package
	rp.RemoveFactory("uri")
	p.EXPECT().GetEFactoryInstance().Return(packageFactory).Once()
	assert.Equal(t, packageFactory, rp.GetFactory("uri"))

	// a factory without its package registered
	rp.PutFactory("other", f)
	assert.Equal(t, f, rp.GetFactory("other"))
	assert.Nil(t, rp.GetPackage("other"))
}

func TestEPackageRegistryImpl_RegisterUnregisterFactory(t *testing.T) {
	p := NewMockEPackage(t)
	f := NewMockEFactory(t)
	f.EXPECT().GetEPackage().Return(p).Twice()
	p.EXPECT().GetNsURI().Return("uri").Twice()
	rp := NewEPackageRegistryImpl()

	// keyed by the nsURI of the package of the factory
	rp.RegisterFactory(f)
	assert.Equal(t, f, rp.GetFactory("uri"))

	rp.UnregisterFactory(f)
	assert.Nil(t, rp.GetFactory("uri"))

	// a factory without package
	noPackage := NewMockEFactory(t)
	noPackage.EXPECT().GetEPackage().Return(nil).Once()
	assert.PanicsWithValue(t, "the factory has no package", func() { rp.RegisterFactory(noPackage) })
}

func TestEPackageRegistryImpl_GetFactoryDelegate(t *testing.T) {
	f := NewMockEFactory(t)
	delegate := NewEPackageRegistryImpl()
	delegate.PutFactory("uri", f)
	// a factory of the delegate, without package nor factory in the registry
	rp := NewEPackageRegistryImplWithDelegate(delegate)
	assert.Equal(t, f, rp.GetFactory("uri"))
}

// Concurrent first callers must all get the one registry, built once.
func TestGetPackageRegistryConcurrentInitialization(t *testing.T) {
	previous := packageRegistryInstance
	t.Cleanup(func() {
		packageRegistryInstance = previous
		packageRegistryOnce = sync.Once{}
		packageRegistryOnce.Do(func() {})
	})
	packageRegistryInstance = nil
	packageRegistryOnce = sync.Once{}
	registries := make(chan EPackageRegistry, 100)
	var group sync.WaitGroup
	for range cap(registries) {
		group.Add(1)
		go func() {
			defer group.Done()
			registries <- GetPackageRegistry()
		}()
	}
	group.Wait()
	close(registries)

	want := <-registries
	assert.NotNil(t, want)
	for registry := range registries {
		assert.Same(t, want, registry)
	}
}

// Concurrent first lookups of a supplied package do not race on the registry, and all return the
// one package the supplier made, called once (audit C06).
func TestEPackageRegistryImpl_ConcurrentSupplier(t *testing.T) {
	for range 200 {
		rp := NewEPackageRegistryImpl()
		var calls atomic.Int32
		rp.PutSupplier("uri", func() EPackage {
			calls.Add(1)
			return newEPackageExt()
		})
		packages := make(chan EPackage, 8)
		var group sync.WaitGroup
		for range cap(packages) {
			group.Go(func() {
				pack := rp.GetPackage("uri")
				_ = rp.GetFactory("uri")
				packages <- pack
			})
		}
		group.Go(func() { rp.PutPackage("other", newEPackageExt()) })
		group.Wait()
		close(packages)
		want := <-packages
		assert.NotNil(t, want)
		for pack := range packages {
			assert.Same(t, want, pack)
		}
		assert.Equal(t, int32(1), calls.Load())
	}
}

// a supplied package is kept: the next lookups return the same package
func TestEPackageRegistryImpl_SupplierCached(t *testing.T) {
	r := NewEPackageRegistryImpl()
	calls := 0
	r.PutSupplier("http://p", func() EPackage {
		calls++
		return GetFactory().CreateEPackage()
	})
	first := r.GetPackage("http://p")
	assert.Equal(t, first, r.GetPackage("http://p"))
	assert.Equal(t, 1, calls)
}
