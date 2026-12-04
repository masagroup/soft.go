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

func newEContentsListBenchmark(n int) EList {
	m := newDerivedReferencesModel()
	library := m.eFactory.Create(m.libraryClass)
	items := make([]any, n)
	for i := range items {
		items[i] = m.eFactory.Create(m.itemClass)
	}
	library.EGet(m.items).(EList).AddAll(NewImmutableEList(items))
	return library.EContents()
}

func BenchmarkEContentsListIterator(b *testing.B) {
	contents := newEContentsListBenchmark(1000)
	b.ResetTimer()
	for range b.N {
		for it := contents.Iterator(); it.HasNext(); {
			_ = it.Next()
		}
	}
}

func BenchmarkEContentsListAll(b *testing.B) {
	contents := newEContentsListBenchmark(1000)
	b.ResetTimer()
	for range b.N {
		for e := range contents.All() {
			_ = e
		}
	}
}

func BenchmarkEContentsListToArray(b *testing.B) {
	contents := newEContentsListBenchmark(1000)
	b.ResetTimer()
	for range b.N {
		_ = contents.ToArray()
	}
}

func BenchmarkEContentsListIndexOfLast(b *testing.B) {
	contents := newEContentsListBenchmark(1000)
	last := contents.Get(999)
	b.ResetTimer()
	for range b.N {
		_ = contents.IndexOf(last)
	}
}
