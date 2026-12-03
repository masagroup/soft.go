package sqlite

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func requireSameDB(t require.TestingT, expectedPath string, actualBytes []byte) {
	// check buffers
	expectedBytes, err := os.ReadFile(expectedPath)
	require.NoError(t, err)
	if bytes.Equal(expectedBytes, actualBytes) {
		return
	}

	// open expected db file
	expectedConn, err := sqlite.OpenConn(expectedPath)
	require.NoError(t, err)
	defer func() {
		_ = expectedConn.Close()
	}()

	// open actual db
	actualConn, err := sqlite.OpenConn(":memory:")
	require.NoError(t, err)

	// set journal mode as rolling back
	// wal journal mode cannot be loaded in memory db
	actualBytes[18] = 0x01
	actualBytes[19] = 0x01

	// deserialize bytes into db
	err = actualConn.Deserialize("", actualBytes)
	require.NoError(t, err)
	defer func() {
		_ = actualConn.Close()
	}()

	// check that db are equal
	RequireEqualDB(t, expectedConn, actualConn)
}

var fileWriter bool = false

func testSQLEncoder(t require.TestingT, eResource ecore.EResource, dbPath string, options map[string]any) {
	if fileWriter {
		w, err := os.Create(dbPath)
		require.NoError(t, err)
		defer w.Close()
		sqliteEncoder := NewWriterEncoder(w, eResource, options)
		sqliteEncoder.EncodeResource()
		require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	} else {
		w := &bytes.Buffer{}
		sqliteEncoder := NewWriterEncoder(w, eResource, options)
		sqliteEncoder.EncodeResource()
		require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
		requireSameDB(t, dbPath, w.Bytes())
	}
}

func SQLEncoder_Complex(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.complex.sqlite", nil)
}

func SQLEncoder_Complex_Memory(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.complex.sqlite", map[string]any{OPTION_IN_MEMORY_DATABASE: true})
}

func TestSQLEncoder_DataList(t *testing.T) {
	// load package
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.datalist.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.datalist.sqlite", nil)
}

func TestSQLEncoder_ComplexWithOwner(t *testing.T) {
	// load package and retrieve library / person features
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eLibraryClass)

	eLibraryOwnerFeature, _ := eLibraryClass.GetEStructuralFeatureFromName("ownerPdg").(ecore.EReference)
	require.NotNil(t, eLibraryOwnerFeature)

	ePersonClass, _ := ePackage.GetEClassifier("Person").(ecore.EClass)
	require.NotNil(t, ePersonClass)

	ePersonAdressAttribute, _ := ePersonClass.GetEStructuralFeatureFromName("address").(ecore.EAttribute)
	require.NotNil(t, ePersonAdressAttribute)

	ePersonFirstNameAttribute, _ := ePersonClass.GetEStructuralFeatureFromName("firstName").(ecore.EAttribute)
	require.NotNil(t, ePersonFirstNameAttribute)

	ePersonLastNameAttribute, _ := ePersonClass.GetEStructuralFeatureFromName("lastName").(ecore.EAttribute)
	require.NotNil(t, ePersonLastNameAttribute)

	// create a library with a owner
	eFactory := ePackage.GetEFactoryInstance()

	aPerson := eFactory.Create(ePersonClass)
	aPerson.ESet(ePersonAdressAttribute, "owner adress")
	aPerson.ESet(ePersonFirstNameAttribute, "owner first name")
	aPerson.ESet(ePersonLastNameAttribute, "owner last name")

	aLibrary := eFactory.Create(eLibraryClass)
	aLibrary.ESet(eLibraryOwnerFeature, aPerson)

	eResourceSet := ecore.CreateEResourceSet([]ecore.EPackage{ePackage})
	eResource := eResourceSet.CreateResource(ecore.NewURI("testdata/library.owner.sqlite"))
	eResource.GetContents().Add(aLibrary)

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.owner.sqlite", nil)
}

func TestSQLEncoder_Maps(t *testing.T) {
	// load package
	ePackage := loadPackage("emap.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/emap.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/emap.sqlite", nil)
}

func TestSQLEncoder_Simple(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.simple.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.simple.sqlite", nil)
}

func TestSQLEncoder_SimpleWithULIDs(t *testing.T) {
	// object id manager with predefined ulids
	ids := []ulid.ULID{}
	for _, u := range []string{
		"01HVKKK6XFK7E245WTVEMXV1T9",
		"01HVKKK6XFK7E245WTVG8BGNXB",
		"01HVKKK6XFK7E245WTVJ5G90X9",
		"01HVKKK6XFK7E245WTVKH0QADF",
		"01HVKKK6XFK7E245WTVPZ40C1T"} {
		ids = append(ids, ulid.MustParse(u))
	}
	idManager := ecore.NewULIDManagerWithGenerator(func() ulid.ULID {
		require.True(t, len(ids) > 0)
		id := ids[0]
		ids = ids[1:]
		return id
	})

	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// load resource
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := eResourceSet.CreateResource(ecore.NewURI("testdata/library.simple.xml"))
	eResource.SetObjectIDManager(idManager)
	eResource.Load()
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.simple.ulids.sqlite", map[string]any{OPTION_OBJECT_ID: "esyncID"})
}

func TestSQLEncoder_SimpleWithObjectID(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)
	// id manager
	idManager := ecore.NewIncrementalIDManager()
	// load resource
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := eResourceSet.CreateResource(ecore.NewURI("testdata/library.simple.xml"))
	eResource.SetObjectIDManager(idManager)
	eResource.Load()
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.simple.ids.sqlite", map[string]any{OPTION_OBJECT_ID: "objectID"})
}

func TestSQLEncoder_SimpleWithContainerID(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.simple.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.simple.container.sqlite", map[string]any{OPTION_CONTAINER_ID: true})
}

func TestSQLEncoder_ComplexWithContainerID(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.complex.container.sqlite", map[string]any{OPTION_CONTAINER_ID: true})
}

func TestSQLEncoder_ComplexWithContainerID_MemoryDatabase(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/library.complex.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/library.complex.container.sqlite", map[string]any{OPTION_IN_MEMORY_DATABASE: true, OPTION_CONTAINER_ID: true})
}

func TestSQLEncoder_AllTypes(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// load resource
	xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
	eResource := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/alltypes.xml"), nil)
	require.NotNil(t, eResource)
	require.True(t, eResource.IsLoaded())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.True(t, eResource.GetWarnings().Empty(), diagnosticError(eResource.GetWarnings()))

	// test encoder
	testSQLEncoder(t, eResource, "testdata/alltypes.sqlite", nil)
}

// a failed encoding writes nothing to the writer: the database written so far held the objects
// encoded before the error, and loaded without error with part of the model (audit H11)
func TestSQLEncoder_FailedWritesNothing(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("failed")
	ePackage.SetNsPrefix("failed")
	ePackage.SetNsURI("http://failed")
	eEnum := f.CreateEEnum()
	eEnum.SetName("E")
	a := f.CreateEEnumLiteral()
	a.SetName("a")
	a.SetLiteral("a")
	eEnum.GetELiterals().Add(a)
	eClass := f.CreateEClass()
	eClass.SetName("C")
	eAttribute := f.CreateEAttribute()
	eAttribute.SetName("e")
	eAttribute.SetEType(eEnum)
	eClass.GetEStructuralFeatures().Add(eAttribute)
	ePackage.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{eEnum, eClass}))

	// a literal of no enum: the encoding of the second root fails
	unknown := f.CreateEEnumLiteral()
	unknown.SetName("unknown")
	unknown.SetLiteral("unknown")

	for _, inMemory := range []bool{true, false} {
		eResource := ecore.NewEResourceImpl()
		eResource.SetURI(ecore.NewURI("file:///failed.sqlite"))
		first := ePackage.GetEFactoryInstance().Create(eClass)
		first.ESet(eAttribute, a)
		second := ePackage.GetEFactoryInstance().Create(eClass)
		second.ESet(eAttribute, unknown)
		eResource.GetContents().AddAll(ecore.NewImmutableEList([]any{first, second}))

		var buffer bytes.Buffer
		NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: inMemory}).EncodeResource()
		assert.False(t, eResource.GetErrors().Empty(), "in memory %v", inMemory)
		assert.Zero(t, buffer.Len(), "in memory %v: nothing written", inMemory)
	}
}

// all the roots of a resource are encoded, and decoded in their order
func TestSQLEncoder_Roots(t *testing.T) {
	f := ecore.GetFactory()
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(ecore.NewURI("file:///roots.sqlite"))
	for _, name := range []string{"a", "b", "c"} {
		ePackage := f.CreateEPackage()
		ePackage.SetName(name)
		eResource.GetContents().Add(ePackage)
	}
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	eDecoded := ecore.NewEResourceImpl()
	eDecoded.SetURI(ecore.NewURI("file:///roots.sqlite"))
	NewReaderDecoder(bytes.NewReader(buffer.Bytes()), eDecoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
	require.True(t, eDecoded.GetErrors().Empty(), diagnosticError(eDecoded.GetErrors()))
	names := []string{}
	for root := range eDecoded.GetContents().All() {
		names = append(names, root.(ecore.EPackage).GetName())
	}
	require.Equal(t, []string{"a", "b", "c"}, names)
}

func newItemsModel() *itemsModel {
	f := ecore.GetFactory()
	m := &itemsModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("items")
	m.ePackage.SetNsPrefix("items")
	m.ePackage.SetNsURI("http://items")
	m.itemClass = f.CreateEClass()
	m.itemClass.SetName("Item")
	m.name = f.CreateEAttribute()
	m.name.SetName("name")
	m.name.SetEType(ecore.GetPackage().GetEString())
	m.itemClass.GetEStructuralFeatures().Add(m.name)
	m.rootClass = f.CreateEClass()
	m.rootClass.SetName("Root")
	m.items = f.CreateEReference()
	m.items.SetName("items")
	m.items.SetEType(m.itemClass)
	m.items.SetContainment(true)
	m.items.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	m.rootClass.GetEStructuralFeatures().Add(m.items)
	m.ePackage.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{m.itemClass, m.rootClass}))
	return m
}

// TestSQLEncoder_OneConnection checks the encoder executes its queries on one connection, in one
// transaction: a scheduled query runs alone on a connection of the pool, and commits alone.
func TestSQLEncoder_OneConnection(t *testing.T) {
	m := newItemsModel()
	eResource := m.newResource(100)
	for _, inMemory := range []bool{false, true} {
		core, logs := observer.New(zap.DebugLevel)
		var buffer bytes.Buffer
		NewWriterEncoder(&buffer, eResource, map[string]any{
			OPTION_IN_MEMORY_DATABASE: inMemory,
			OPTION_LOGGER:             zap.New(core),
		}).EncodeResource()
		require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
		require.Zero(t, logs.FilterMessage("schedule").Len(), "in memory %v", inMemory)
		require.Positive(t, logs.FilterMessage("executing").Len(), "in memory %v", inMemory)

		// the database holds the model
		rs := ecore.NewEResourceSetImpl()
		rs.GetPackageRegistry().RegisterPackage(m.ePackage)
		decoded := rs.CreateResource(eResource.GetURI())
		NewReaderDecoder(&buffer, decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
		require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
		require.Equal(t, 1, decoded.GetContents().Size())
		require.Equal(t, 100, decoded.GetContents().Get(0).(ecore.EObject).EGet(m.items).(ecore.EList).Size())
	}
}

// TestSQLEncoder_DBFailedWritesNothing checks a failed encoding to the database of its caller writes
// nothing to it: the encoding is one transaction.
func TestSQLEncoder_DBFailedWritesNothing(t *testing.T) {
	m := newItemsModel()
	f := ecore.GetFactory()
	eEnum := f.CreateEEnum()
	eEnum.SetName("E")
	literal := f.CreateEEnumLiteral()
	literal.SetName("a")
	literal.SetLiteral("a")
	eEnum.GetELiterals().Add(literal)
	m.ePackage.GetEClassifiers().Add(eEnum)
	kind := f.CreateEAttribute()
	kind.SetName("kind")
	kind.SetEType(eEnum)
	m.itemClass.GetEStructuralFeatures().Add(kind)
	eResource := m.newResource(10)
	// a literal of no enum: the encoding of the last item fails
	unknown := f.CreateEEnumLiteral()
	unknown.SetName("unknown")
	unknown.SetLiteral("unknown")
	eResource.GetContents().Get(0).(ecore.EObject).EGet(m.items).(ecore.EList).Get(9).(ecore.EObject).ESet(kind, unknown)

	dbPath := filepath.Join(t.TempDir(), "items.sqlite")
	connPool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{})
	require.NoError(t, err)
	NewDBEncoder(connPool, eResource, nil).EncodeResource()
	require.False(t, eResource.GetErrors().Empty())
	require.NoError(t, connPool.Close())

	conn, err := sqlite.OpenConn(dbPath, sqlite.OpenReadOnly)
	require.NoError(t, err)
	defer conn.Close()
	tables := -1
	require.NoError(t, sqlitex.ExecuteTransient(conn, "SELECT COUNT(*) FROM sqlite_master", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			tables = stmt.ColumnInt(0)
			return nil
		}}))
	require.Zero(t, tables)
}

// classes of the same name in different packages have their own tables
func TestSQLEncoder_SameClassNameInTwoPackages(t *testing.T) {
	f := ecore.GetFactory()
	newPackage := func(name, attribute string) (ecore.EPackage, ecore.EClass, ecore.EAttribute) {
		ePackage := f.CreateEPackage()
		ePackage.SetName(name)
		ePackage.SetNsURI("http://" + name)
		ePackage.SetEFactoryInstance(f.CreateEFactory())
		eClass := f.CreateEClass()
		eClass.SetName("Item")
		ePackage.GetEClassifiers().Add(eClass)
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(attribute)
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
		return ePackage, eClass, eAttribute
	}
	p1, c1, title := newPackage("p1", "title")
	p2, c2, weight := newPackage("p2", "weight")
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetPackageRegistry().RegisterPackage(p1)
	eResourceSet.GetPackageRegistry().RegisterPackage(p2)
	eResource := eResourceSet.CreateResource(ecore.NewURI("file:///items.sqlite"))
	o1 := p1.GetEFactoryInstance().Create(c1)
	o1.ESet(title, "t")
	o2 := p2.GetEFactoryInstance().Create(c2)
	o2.ESet(weight, "w")
	eResource.GetContents().Add(o1)
	eResource.GetContents().Add(o2)

	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	eDecoded := eResourceSet.CreateResource(ecore.NewURI("file:///items-decoded.sqlite"))
	NewReaderDecoder(bytes.NewReader(buffer.Bytes()), eDecoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
	require.True(t, eDecoded.GetErrors().Empty(), diagnosticError(eDecoded.GetErrors()))
	require.Equal(t, 2, eDecoded.GetContents().Size())
	assert.Equal(t, "t", eDecoded.GetContents().Get(0).(ecore.EObject).EGet(title))
	assert.Equal(t, "w", eDecoded.GetContents().Get(1).(ecore.EObject).EGet(weight))
}

// an object reached by a non-containment reference which does not resolve proxies, before its
// container, is written with its container, and once
func TestSQLEncoder_ReferenceBeforeContainment(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("refs")
	ePackage.SetNsURI("http://refs")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	root := f.CreateEClass()
	root.SetName("Root")
	item := f.CreateEClass()
	item.SetName("Item")
	ePackage.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{root, item}))
	newReference := func(name string, many, containment bool) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(item)
		eReference.SetContainment(containment)
		eReference.SetResolveProxies(false)
		if many {
			eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		}
		root.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	// the references come before the containment
	first := newReference("first", false, false)
	all := newReference("all", true, false)
	items := newReference("items", true, true)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///refs.sqlite"))
	eRoot := ePackage.GetEFactoryInstance().Create(root)
	eItems := eRoot.EGet(items).(ecore.EList)
	for range 3 {
		eItems.Add(ePackage.GetEFactoryInstance().Create(item))
	}
	eRoot.ESet(first, eItems.Get(1))
	eRoot.EGet(all).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{eItems.Get(2), eItems.Get(0)}))
	eResource.GetContents().Add(eRoot)

	options := map[string]any{OPTION_CONTAINER_ID: true}
	dbPath := filepath.Join(t.TempDir(), "refs.sqlite")
	w, err := os.Create(dbPath)
	require.NoError(t, err)
	NewWriterEncoder(w, eResource, options).EncodeResource()
	require.NoError(t, w.Close())
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	// the items are written once, contained by the root in items
	conn, err := sqlite.OpenConn(dbPath, sqlite.OpenReadOnly)
	require.NoError(t, err)
	defer conn.Close()
	containers := []string{}
	require.NoError(t, sqlitex.Execute(conn, `SELECT containerID,containerFeatureID FROM ".objects" ORDER BY objectID`, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			containers = append(containers, stmt.ColumnText(0)+","+stmt.ColumnText(1))
			return nil
		},
	}))
	itemsID := strconv.Itoa(root.GetFeatureID(items))
	assert.ElementsMatch(t, []string{",", "1," + itemsID, "1," + itemsID, "1," + itemsID}, containers)

	// decoded as the same objects
	r, err := os.Open(dbPath)
	require.NoError(t, err)
	defer r.Close()
	decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
	NewReaderDecoder(r, decoded, options).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	dRoot := decoded.GetContents().Get(0).(ecore.EObject)
	dItems := dRoot.EGet(items).(ecore.EList)
	require.Equal(t, 3, dItems.Size())
	assert.Same(t, dItems.Get(1), dRoot.EGet(first))
	assert.Equal(t, []any{dItems.Get(2), dItems.Get(0)}, dRoot.EGet(all).(ecore.EList).ToArray())
}
