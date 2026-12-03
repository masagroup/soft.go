package ecore

import (
	"fmt"
	"testing"
)

// BenchmarkEAllContents walks the contents of trees with the tree iterator EAllContents was
// (tree), the iterator of EAllContents (iterator) and the sequence AllContents (seq).
func BenchmarkEAllContents(b *testing.B) {
	p := newEAllContentsBenchPackage()
	for _, c := range []struct{ depth, fanOut, leaves int }{
		{4, 8, 0},
		{4, 8, 4},
		{10, 2, 1},
	} {
		root, count := p.newTree(c.depth, c.fanOut, c.leaves)
		for _, v := range []struct {
			name string
			walk func(EObject) int
		}{
			{"tree", func(o EObject) int {
				n := 0
				for it := newTreeEAllContentsIterator(o); it.HasNext(); {
					it.Next()
					n++
				}
				return n
			}},
			{"iterator", func(o EObject) int {
				n := 0
				for it := o.EAllContents(); it.HasNext(); {
					it.Next()
					n++
				}
				return n
			}},
			{"seq", func(o EObject) int {
				n := 0
				for range AllContents(o) {
					n++
				}
				return n
			}},
		} {
			b.Run(fmt.Sprintf("depth=%d/fanout=%d/leaves=%d/impl=%s", c.depth, c.fanOut, c.leaves, v.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if n := v.walk(root); n != count {
						b.Fatalf("%d objects, expected %d", n, count)
					}
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*count), "ns/object")
			})
		}
	}
}

// BenchmarkAllContents_Resource walks the contents of a resource with the tree iterator
// GetAllContents was (tree), GetAllContents (iterator) and AllContents (seq).
func BenchmarkAllContents_Resource(b *testing.B) {
	p := newEAllContentsBenchPackage()
	resource, expected := newAllContentsResource(p, 4, 8, 4)
	count := len(expected)
	for _, v := range []struct {
		name string
		walk func(EResource) int
	}{
		{"tree", func(r EResource) int {
			n := 0
			for it := newTreeResourceAllContentsIterator(r); it.HasNext(); {
				it.Next()
				n++
			}
			return n
		}},
		{"iterator", func(r EResource) int {
			n := 0
			for it := r.GetAllContents(); it.HasNext(); {
				it.Next()
				n++
			}
			return n
		}},
		{"seq", func(r EResource) int {
			n := 0
			for range AllContents(r) {
				n++
			}
			return n
		}},
	} {
		b.Run("impl="+v.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if n := v.walk(resource); n != count {
					b.Fatalf("%d objects, expected %d", n, count)
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*count), "ns/object")
		})
	}
}

// BenchmarkEAllContentsWithClass walks the instances of a class in the contents of a tree, the
// leaves, at its bottom, and the nodes, everywhere: with EAllContentsWithClass (class), which
// builds its table, EAllContentsWithTable (table), and their sequences (seqclass, seqtable).
func BenchmarkEAllContentsWithClass(b *testing.B) {
	p := newEAllContentsBenchPackage()
	root, _ := p.newTree(4, 8, 4)
	for _, end := range []EClass{p.leafClass, p.nodeClass} {
		count := len(instancesInContents(root, end))
		table := NewEClassTransitionsTable(root.EClass(), end)
		for _, v := range []struct {
			name string
			walk func() int
		}{
			{"class", func() int {
				n := 0
				for it := EAllContentsWithClass(root, end); it.HasNext(); {
					it.Next()
					n++
				}
				return n
			}},
			{"table", func() int {
				n := 0
				for it := EAllContentsWithTable(root, table); it.HasNext(); {
					it.Next()
					n++
				}
				return n
			}},
			{"seqclass", func() int {
				n := 0
				for range AllContentsWithClass(root, end) {
					n++
				}
				return n
			}},
			{"seqtable", func() int {
				n := 0
				for range AllContentsWithTable(root, table) {
					n++
				}
				return n
			}},
		} {
			b.Run(fmt.Sprintf("end=%s/impl=%s", end.GetName(), v.name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if n := v.walk(); n != count {
						b.Fatalf("%d objects, expected %d", n, count)
					}
				}
				b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*count), "ns/object")
			})
		}
	}
}
