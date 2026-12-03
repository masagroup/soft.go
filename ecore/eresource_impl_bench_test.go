package ecore

import (
	"fmt"
	"testing"
)

func BenchmarkResourceErrorsAdd(b *testing.B) {
	const diagnostics = 50_000
	for b.Loop() {
		errors := NewEResourceImpl().GetErrors()
		for i := range diagnostics {
			errors.Add(NewEDiagnosticImpl("Unresolved reference", "location", i, 0))
		}
	}
}

func BenchmarkEResourceGetObjectByID(b *testing.B) {
	m := newIDModel(5000)
	for b.Loop() {
		for i := range 5000 {
			m.resource.GetEObject(fmt.Sprintf("id%d", i))
		}
	}
}

func BenchmarkEResourceGetObjectByIDMissOnIDlessTree(b *testing.B) {
	f := GetFactory()
	pkg := f.CreateEPackage()
	pkg.SetName("names")
	pkg.SetNsURI("urn:names")
	named := f.CreateEClass()
	named.SetName("Named")
	pkg.GetEClassifiers().Add(named)
	resource := NewEResourceImpl()
	for range 5000 {
		resource.GetContents().Add(pkg.GetEFactoryInstance().Create(named))
	}
	for b.Loop() {
		for i := range 1000 {
			resource.GetEObject(fmt.Sprintf("n%d", i))
		}
	}
}
