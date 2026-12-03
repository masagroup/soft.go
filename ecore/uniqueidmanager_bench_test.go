package ecore

import (
	"testing"
)

func BenchmarkIncrementalIDManager_Register(b *testing.B) {
	m := NewIncrementalIDManager()
	for b.Loop() {
		o := NewMockEObject(b)
		m.Register(o)
	}
}

func BenchmarkIncrementalIDManager_UnRegister(b *testing.B) {

}

func BenchmarkIncrementalIDManager_GetID(b *testing.B) {
	m := NewIncrementalIDManager()
	o := NewMockEObject(b)
	m.Register(o)
	for b.Loop() {
		m.GetID(o)
	}
}

func BenchmarkUniqueIDManager_Register(b *testing.B) {
	m := NewUUIDManager()
	for b.Loop() {
		o := NewMockEObject(b)
		m.Register(o)
	}
}

func BenchmarkUniqueIDManager_GetID(b *testing.B) {
	m := NewUUIDManager()
	o := NewMockEObject(b)
	m.Register(o)
	for b.Loop() {
		m.GetID(o)
	}
}
