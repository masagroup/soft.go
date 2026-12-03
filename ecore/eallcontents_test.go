package ecore

import (
	"fmt"
	"iter"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type eAllContentsPackage struct {
	ePackage                      EPackage
	eRootClass                    EClass
	eRootTheaterReference         EReference
	eTheaterClass                 EClass
	eTheaterPartiesReference      EReference
	ePartyClass                   EClass
	ePartyFormationsReference     EReference
	eFormationClass               EClass
	eFormationFormationsReference EReference
	eFormationAutomatsReference   EReference
	eFormationNameAttribute       EAttribute
	eAutomatClass                 EClass
	eAutomatUnitsReference        EReference
	eUnitClass                    EClass
	eUnitNameAttribute            EAttribute
}

func loadEAllContentsPackage(t *testing.T) *eAllContentsPackage {
	// load package
	ePackage := newEAllContentsPackage()
	require.NotNil(t, ePackage)
	eRootClass, _ := ePackage.GetEClassifier("Root").(EClass)
	require.NotNil(t, eRootClass)
	eRootTheaterReference, _ := eRootClass.GetEStructuralFeatureFromName("theater").(EReference)
	require.NotNil(t, eRootTheaterReference)
	eTheaterClass, _ := ePackage.GetEClassifier("Theater").(EClass)
	require.NotNil(t, eTheaterClass)
	eTheaterPartiesReference, _ := eTheaterClass.GetEStructuralFeatureFromName("parties").(EReference)
	require.NotNil(t, eTheaterPartiesReference)
	ePartyClass, _ := ePackage.GetEClassifier("Party").(EClass)
	require.NotNil(t, ePartyClass)
	ePartyFormationsReference, _ := ePartyClass.GetEStructuralFeatureFromName("formations").(EReference)
	require.NotNil(t, ePartyFormationsReference)
	eFormationClass, _ := ePackage.GetEClassifier("Formation").(EClass)
	require.NotNil(t, eFormationClass)
	eFormationFormationsReference, _ := eFormationClass.GetEStructuralFeatureFromName("formations").(EReference)
	require.NotNil(t, eFormationFormationsReference)
	eFormationAutomatsReference, _ := eFormationClass.GetEStructuralFeatureFromName("automats").(EReference)
	require.NotNil(t, eFormationAutomatsReference)
	eFormationNameAttribute, _ := eFormationClass.GetEStructuralFeatureFromName("name").(EAttribute)
	require.NotNil(t, eFormationNameAttribute)
	eAutomatClass, _ := ePackage.GetEClassifier("Automat").(EClass)
	require.NotNil(t, eAutomatClass)
	eAutomatUnitsReference, _ := eAutomatClass.GetEStructuralFeatureFromName("units").(EReference)
	require.NotNil(t, eAutomatUnitsReference)
	eUnitClass, _ := ePackage.GetEClassifier("Unit").(EClass)
	require.NotNil(t, eUnitClass)
	eUnitNameAttribute, _ := eUnitClass.GetEStructuralFeatureFromName("name").(EAttribute)
	require.NotNil(t, eUnitNameAttribute)

	return &eAllContentsPackage{
		ePackage:                      ePackage,
		eRootClass:                    eRootClass,
		eRootTheaterReference:         eRootTheaterReference,
		eTheaterClass:                 eTheaterClass,
		eTheaterPartiesReference:      eTheaterPartiesReference,
		ePartyClass:                   ePartyClass,
		ePartyFormationsReference:     ePartyFormationsReference,
		eFormationClass:               eFormationClass,
		eFormationFormationsReference: eFormationFormationsReference,
		eFormationAutomatsReference:   eFormationAutomatsReference,
		eFormationNameAttribute:       eFormationNameAttribute,
		eAutomatClass:                 eAutomatClass,
		eAutomatUnitsReference:        eAutomatUnitsReference,
		eUnitClass:                    eUnitClass,
		eUnitNameAttribute:            eUnitNameAttribute,
	}
}

func TestTransitionTable_Integration_Leaf(t *testing.T) {
	p := loadEAllContentsPackage(t)

	table := NewEClassTransitionsTable(p.eRootClass, p.eUnitClass)
	require.NotNil(t, table)
	assert.Equal(t, map[EClass]eClassTransitions{
		p.eRootClass:      {features: []any{p.eRootTheaterReference}},
		p.eTheaterClass:   {features: []any{p.eTheaterPartiesReference}},
		p.ePartyClass:     {features: []any{p.ePartyFormationsReference}},
		p.eFormationClass: {features: []any{p.eFormationFormationsReference, p.eFormationAutomatsReference}},
		p.eAutomatClass:   {features: []any{p.eAutomatUnitsReference}},
		p.eUnitClass:      {end: true},
	}, table.states)
}

func TestTransitionTable_Integration_Cycle(t *testing.T) {
	p := loadEAllContentsPackage(t)

	table := NewEClassTransitionsTable(p.eRootClass, p.eFormationClass)
	require.NotNil(t, table)
	// the automats do not lead to formations
	assert.Equal(t, map[EClass]eClassTransitions{
		p.eRootClass:      {features: []any{p.eRootTheaterReference}},
		p.eTheaterClass:   {features: []any{p.eTheaterPartiesReference}},
		p.ePartyClass:     {features: []any{p.ePartyFormationsReference}},
		p.eFormationClass: {features: []any{p.eFormationFormationsReference}, end: true},
		p.eAutomatClass:   {},
		p.eUnitClass:      {},
	}, table.states)
}

type eAllContentsModel struct {
	eResource EResource
	eRoot     EObject
}

func loadEAllContentsModel(t *testing.T, ePackage EPackage) *eAllContentsModel {
	// load resource
	eResource := newEAllContentsResource(ePackage)
	require.NotNil(t, eResource)
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))
	require.Equal(t, 1, eResource.GetContents().Size())
	eRoot, _ := eResource.GetContents().Get(0).(EObject)
	require.NotNil(t, eRoot)
	return &eAllContentsModel{
		eResource: eResource,
		eRoot:     eRoot,
	}
}

func TestEAllContentsWithClass_Leaf(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	it := EAllContentsWithClass(m.eRoot, p.eUnitClass)
	require.NotNil(t, it)
	result := []string{}
	expected := []string{
		"unit 1",
		"unit 2",
		"unit 3",
		"unit 4",
		"unit 5",
	}
	for it.HasNext() {
		unit, _ := it.Next().(EObject)
		require.NotNil(t, unit)
		require.Equal(t, p.eUnitClass, unit.EClass())
		name := unit.EGet(p.eUnitNameAttribute).(string)
		result = append(result, name)
	}
	assert.Equal(t, expected, result)
}

func TestEAllContentsWithClass_Cycle(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	it := EAllContentsWithClass(m.eRoot, p.eFormationClass)
	require.NotNil(t, it)
	result := []string{}
	expected := []string{
		"formation 1",
		"formation 2",
		"formation 3",
		"formation 4",
	}
	for it.HasNext() {
		formation, _ := it.Next().(EObject)
		require.NotNil(t, formation)
		require.Equal(t, p.eFormationClass, formation.EClass())
		name := formation.EGet(p.eFormationNameAttribute).(string)
		result = append(result, name)
	}
	assert.Equal(t, expected, result)
}

// newTreeEAllContentsIterator is the iterator EAllContents was: a tree iterator of the iterators
// of EContents.
func newTreeEAllContentsIterator(object EObject) EIterator {
	return newTreeIterator(object, false, func(o any) EIterator {
		return o.(EObject).EContents().Iterator()
	})
}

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

type eAllContentsClassModel struct {
	eFactory EFactory
	root     EClass
	item     EClass // abstract super type of book
	book     EClass
	books    EReference // root -> book
	more     EReference // root -> book, the last transition of root
	items    EReference // root -> item
}

func newEAllContentsClassModel() *eAllContentsClassModel {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	m := &eAllContentsClassModel{eFactory: f.CreateEFactory()}
	ePackage.SetEFactoryInstance(m.eFactory)
	newClass := func(name string, abstract bool) EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		eClass.SetAbstract(abstract)
		ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newContainment := func(eClass EClass, name string, eType EClass) EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(true)
		eReference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.root, m.item, m.book = newClass("Root", false), newClass("Item", true), newClass("Book", false)
	m.book.GetESuperTypes().Add(m.item)
	m.books = newContainment(m.root, "books", m.book)
	m.more = newContainment(m.root, "more", m.book)
	m.items = newContainment(m.root, "items", m.item)
	return m
}

func countWithClass(eObject EObject, eClass EClass) int {
	n := 0
	for it := EAllContentsWithClass(eObject, eClass); it.HasNext(); it.Next() {
		n++
	}
	return n
}

// an unset containment does not end the exploration of the object: its other containments are tried
func TestEAllContentsWithClass_UnsetTransition(t *testing.T) {
	m := newEAllContentsClassModel()
	root := m.eFactory.Create(m.root)
	root.EGet(m.books).(EList).Add(m.eFactory.Create(m.book))
	assert.Equal(t, 1, countWithClass(root, m.book))
}

// an instance of the class is found whatever the type of the reference holding it
func TestEAllContentsWithClass_SubClass(t *testing.T) {
	m := newEAllContentsClassModel()
	root := m.eFactory.Create(m.root)
	root.EGet(m.items).(EList).Add(m.eFactory.Create(m.book))
	root.EGet(m.more).(EList).Add(m.eFactory.Create(m.book))
	assert.Equal(t, 2, countWithClass(root, m.book))
	// the instances of a sub class are instances of the class
	assert.Equal(t, 2, countWithClass(root, m.item))
}

// instancesInContents returns the objects of EAllContents of eObject that are instances of eClass:
// the objects EAllContentsWithClass iterates, in the same order.
func instancesInContents(eObject EObject, eClass EClass) []EObject {
	objects := []EObject{}
	for it := eObject.EAllContents(); it.HasNext(); {
		if o := it.Next().(EObject); eClass.IsSuperTypeOf(o.EClass()) {
			objects = append(objects, o)
		}
	}
	return objects
}

// checkWithClass checks that EAllContentsWithClass of eObject iterates the instances of each class
// of ePackage in its contents, in the order of EAllContents.
func checkWithClass(t *testing.T, eObject EObject, ePackage EPackage) {
	for _, classifier := range ePackage.GetEClassifiers().ToArray() {
		eClass, _ := classifier.(EClass)
		if eClass == nil {
			continue
		}
		expected := instancesInContents(eObject, eClass)
		actual := collectIterator(EAllContentsWithClass(eObject, eClass))
		assert.Equal(t, positions(eObject, expected), positions(eObject, actual), "%s from %s", eClass.GetName(), eObject.EClass().GetName())
	}
}

// positions returns the positions of objects in EAllContents of eObject, -1 for an object not in
// its contents: a readable comparison of objects.
func positions(eObject EObject, objects []EObject) []int {
	contents := collectIterator(eObject.EAllContents())
	result := []int{}
	for _, o := range objects {
		result = append(result, slices.Index(contents, o))
	}
	return result
}

func TestEAllContentsWithClass_ContentsOrder(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	checkWithClass(t, m.eRoot, p.ePackage)
	bench := newEAllContentsBenchPackage()
	root, _ := bench.newTree(3, 3, 2)
	checkWithClass(t, root, bench.nodeClass.GetEPackage())
}

// the instances of the start class in its contents are found
func TestEAllContentsWithClass_StartClass(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	for it := m.eRoot.EAllContents(); it.HasNext(); {
		o := it.Next().(EObject)
		checkWithClass(t, o, p.ePackage)
	}
}

// a cycle of containments explored before the path to the class is followed: A holds a B, first,
// which holds an A, and an End
func TestEAllContentsWithClass_CycleBeforeEnd(t *testing.T) {
	f := GetFactory()
	ePackage := f.CreateEPackage()
	eFactory := f.CreateEFactory()
	ePackage.SetEFactoryInstance(eFactory)
	newClass := func(name string) EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newContainment := func(eClass EClass, name string, eType EClass) EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(true)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	a, b, end := newClass("A"), newClass("B"), newClass("End")
	ab := newContainment(a, "b", b)
	ae := newContainment(a, "end", end)
	ba := newContainment(b, "a", a)

	root := eFactory.Create(a)
	root.ESet(ae, eFactory.Create(end))
	child := eFactory.Create(b)
	root.ESet(ab, child)
	nested := eFactory.Create(a)
	child.ESet(ba, nested)
	nested.ESet(ae, eFactory.Create(end))

	require.Len(t, instancesInContents(root, end), 2)
	checkWithClass(t, root, ePackage)
}

// collectSeq returns the objects of seq, an empty slice for none.
func collectSeq(seq iter.Seq[EObject]) []EObject {
	return append([]EObject{}, slices.Collect(seq)...)
}

// filterInstances returns the objects of seq which are instances of eClass.
func filterInstances(seq iter.Seq[EObject], eClass EClass) []EObject {
	objects := []EObject{}
	for o := range seq {
		if isEObjectClass(eClass) || eClass.IsSuperTypeOf(o.EClass()) {
			objects = append(objects, o)
		}
	}
	return objects
}

func TestAllContentsWithClass(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	resourceSet := NewEResourceSetImpl()
	resourceSet.GetResources().Add(m.eResource)
	other, _ := newAllContentsResource(newEAllContentsBenchPackage(), 2, 2, 1)
	resourceSet.GetResources().Add(other)
	for _, notifier := range []ENotifier{m.eRoot, m.eResource, resourceSet} {
		for _, classifier := range p.ePackage.GetEClassifiers().ToArray() {
			eClass := classifier.(EClass)
			expected := filterInstances(AllContents(notifier), eClass)
			assert.Equal(t, expected, collectSeq(AllContentsWithClass(notifier, eClass)), "%s in %T", eClass.GetName(), notifier)
			if eObject, _ := notifier.(EObject); eObject != nil {
				table := NewEClassTransitionsTable(eObject.EClass(), eClass)
				assert.Equal(t, expected, collectSeq(AllContentsWithTable(eObject, table)), "%s in %T", eClass.GetName(), notifier)
			}
		}
	}
	// early stop
	units := filterInstances(AllContents(m.eRoot), p.eUnitClass)
	objects := []EObject{}
	for o := range AllContentsWithClass(m.eRoot, p.eUnitClass) {
		objects = append(objects, o)
		if len(objects) == 2 {
			break
		}
	}
	assert.Equal(t, units[:2], objects)
}

func TestEAllContentsWithClass_Exhausted(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	it := EAllContentsWithClass(m.eRoot, p.eRootClass)
	assert.False(t, it.HasNext())
	assert.Panics(t, func() { it.Next() })
}

// all objects are instances of EObject, and a reference typed EObject may hold objects of any class
func TestEAllContentsWithClass_EObject(t *testing.T) {
	m := newEAllContentsClassModel()
	anything := GetFactory().CreateEReference()
	anything.SetName("anything")
	anything.SetEType(GetPackage().GetEObject())
	anything.SetContainment(true)
	anything.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	m.root.GetEStructuralFeatures().Add(anything)

	root := m.eFactory.Create(m.root)
	nested := m.eFactory.Create(m.root)
	nested.EGet(m.books).(EList).Add(m.eFactory.Create(m.book))
	root.EGet(anything).(EList).Add(nested)
	root.EGet(m.items).(EList).Add(m.eFactory.Create(m.book))

	assert.Equal(t, 3, countWithClass(root, GetPackage().GetEObject()))
	assert.Equal(t, 2, countWithClass(root, m.book))
	assert.Equal(t, filterInstances(AllContents(root), m.book), slices.Collect(AllContentsWithClass(root, m.book)))
}

// a class created after a table is walked with all its containments
func TestEAllContentsWithTable_UnknownClass(t *testing.T) {
	m := newEAllContentsClassModel()
	table := NewEClassTransitionsTable(m.root, m.book)
	// a sub class of item holding books, unknown to the table
	shelf := GetFactory().CreateEClass()
	shelf.SetName("Shelf")
	shelf.GetESuperTypes().Add(m.item)
	m.root.GetEPackage().GetEClassifiers().Add(shelf)
	shelfBooks := GetFactory().CreateEReference()
	shelfBooks.SetName("books")
	shelfBooks.SetEType(m.book)
	shelfBooks.SetContainment(true)
	shelfBooks.SetUpperBound(UNBOUNDED_MULTIPLICITY)
	shelf.GetEStructuralFeatures().Add(shelfBooks)

	root := m.eFactory.Create(m.root)
	s := m.eFactory.Create(shelf)
	s.EGet(shelfBooks).(EList).Add(m.eFactory.Create(m.book))
	root.EGet(m.items).(EList).Add(s)

	expected := filterInstances(AllContents(root), m.book)
	require.Len(t, expected, 1)
	assert.Equal(t, expected, collectIterator(EAllContentsWithTable(root, table)))
	assert.Equal(t, expected, slices.Collect(AllContentsWithTable(root, table)))
}

// Prune skips the contents of the last instance returned: the top formations only
func TestEAllContentsWithClass_Prune(t *testing.T) {
	p := loadEAllContentsPackage(t)
	m := loadEAllContentsModel(t, p.ePackage)
	names := []string{}
	for it := EAllContentsWithClass(m.eRoot, p.eFormationClass).(*eAllContentsIterator); it.HasNext(); {
		names = append(names, it.Next().(EObject).EGet(p.eFormationNameAttribute).(string))
		it.Prune()
	}
	assert.Equal(t, []string{"formation 1", "formation 3", "formation 4"}, names)
}

// Prune after a HasNext which walked past the contents of the last object returned is a no-op: it
// removed the frame of the object walked through after it, with the prepared next object, as EMF's
// AbstractTreeIterator.prune which prunes only the iterator still on top of the stack (audit B03).
func TestEAllContentsWithClass_PruneAfterHasNext(t *testing.T) {
	f := GetFactory()
	newContainment := func(eClass EClass, name string, eType EClass) EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(true)
		eReference.SetUpperBound(UNBOUNDED_MULTIPLICITY)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	folder := f.CreateEClass()
	folder.SetName("Folder")
	item := f.CreateEClass()
	item.SetName("Item")
	folderItems := newContainment(folder, "items", item)
	folders := newContainment(folder, "folders", folder)
	newContainment(item, "parts", item)
	newObject := func(eClass EClass) EObject {
		o := NewDynamicEObjectImpl()
		o.SetEClass(eClass)
		return o
	}
	r, s, x, y := newObject(folder), newObject(folder), newObject(item), newObject(item)
	r.EGet(folderItems).(EList).Add(x)
	r.EGet(folders).(EList).Add(s)
	s.EGet(folderItems).(EList).Add(y)

	got := []EObject{}
	for it := EAllContentsWithClass(r, item).(*eAllContentsIterator); it.HasNext(); {
		o := it.Next().(EObject)
		got = append(got, o)
		_ = it.HasNext() // peek
		if o == x {
			it.Prune() // x has no contents
		}
	}
	assert.True(t, slices.Equal([]EObject{x, y}, got), "got %d objects, want x and y", len(got))
}

// allContentsBoth returns the contents of o walked by EAllContents and by AllContents, which
// must be the same.
func allContentsBoth(t *testing.T, o EObject) []EObject {
	t.Helper()
	fromIterator := collectIterator(o.EAllContents())
	fromSeq := slices.Collect(AllContents(o))
	if len(fromSeq) == 0 {
		fromSeq = []EObject{}
	}
	assert.Equal(t, fromIterator, fromSeq, "EAllContents and AllContents differ")
	return fromIterator
}

// A single-valued containment is walked when it holds an object, whether it was set or unset
// before, and skipped otherwise.
func TestAllContents_SingleContainment(t *testing.T) {
	p := newEAllContentsBenchPackage()
	factory := p.nodeClass.GetEPackage().GetEFactoryInstance()
	newNode := func() EObject { return factory.Create(p.nodeClass) }

	root := newNode()
	assert.Empty(t, allContentsBoth(t, root), "not set")

	child := newNode()
	root.ESet(p.single, child)
	assert.Equal(t, []EObject{child}, allContentsBoth(t, root), "set")

	grandChild := newNode()
	child.ESet(p.single, grandChild)
	assert.Equal(t, []EObject{child, grandChild}, allContentsBoth(t, root), "contents of the single child")

	root.ESet(p.single, nil)
	assert.Empty(t, allContentsBoth(t, root), "set to nil")

	root.ESet(p.single, child)
	root.EUnset(p.single)
	assert.Empty(t, allContentsBoth(t, root), "unset")
}

// An unsettable single-valued containment set to nil is set, with no object: it is skipped.
func TestAllContents_UnsettableSingleContainmentSetToNil(t *testing.T) {
	factory := GetFactory()
	ePackage := factory.CreateEPackage()
	ePackage.SetName("unsettable")
	ePackage.SetNsURI("http://unsettable/eallcontents")
	nodeClass := factory.CreateEClass()
	nodeClass.SetName("Node")
	single := factory.CreateEReference()
	single.SetName("single")
	single.SetEType(nodeClass)
	single.SetContainment(true)
	single.SetUnsettable(true)
	nodeClass.GetEStructuralFeatures().Add(single)
	ePackage.GetEClassifiers().Add(nodeClass)
	ePackage.SetEFactoryInstance(factory.CreateEFactory())

	instances := ePackage.GetEFactoryInstance()
	root := instances.Create(nodeClass)
	child := instances.Create(nodeClass)
	root.ESet(single, child)
	assert.Equal(t, []EObject{child}, allContentsBoth(t, root))

	root.ESet(single, nil)
	assert.True(t, root.EIsSet(single), "an unsettable feature set to nil is set")
	assert.Empty(t, allContentsBoth(t, root))
}

// newMockSingleContentsObject returns a mock object whose class has one single-valued
// containment holding value, nil for none. The mock has no expectation of EIsSet: a walk asking
// it fails the test.
func newMockSingleContentsObject(t *testing.T, value EObject) *MockEObject {
	eReference := NewMockEReference(t)
	eReference.EXPECT().IsMany().Return(false).Maybe()
	eClass := NewMockEClass(t)
	eClass.EXPECT().GetEContainmentFeatures().Return(NewImmutableEList([]any{eReference})).Maybe()
	o := NewMockEObject(t)
	o.EXPECT().EClass().Return(eClass).Maybe()
	o.EXPECT().EGetResolve(eReference, mock.Anything).Return(value).Maybe()
	return o
}

// newMockLeafObject returns a mock object whose class has no containment.
func newMockLeafObject(t *testing.T) *MockEObject {
	eClass := NewMockEClass(t)
	eClass.EXPECT().GetEContainmentFeatures().Return(NewImmutableEList([]any{})).Maybe()
	o := NewMockEObject(t)
	o.EXPECT().EClass().Return(eClass).Maybe()
	return o
}

// A walk reads a single-valued containment without asking EIsSet.
func TestAllContents_SingleContainmentNotAskedIsSet(t *testing.T) {
	leaf := newMockLeafObject(t)
	o := newMockSingleContentsObject(t, leaf)
	assert.Equal(t, []EObject{leaf}, collectIterator(newEAllContentsIterator(newEAllContentsFrame(o, nil), nil)))
	assert.Equal(t, []EObject{leaf}, slices.Collect(AllContents(o)))

	empty := newMockSingleContentsObject(t, nil)
	assert.Empty(t, collectIterator(newEAllContentsIterator(newEAllContentsFrame(empty, nil), nil)))
	assert.Empty(t, slices.Collect(AllContents(empty)))
}

// A walk asks EIsSet of a many-valued containment, and does not read it when it is not set: its
// list is not made.
func TestAllContents_ManyContainmentNotSetNotRead(t *testing.T) {
	eReference := NewMockEReference(t)
	eReference.EXPECT().IsMany().Return(true).Maybe()
	eClass := NewMockEClass(t)
	eClass.EXPECT().GetEContainmentFeatures().Return(NewImmutableEList([]any{eReference})).Maybe()
	o := NewMockEObject(t)
	o.EXPECT().EClass().Return(eClass).Maybe()
	o.EXPECT().EIsSet(eReference).Return(false).Times(2)
	// no expectation of EGetResolve: reading the feature fails the test
	assert.Empty(t, collectIterator(newEAllContentsIterator(newEAllContentsFrame(o, nil), nil)))
	assert.Empty(t, slices.Collect(AllContents(o)))
}

func TestEAllContents_TreeOrder(t *testing.T) {
	p := newEAllContentsBenchPackage()
	root, count := p.newTree(3, 3, 2)
	expected := collectIterator(newTreeEAllContentsIterator(root))
	require.Len(t, expected, count)
	assert.Equal(t, expected, collectIterator(root.EAllContents()))
	assert.Equal(t, expected, slices.Collect(AllContents(root)))
}

func TestEAllContents_Empty(t *testing.T) {
	p := newEAllContentsBenchPackage()
	root, _ := p.newTree(0, 0, 0)
	it := root.EAllContents()
	assert.False(t, it.HasNext())
	assert.Panics(t, func() { it.Next() })
	assert.Empty(t, slices.Collect(AllContents(root)))
}

func TestEAllContents_MockObjects(t *testing.T) {
	child := newMockEContentsObject(t)
	o := newMockEContentsObject(t, child)
	assert.Equal(t, []EObject{child}, collectIterator(newEAllContentsIterator(newEAllContentsFrame(o, nil), nil)))
	assert.Equal(t, []EObject{child}, slices.Collect(AllContents(o)))
}

func TestAllContents_Break(t *testing.T) {
	p := newEAllContentsBenchPackage()
	root, _ := p.newTree(3, 3, 2)
	expected := collectIterator(root.EAllContents())[:5]
	objects := []EObject{}
	for o := range AllContents(root) {
		objects = append(objects, o)
		if len(objects) == 5 {
			break
		}
	}
	assert.Equal(t, expected, objects)
}

// pruneExpected returns the contents of root, without the contents of the objects pruned.
func pruneExpected(root EObject, pruned func(EObject) bool) []EObject {
	objects := []EObject{}
	for it := newTreeEAllContentsIterator(root).(*treeIterator); it.HasNext(); {
		o := it.Next().(EObject)
		objects = append(objects, o)
		if pruned(o) {
			it.Prune()
		}
	}
	return objects
}

func TestEAllContents_Prune(t *testing.T) {
	p := newEAllContentsBenchPackage()
	root, _ := p.newTree(3, 3, 2)
	// prune the nodes of the many containment, leaves included: a leaf has no contents
	pruned := func(o EObject) bool { return o.EContainingFeature() == p.children || o.EClass() == p.leafClass }
	expected := pruneExpected(root, pruned)
	require.Less(t, len(expected), len(collectIterator(root.EAllContents())))

	t.Run("after Next", func(t *testing.T) {
		objects := []EObject{}
		for it := root.EAllContents().(*eAllContentsIterator); it.HasNext(); {
			o := it.Next().(EObject)
			objects = append(objects, o)
			if pruned(o) {
				it.Prune()
			}
		}
		assert.Equal(t, expected, objects)
	})
	t.Run("after HasNext", func(t *testing.T) {
		objects := []EObject{}
		for it := root.EAllContents().(*eAllContentsIterator); it.HasNext(); {
			o := it.Next().(EObject)
			objects = append(objects, o)
			if pruned(o) {
				it.HasNext()
				it.Prune()
				it.Prune() // once only
			}
		}
		assert.Equal(t, expected, objects)
	})
}

func TestAllContents(t *testing.T) {
	p := newEAllContentsBenchPackage()
	resource, expected := newAllContentsResource(p, 3, 3, 2)
	assert.Equal(t, expected, collectIterator(resource.GetAllContents()))
	assert.Equal(t, expected, slices.Collect(AllContents(resource)))
	assert.Equal(t, expected, slices.Collect(allContents(resource, nil, false)))
	assert.False(t, NewEResourceImpl().GetAllContents().HasNext())
	assert.Empty(t, slices.Collect(AllContents(NewEResourceImpl())))

	objects := []EObject{}
	for o := range AllContents(resource) {
		objects = append(objects, o)
		if len(objects) == 5 {
			break
		}
	}
	assert.Equal(t, expected[:5], objects)
}

func TestAllContents_ResourceSet(t *testing.T) {
	p := newEAllContentsBenchPackage()
	resourceSet := NewEResourceSetImpl()
	expected := []EObject{}
	for range 2 {
		resource, objects := newAllContentsResource(p, 2, 2, 1)
		resourceSet.GetResources().Add(resource)
		expected = append(expected, objects...)
	}
	assert.Equal(t, expected, slices.Collect(AllContents(resourceSet)))
	assert.Equal(t, expected, slices.Collect(allContents(resourceSet, nil, false)))
	assert.Equal(t, expected[:3], slices.Collect(func(yield func(EObject) bool) {
		n := 0
		for o := range AllContents(resourceSet) {
			if n++; n > 3 || !yield(o) {
				return
			}
		}
	}))
}

func TestAllContents_OtherNotifier(t *testing.T) {
	assert.Empty(t, slices.Collect(AllContents(NewMockENotifier(t))))
}

// objectResource is a resource which is an object too, as a resource stored as an object: its
// notifier methods are the ones of the resource. The resource is embedded as a resourcePart, as
// EObject has an EResource method.
type objectResource struct {
	resourcePart
	EObject
}

type resourcePart interface{ EResource }

func (r *objectResource) EAdapters() EList { return r.resourcePart.EAdapters() }

func (r *objectResource) EDeliver() bool { return r.resourcePart.EDeliver() }

func (r *objectResource) ESetDeliver(deliver bool) { r.resourcePart.ESetDeliver(deliver) }

func (r *objectResource) ENotify(notification ENotification) { r.resourcePart.ENotify(notification) }

// TestAllContents_ObjectResource checks that a resource which is an object too is walked as a
// resource: its roots then their contents, not the contents of the object.
func TestAllContents_ObjectResource(t *testing.T) {
	p := newEAllContentsBenchPackage()
	resource, expected := newAllContentsResource(p, 2, 2, 1)
	object, _ := p.newTree(2, 2, 1)
	r := &objectResource{resourcePart: resource, EObject: object}
	var notifier ENotifier = r
	_, isObject := notifier.(EObject)
	_, isResource := notifier.(EResource)
	require.True(t, isObject && isResource)

	assert.Equal(t, expected, slices.Collect(AllContents(r)))
	class := expected[0].EClass()
	var instances []EObject
	for _, o := range expected {
		if class.IsSuperTypeOf(o.EClass()) {
			instances = append(instances, o)
		}
	}
	assert.Equal(t, instances, slices.Collect(AllContentsWithClass(r, class)))
}

func TestETreeIteratorWithRoot(t *testing.T) {
	emptyList := NewImmutableEList(nil)
	mockObject := NewMockEObject(t)
	it := newTreeIterator(mockObject, true, func(i any) EIterator {
		return emptyList.Iterator()
	})
	assert.True(t, it.HasNext())
	assert.Equal(t, mockObject, it.Next())
	assert.False(t, it.HasNext())
}

func TestEAllContentsIteratorEmpty(t *testing.T) {
	mockObject := newMockEContentsObject(t)
	it := newEAllContentsIterator(newEAllContentsFrame(mockObject, nil), nil)
	assert.False(t, it.HasNext())
}

func TestEAllContentsIteratorNotEmpty(t *testing.T) {
	mockGrandChild1 := newMockEContentsObject(t)
	mockGrandChild2 := newMockEContentsObject(t)
	mockChild1 := newMockEContentsObject(t, mockGrandChild1, mockGrandChild2)
	mockChild2 := newMockEContentsObject(t)
	mockObject := newMockEContentsObject(t, mockChild1, mockChild2)

	var result []any
	for it := newEAllContentsIterator(newEAllContentsFrame(mockObject, nil), nil); it.HasNext(); {
		result = append(result, it.Next())
	}
	assert.Equal(t, []any{mockChild1, mockGrandChild1, mockGrandChild2, mockChild2}, result)
}

// newEAllContentsPackage is the package of testdata/eallcontents.ecore in soft.go/codec/xml.
func newEAllContentsPackage() EPackage {
	ePackage := newTestPackage("eallcontents", "http:///org/eclipse/emf/examples/eallcontents/eallcontents.ecore/1.0.0", "eac")
	eRoot := newTestClass(ePackage, "Root")
	eParty := newTestClass(ePackage, "Party")
	eFormation := newTestClass(ePackage, "Formation")
	eAutomat := newTestClass(ePackage, "Automat")
	eUnit := newTestClass(ePackage, "Unit")
	eTheater := newTestClass(ePackage, "Theater")
	eString := GetPackage().GetEString()
	newTestReference(eRoot, "theater", eTheater, false, true, true)
	newTestReference(eParty, "formations", eFormation, true, true, true)
	newTestAttribute(eParty, "name", eString)
	newTestAttribute(eFormation, "name", eString)
	newTestReference(eFormation, "formations", eFormation, true, true, true)
	newTestReference(eFormation, "automats", eAutomat, true, true, true)
	newTestAttribute(eAutomat, "name", eString)
	newTestReference(eAutomat, "units", eUnit, true, true, true)
	newTestAttribute(eUnit, "name", eString)
	newTestReference(eTheater, "parties", eParty, true, true, true)
	return ePackage
}

// newEAllContentsResource is the resource of testdata/eallcontents.xml in soft.go/codec/xml.
func newEAllContentsResource(ePackage EPackage) EResource {
	automat := func(name string, units ...string) EObject {
		a := newTestObject(ePackage, "Automat", name)
		for _, u := range units {
			addTestValue(a, "units", newTestObject(ePackage, "Unit", u))
		}
		return a
	}
	formation := func(name string, children ...EObject) EObject {
		f := newTestObject(ePackage, "Formation", name)
		for _, c := range children {
			if c.EClass().GetName() == "Formation" {
				addTestValue(f, "formations", c)
			} else {
				addTestValue(f, "automats", c)
			}
		}
		return f
	}
	party := func(name string, formations ...EObject) EObject {
		p := newTestObject(ePackage, "Party", name)
		for _, f := range formations {
			addTestValue(p, "formations", f)
		}
		return p
	}
	theater := newTestObject(ePackage, "Theater", "")
	addTestValue(theater, "parties", party("party 1",
		formation("formation 1",
			formation("formation 2", automat("automat 1", "unit 1"), automat("automat 2", "unit 2")),
			automat("automat 3", "unit 3"),
			automat("automat 4")),
		formation("formation 3", automat("automat 5", "unit 4"))))
	addTestValue(theater, "parties", party("party 2"))
	addTestValue(theater, "parties", party("party 3",
		formation("formation 4", automat("automat 6", "unit 5"))))
	root := newTestObject(ePackage, "Root", "")
	root.ESet(root.EClass().GetEStructuralFeatureFromName("theater"), theater)

	eResource := NewEResourceSetImpl().CreateResource(NewURI("memory://eallcontents.xml"))
	eResource.GetContents().Add(root)
	return eResource
}
