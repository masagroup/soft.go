// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package sqlite

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

// hostileModel is a package with a node containing nodes, an abstract class and a holder of
// references to objects of other resources
type hostileModel struct {
	ePackage ecore.EPackage
	node     ecore.EClass
	children ecore.EReference
	holder   ecore.EClass
	abstract ecore.EReference // typed by the abstract class
	concrete ecore.EReference // typed by its concrete sub class
	impl     ecore.EClass
}

func newHostileModel() *hostileModel {
	f := ecore.GetFactory()
	m := &hostileModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("hostile")
	m.ePackage.SetNsPrefix("hostile")
	m.ePackage.SetNsURI("http://hostile")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	newClass := func(name string, supers ...ecore.EClass) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		for _, super := range supers {
			eClass.GetESuperTypes().Add(super)
		}
		m.ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass, many, containment bool) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(containment)
		if many {
			eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.node = newClass("Node")
	m.children = newReference(m.node, "children", m.node, true, true)
	base := newClass("Base")
	base.SetAbstract(true)
	m.impl = newClass("Impl", base)
	m.holder = newClass("Holder")
	m.abstract = newReference(m.holder, "abstract", base, false, false)
	m.concrete = newReference(m.holder, "concrete", m.impl, false, false)
	return m
}

func (m *hostileModel) resourceSet() ecore.EResourceSet {
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(m.ePackage)
	return rs
}

// encode returns the database of a resource holding a reference to an object of another resource
func (m *hostileModel) encodeHolder(t *testing.T, reference ecore.EReference) []byte {
	rs := m.resourceSet()
	other := rs.CreateResource(ecore.NewURI("file:///other.sqlite"))
	target := m.ePackage.GetEFactoryInstance().Create(m.impl)
	other.GetContents().Add(target)
	r := rs.CreateResource(ecore.NewURI("file:///holder.sqlite"))
	holder := m.ePackage.GetEFactoryInstance().Create(m.holder)
	r.GetContents().Add(holder)
	holder.ESet(reference, target)
	return encodeResource(t, r)
}

func encodeResource(t *testing.T, r ecore.EResource) []byte {
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, r, nil).EncodeResource()
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	return buffer.Bytes()
}

// patchDatabase applies a script to a database
func patchDatabase(t *testing.T, data []byte, script string) []byte {
	path := filepath.Join(t.TempDir(), "patch.sqlite")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	conn, err := sqlite.OpenConn(path, sqlite.OpenReadWrite)
	require.NoError(t, err)
	require.NoError(t, sqlitex.ExecuteScript(conn, script, nil))
	require.NoError(t, conn.Close())
	patched, err := os.ReadFile(path)
	require.NoError(t, err)
	return patched
}

// decodeHostile decodes data in a new resource: it fails the test if the decoder panics or does
// not return
func decodeHostile(t *testing.T, rs ecore.EResourceSet, data []byte, options map[string]any) ecore.EResource {
	r := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
	done := make(chan any, 1)
	go func() {
		defer func() { done <- recover() }()
		NewReaderDecoder(bytes.NewReader(data), r, options).DecodeResource()
	}()
	select {
	case panicked := <-done:
		require.Nil(t, panicked, "the decoder panicked")
	case <-time.After(10 * time.Second):
		require.FailNow(t, "the decoder did not return")
	}
	return r
}

// a panic in a ResultFunc is returned as an error: the statement is reset, the connection goes back
// to the pool and the pool closes
func TestSQLBase_PanicInResultFunc(t *testing.T) {
	s, _, _, _ := newWriterTestStore(t, nil)
	err := s.executeQuery("SELECT lendableID FROM lendable", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error { panic("boom") },
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
	closed := make(chan error, 1)
	go func() { closed <- s.Close() }()
	select {
	case err := <-closed:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		require.FailNow(t, "the store did not close")
	}
}

func TestSQLDecoder_ProxyOfAbstractType(t *testing.T) {
	m := newHostileModel()
	r := decodeHostile(t, m.resourceSet(), m.encodeHolder(t, m.abstract), nil)
	require.False(t, r.GetErrors().Empty())
	assert.Contains(t, diagnosticError(r.GetErrors()), "its type is not a concrete class")
}

func TestSQLDecoder_ProxyInvalidURI(t *testing.T) {
	m := newHostileModel()
	data := m.encodeHolder(t, m.concrete)
	r := decodeHostile(t, m.resourceSet(), data, nil)
	require.True(t, r.GetErrors().Empty(), diagnosticError(r.GetErrors()))
	assert.True(t, r.GetContents().Get(0).(ecore.EObject).EGetResolve(m.concrete, false).(ecore.EObject).EIsProxy())

	r = decodeHostile(t, m.resourceSet(), patchDatabase(t, data, `UPDATE "hostile.holder" SET concrete='%zz';`), nil)
	require.False(t, r.GetErrors().Empty())
	assert.Contains(t, diagnosticError(r.GetErrors()), "invalid uri '%zz'")
}

func TestSQLDecoder_ObjectOfAbstractClass(t *testing.T) {
	m := newHostileModel()
	data := patchDatabase(t, m.encodeHolder(t, m.concrete), `
		INSERT INTO ".classes" (packageID,name) VALUES (1,'Base');
		UPDATE ".objects" SET classID=(SELECT classID FROM ".classes" WHERE name='Base');`)
	r := decodeHostile(t, m.resourceSet(), data, nil)
	require.False(t, r.GetErrors().Empty())
	assert.Contains(t, diagnosticError(r.GetErrors()), "the class is abstract")
}

// an error reading the properties table is returned
func TestSQLDecoder_InvalidProperties(t *testing.T) {
	m := newHostileModel()
	rs := m.resourceSet()
	r := rs.CreateResource(ecore.NewURI("file:///nodes.sqlite"))
	r.GetContents().Add(m.ePackage.GetEFactoryInstance().Create(m.node))
	data := patchDatabase(t, encodeResource(t, r), `DROP TABLE ".properties"; CREATE TABLE ".properties" (foo TEXT);`)
	decoded := decodeHostile(t, m.resourceSet(), data, nil)
	require.False(t, decoded.GetErrors().Empty())
	assert.Contains(t, diagnosticError(decoded.GetErrors()), "no such column")
}

// an in memory database shorter than the header of a database is refused
func TestSQLDecoder_MemoryShortInput(t *testing.T) {
	for _, data := range [][]byte{{}, []byte("0123456789")} {
		r := decodeHostile(t, ecore.NewEResourceSetImpl(), data, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
		require.False(t, r.GetErrors().Empty())
		assert.Contains(t, diagnosticError(r.GetErrors()), "less than the 100 bytes of its header")
	}
}

// a node containing itself, or its container, is refused before any feature is set
func TestSQLDecoder_ContainmentCycle(t *testing.T) {
	m := newHostileModel()
	rs := m.resourceSet()
	r := rs.CreateResource(ecore.NewURI("file:///nodes.sqlite"))
	root := m.ePackage.GetEFactoryInstance().Create(m.node)
	child := m.ePackage.GetEFactoryInstance().Create(m.node)
	r.GetContents().Add(root)
	root.EGet(m.children).(ecore.EList).Add(child)
	data := encodeResource(t, r)

	for name, script := range map[string]string{
		"self":      `INSERT INTO "hostile.node.children" VALUES (2,1.0,2);`,
		"container": `INSERT INTO "hostile.node.children" VALUES (2,1.0,1);`,
	} {
		t.Run(name, func(t *testing.T) {
			decoded := decodeHostile(t, m.resourceSet(), patchDatabase(t, data, script), nil)
			require.False(t, decoded.GetErrors().Empty())
			assert.Contains(t, diagnosticError(decoded.GetErrors()), "contained in itself or in one of its descendants")
		})
	}

	// a valid database is decoded
	decoded := decodeHostile(t, m.resourceSet(), data, nil)
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	assert.Equal(t, 1, decoded.GetContents().Get(0).(ecore.EObject).EGet(m.children).(ecore.EList).Size())
}
