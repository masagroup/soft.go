package ecore

import "testing"

func BenchmarkEContentsListGet(b *testing.B) {
	m := newDerivedReferencesModel()
	library := m.eFactory.Create(m.libraryClass)
	items := make([]any, 1000)
	for i := range items {
		items[i] = m.eFactory.Create(m.itemClass)
	}
	library.EGet(m.items).(EList).AddAll(NewImmutableEList(items))
	contents := library.EContents()
	b.ResetTimer()
	for range b.N {
		for i := 0; i < len(items); i += 100 {
			_ = contents.Get(i)
		}
	}
}
