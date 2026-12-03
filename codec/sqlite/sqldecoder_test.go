package sqlite

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/masagroup/soft.go/codec/xml"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func TestSQLDecoder_DecodeResource(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	uri := ecore.NewURI("testdata/library.complex.sqlite")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	r, err := os.Open(uri.String())
	require.NoError(t, err)
	defer r.Close()

	sqlDecoder := NewReaderDecoder(r, eResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
}

func TestSQLDecoder_DecodeResource_Memory(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	uri := ecore.NewURI("testdata/library.complex.sqlite")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	r, err := os.Open(uri.String())
	require.NoError(t, err)
	defer r.Close()

	sqlDecoder := NewReaderDecoder(r, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
	sqlDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
}

func BenchmarkSQLDecoder_Complex(b *testing.B) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(b, ePackage)

	// resource
	uri := ecore.NewURI("testdata/library.complex.sqlite")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	r, err := os.Open(uri.String())
	require.NoError(b, err)
	defer r.Close()

	// initialize db with reader bytes
	array, err := io.ReadAll(r)
	require.NoError(b, err)

	for b.Loop() {
		r := bytes.NewReader(array)
		sqlDecoder := NewReaderDecoder(r, eResource, nil)
		sqlDecoder.DecodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func BenchmarkSQLDecoder_Complex_Memory(b *testing.B) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(b, ePackage)

	// resource
	uri := ecore.NewURI("testdata/library.complex.sqlite")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	r, err := os.Open(uri.String())
	require.NoError(b, err)
	defer r.Close()

	// initialize db with reader bytes
	array, err := io.ReadAll(r)
	require.NoError(b, err)

	for b.Loop() {
		r := bytes.NewReader(array)
		sqlDecoder := NewReaderDecoder(r, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
		sqlDecoder.DecodeResource()
		require.True(b, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	}
}

func TestSQLDecoder_EMaps(t *testing.T) {
	// load package
	ePackage := loadPackage("emap.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/emap.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))

}

func TestSQLDecoder_SimpleNoIDs_NoObjectIDManager(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/library.simple.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
}

func TestSQLDecoder_SimpleNoIDs(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	objectIDManager := ecore.NewIncrementalIDManager()

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/library.simple.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)
	sqlResource.SetObjectIDManager(objectIDManager)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))

	require.False(t, sqlResource.GetContents().Empty())
	eRoot, _ := sqlResource.GetContents().Get(0).(ecore.EObject)
	require.NotNil(t, eRoot)
	require.Equal(t, int64(0), objectIDManager.GetID(eRoot))
}

func TestSQLDecoder_SimpleWithIDs(t *testing.T) {

	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	objectIDManager := ecore.NewIncrementalIDManager()
	sqlURI := ecore.NewURI("testdata/library.simple.ids.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)
	sqlResource.SetObjectIDManager(objectIDManager)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))

	// check id of the root
	require.False(t, sqlResource.GetContents().Empty())
	eRoot, _ := sqlResource.GetContents().Get(0).(ecore.EObject)
	require.NotNil(t, eRoot)
	// the id of the root in library.simple.xml, its row id (audit H15)
	require.Equal(t, int64(0), objectIDManager.GetID(eRoot))

}

func TestSQLDecoder_SimpleWithULIDs(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/library.simple.ulids.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)
	sqlResource.SetObjectIDManager(ecore.NewULIDManager())

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
}

func TestSQLDecoder_SimpleWithContainerIDs(t *testing.T) {
	// load package
	ePackage := loadPackage("library.simple.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/library.container.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
}

func TestSQLDecoder_SharedMemoryPool_CreateDB(t *testing.T) {
	fileName := "test.sqlite"
	dbPath := fmt.Sprintf("file:%s?mode=memory&cache=shared", fileName)
	connPool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{Flags: sqlite.OpenCreate | sqlite.OpenReadWrite | sqlite.OpenURI})
	require.NoError(t, err)
	defer connPool.Close()

	// create connection pool
	conn, err := connPool.Take(context.Background())
	require.NoError(t, err)
	defer connPool.Put(conn)

	// create a table
	// Create a table using the first connection
	err = sqlitex.ExecuteTransient(conn, "CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, name TEXT)", nil)
	require.NoError(t, err)

	// Insert data using the first connection
	err = sqlitex.ExecuteTransient(conn, "INSERT INTO users (name) VALUES ('Alice')", nil)
	require.NoError(t, err)

	conn2, err := connPool.Take(context.Background())
	require.NoError(t, err)
	defer connPool.Put(conn2)

	var id int64
	var name string
	err = sqlitex.ExecuteTransient(
		conn,
		"SELECT id, name FROM users",
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				id = stmt.ColumnInt64(0)
				name = stmt.ColumnText(1)
				return nil
			},
		})
	require.NoError(t, err)
	require.True(t, id > 0)
	require.True(t, name != "")

}

func TestSQLDecoder_SharedMemoryPool_DeserializeDB_NotWorking(t *testing.T) {
	fileName := "test.sqlite"
	dbPath := fmt.Sprintf("file:%s?mode=memory&cache=shared", fileName)
	connPool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{Flags: sqlite.OpenCreate | sqlite.OpenReadWrite | sqlite.OpenURI})
	require.NoError(t, err)
	defer connPool.Close()

	// create connection pool
	conn, err := connPool.Take(context.Background())
	require.NoError(t, err)
	defer connPool.Put(conn)

	f, err := os.Open("testdata/library.complex.sqlite")
	require.NoError(t, err)
	defer f.Close()

	// initialize db with reader bytes
	bytes, err := io.ReadAll(f)
	require.NoError(t, err)

	// set journal mode as rolling back
	bytes[18] = 0x01
	bytes[19] = 0x01

	// deserialize db in input
	err = conn.Deserialize("main", bytes)
	require.NoError(t, err)

	conn2, err := connPool.Take(context.Background())
	require.NoError(t, err)
	defer connPool.Put(conn2)

	err = sqlitex.ExecuteTransient(conn2, "SELECT COUNT(*) FROM '.packages'", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			return nil
		},
	})
	require.Error(t, err)
}

func TestSQLDecoder_SharedMemoryPool_DeserializeDB(t *testing.T) {
	fileName := "test.sqlite"
	dbPath := fmt.Sprintf("file:%s?mode=memory&cache=shared", fileName)
	connPool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{Flags: sqlite.OpenCreate | sqlite.OpenReadWrite | sqlite.OpenURI})
	require.NoError(t, err)
	defer connPool.Close()

	// create connection pool
	conn, err := connPool.Take(context.Background())
	require.NoError(t, err)
	defer connPool.Put(conn)

	f, err := os.Open("testdata/library.complex.sqlite")
	require.NoError(t, err)
	defer f.Close()

	// initialize db with reader bytes
	bytes, err := io.ReadAll(f)
	require.NoError(t, err)

	// set journal mode as rolling back
	bytes[18] = 0x01
	bytes[19] = 0x01

	input, err := sqlite.OpenConn("file::memory:", sqlite.OpenCreate|sqlite.OpenReadWrite|sqlite.OpenURI)
	require.NoError(t, err)
	defer input.Close()

	// deserialize db in input
	err = input.Deserialize("main", bytes)
	require.NoError(t, err)

	// back to conn
	back, err := sqlite.NewBackup(conn, "main", input, "main")
	require.NoError(t, err)
	done, err := back.Step(-1)
	require.NoError(t, err)
	require.False(t, done)
	err = back.Close()
	require.NoError(t, err)

	conn2, err := connPool.Take(context.Background())
	require.NoError(t, err)
	defer connPool.Put(conn2)

	count := 0
	err = sqlitex.ExecuteTransient(conn2, "SELECT COUNT(*) FROM '.packages'", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		},
	})
	require.NoError(t, err)
	require.True(t, count > 0)
}

func TestSQLDecoder_AllTypes(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/alltypes.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
}

func TestSQLDecoder_InvalidVersion(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/alltypes.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	sqlReader, err := os.Open(sqlURI.String())
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, map[string]any{OPTION_CODEC_VERSION: 2})
	sqlDecoder.DecodeResource()
	require.False(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
}

func TestSQLDecoder_DBDecoder(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/alltypes.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	connPool, err := sqlitex.NewPool(sqlURI.String(), sqlitex.PoolOptions{})
	require.NoError(t, err)
	defer connPool.Close()

	sqlDecoder := NewDBDecoder(connPool, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
}

func TestSQLDecoder_ReaderDecoder_File(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/alltypes.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file reader
	sqlReader, err := os.Open("testdata/alltypes.sqlite")
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, nil)
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
	require.False(t, sqlResource.GetContents().Empty())
}

func TestSQLDecoder_ReaderDecoder_File_WithDB(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "alltypes.sqlite")

	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/alltypes.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file reader
	sqlReader, err := os.Open("testdata/alltypes.sqlite")
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, map[string]any{OPTION_DECODER_DB_PATH: dbPath})
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
	require.False(t, sqlResource.GetContents().Empty())
	require.FileExists(t, dbPath)
}

func TestSQLDecoder_ReaderDecoder_Memory(t *testing.T) {
	// load package
	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// create resource & resourceset
	sqlURI := ecore.NewURI("testdata/alltypes.sqlite")
	sqlResource := ecore.NewEResourceImpl()
	sqlResource.SetURI(sqlURI)

	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(sqlResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file reader
	sqlReader, err := os.Open("testdata/alltypes.sqlite")
	require.NoError(t, err)
	defer sqlReader.Close()

	sqlDecoder := NewReaderDecoder(sqlReader, sqlResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
	sqlDecoder.DecodeResource()
	require.True(t, sqlResource.GetErrors().Empty(), diagnosticError(sqlResource.GetErrors()))
	require.False(t, sqlResource.GetContents().Empty())
}

func TestSQLDecoder_DecodeObject(t *testing.T) {
	mockResource := ecore.NewMockEResource(t)
	mockResource.EXPECT().GetResourceSet().Return(nil).Once()
	mockResource.EXPECT().GetURI().Return(nil).Once()
	mockResource.EXPECT().GetObjectIDManager().Return(nil).Once()
	decoder := NewReaderDecoder(nil, mockResource, nil)
	require.Panics(t, func() {
		_, _ = decoder.DecodeObject()
	})
}

// the class data of the decoder of a store are read and added by concurrent readers: the map had
// no lock, and the process crashed on the first reads of a database (audit I04)
func TestSQLDecoder_ClassDataConcurrently(t *testing.T) {
	ePackage := ecore.GetFactory().CreateEPackage()
	ePackage.SetNsURI("http://classdata")
	ePackage.SetEFactoryInstance(ecore.GetFactory().CreateEFactory())
	classes := make([]ecore.EClass, 3000)
	for i := range classes {
		classes[i] = ecore.GetFactory().CreateEClass()
		classes[i].SetName(fmt.Sprintf("C%d", i))
		ePackage.GetEClassifiers().Add(classes[i])
	}

	d := &sqlDecoder{classDataMap: map[ecore.EClass]*sqlDecoderClassData{}}
	results := make([][]*sqlDecoderClassData, 8)
	var group sync.WaitGroup
	for g := range results {
		results[g] = make([]*sqlDecoderClassData, len(classes))
		group.Go(func() {
			for i := range classes {
				// each goroutine in another order
				i = (i + g*len(classes)/len(results)) % len(classes)
				results[g][i] = d.getDecoderClassData(classes[i])
			}
		})
	}
	group.Wait()
	for g := range results {
		for i, classData := range results[g] {
			assert.Same(t, results[0][i], classData)
			assert.Equal(t, classes[i], classData.eClass)
		}
	}
}

// a feature that is not set is encoded as NULL, and decoded unset with its default value: NULL
// was decoded as the zero of the type of the feature, and set (audit H05)
func TestSQLDecoder_NullKeepsDefault(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("defaults")
	ePackage.SetNsURI("http://defaults")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Item")
	ePackage.GetEClassifiers().Add(eClass)
	attributes := []struct {
		name, literal string
		eType         ecore.EDataType
		defaultValue  any
		setValue      any
	}{
		{"s", "abc", ecore.GetPackage().GetEString(), "abc", ""},
		{"i", "5", ecore.GetPackage().GetEInt(), 5, 0},
		{"b", "true", ecore.GetPackage().GetEBoolean(), true, false},
		{"f", "1.5", ecore.GetPackage().GetEDouble(), 1.5, 0.0},
		{"n", "", ecore.GetPackage().GetEInt(), 0, 0},
	}
	features := []ecore.EAttribute{}
	for _, a := range attributes {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(a.name)
		eAttribute.SetEType(a.eType)
		eAttribute.SetDefaultValueLiteral(a.literal)
		eClass.GetEStructuralFeatures().Add(eAttribute)
		features = append(features, eAttribute)
	}
	eReference := f.CreateEReference()
	eReference.SetName("items")
	eReference.SetEType(eClass)
	eReference.SetContainment(true)
	eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(eReference)

	// a root with its features untouched, and a child with every feature set to the zero
	root := ePackage.GetEFactoryInstance().Create(eClass)
	child := ePackage.GetEFactoryInstance().Create(eClass)
	for i, a := range attributes {
		child.ESet(features[i], a.setValue)
	}
	root.EGet(eReference).(ecore.EList).Add(child)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///defaults.sqlite"))
	eResource.GetContents().Add(root)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
	NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	decodedRoot := decoded.GetContents().Get(0).(ecore.EObject)
	decodedChild := decodedRoot.EGet(eReference).(ecore.EList).Get(0).(ecore.EObject)
	for i, a := range attributes {
		assert.Equal(t, a.defaultValue, decodedRoot.EGet(features[i]), "root %s", a.name)
		assert.False(t, decodedRoot.EIsSet(features[i]), "root %s is set", a.name)
		assert.Equal(t, a.setValue, decodedChild.EGet(features[i]), "child %s", a.name)
		assert.Equal(t, child.EIsSet(features[i]), decodedChild.EIsSet(features[i]), "child %s is set", a.name)
	}
}

// newEvolutionPackage returns a package "evolution" with a class Person of string attributes,
// many-valued for the names in many
func newEvolutionPackage(attributes []string, many map[string]bool) (ecore.EPackage, ecore.EClass) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("evolution")
	ePackage.SetNsURI("http://evolution")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Person")
	ePackage.GetEClassifiers().Add(eClass)
	for _, name := range attributes {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		if many[name] {
			eAttribute.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(eAttribute)
	}
	return ePackage, eClass
}

// a database written with another version of a class is decoded by column name: the values were
// read by position, and landed in the wrong features when the class had changed (audit H10)
func TestSQLDecoder_ClassEvolution(t *testing.T) {
	ePackage, eClass := newEvolutionPackage([]string{"firstName", "lastName"}, nil)
	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///evolution.sqlite"))
	person := ePackage.GetEFactoryInstance().Create(eClass)
	person.ESet(eClass.GetEStructuralFeatureFromName("firstName"), "John")
	person.ESet(eClass.GetEStructuralFeatureFromName("lastName"), "Doe")
	eResource.GetContents().Add(person)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	for name, version := range map[string]struct {
		attributes []string
		many       map[string]bool
		expected   map[string]any
	}{
		"added before":   {[]string{"title", "firstName", "lastName"}, nil, map[string]any{"title": "", "firstName": "John", "lastName": "Doe"}},
		"reordered":      {[]string{"lastName", "firstName"}, nil, map[string]any{"firstName": "John", "lastName": "Doe"}},
		"removed":        {[]string{"lastName"}, nil, map[string]any{"lastName": "Doe"}},
		"added after":    {[]string{"firstName", "lastName", "nickName"}, nil, map[string]any{"firstName": "John", "lastName": "Doe", "nickName": ""}},
		"added many":     {[]string{"firstName", "lastName", "aliases"}, map[string]bool{"aliases": true}, map[string]any{"firstName": "John", "lastName": "Doe"}},
		"added only one": {[]string{"title"}, nil, map[string]any{"title": ""}},
	} {
		t.Run(name, func(t *testing.T) {
			ePackage, eClass := newEvolutionPackage(version.attributes, version.many)
			rs := ecore.NewEResourceSetImpl()
			rs.GetPackageRegistry().RegisterPackage(ePackage)
			decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
			NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
			require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
			require.Equal(t, 1, decoded.GetContents().Size())
			decodedPerson := decoded.GetContents().Get(0).(ecore.EObject)
			for feature, value := range version.expected {
				assert.Equal(t, value, decodedPerson.EGet(eClass.GetEStructuralFeatureFromName(feature)), feature)
			}
			if version.many["aliases"] {
				assert.True(t, decodedPerson.EGet(eClass.GetEStructuralFeatureFromName("aliases")).(ecore.EList).Empty())
			}
		})
	}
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

// the object ids are decoded with and without the container columns: with them, the id was read
// from the column of the container id (audit H09)
func TestSQLDecoder_ObjectIDWithContainerID(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("ids")
	ePackage.SetNsURI("http://ids")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Node")
	ePackage.GetEClassifiers().Add(eClass)
	eReference := f.CreateEReference()
	eReference.SetName("children")
	eReference.SetEType(eClass)
	eReference.SetContainment(true)
	eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	eClass.GetEStructuralFeatures().Add(eReference)

	for name, options := range map[string]map[string]any{
		"object id":               {OPTION_OBJECT_ID: "myID"},
		"object id, container id": {OPTION_OBJECT_ID: "myID", OPTION_CONTAINER_ID: true},
	} {
		t.Run(name, func(t *testing.T) {
			options[OPTION_IN_MEMORY_DATABASE] = true
			rs := ecore.NewEResourceSetImpl()
			rs.GetPackageRegistry().RegisterPackage(ePackage)

			idManager := ecore.NewIncrementalIDManager()
			eResource := rs.CreateResource(ecore.NewURI("file:///ids.sqlite"))
			eResource.SetObjectIDManager(idManager)
			root := ePackage.GetEFactoryInstance().Create(eClass)
			child := ePackage.GetEFactoryInstance().Create(eClass)
			root.EGet(eReference).(ecore.EList).Add(child)
			eResource.GetContents().Add(root)
			require.NoError(t, idManager.SetID(root, int64(10)))
			require.NoError(t, idManager.SetID(child, int64(20)))
			var buffer bytes.Buffer
			NewWriterEncoder(&buffer, eResource, options).EncodeResource()
			require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

			decodedManager := ecore.NewIncrementalIDManager()
			decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
			decoded.SetObjectIDManager(decodedManager)
			NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, options).DecodeResource()
			require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
			decodedRoot := decoded.GetContents().Get(0).(ecore.EObject)
			decodedChild := decodedRoot.EGet(eReference).(ecore.EList).Get(0).(ecore.EObject)
			require.Equal(t, int64(10), decodedManager.GetID(decodedRoot))
			require.Equal(t, int64(20), decodedManager.GetID(decodedChild))
		})
	}
}

func newOrderModel() *orderModel {
	f := ecore.GetFactory()
	m := &orderModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("order")
	m.ePackage.SetNsURI("http://order")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	newClass := func(name string) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		m.ePackage.GetEClassifiers().Add(eClass)
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName("name")
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
		return eClass
	}
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass, containment bool, upperBound int) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(containment)
		eReference.SetUpperBound(upperBound)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.library = newClass("Library")
	m.writer = newClass("Writer")
	m.person = newClass("Person")
	m.book = newClass("Book")
	m.writers = newReference(m.library, "writers", m.writer, true, ecore.UNBOUNDED_MULTIPLICITY)
	m.persons = newReference(m.library, "persons", m.person, true, ecore.UNBOUNDED_MULTIPLICITY)
	m.books = newReference(m.library, "books", m.book, true, ecore.UNBOUNDED_MULTIPLICITY)
	m.writerBooks = newReference(m.writer, "books", m.book, false, ecore.UNBOUNDED_MULTIPLICITY)
	m.author = newReference(m.book, "author", m.writer, false, 1)
	m.writerBooks.SetEOpposite(m.author)
	m.author.SetEOpposite(m.writerBooks)
	m.borrowed = newReference(m.person, "borrowed", m.book, false, ecore.UNBOUNDED_MULTIPLICITY)
	m.borrowers = newReference(m.book, "borrowers", m.person, false, ecore.UNBOUNDED_MULTIPLICITY)
	m.borrowed.SetEOpposite(m.borrowers)
	m.borrowers.SetEOpposite(m.borrowed)
	return m
}

// the many lists with an opposite keep their stored order, at every decode: the classes were set
// in the order of a map, and the inverse of the other side, set first, filled the list in its own
// order that the stored values did not change (audit H06)
func TestSQLDecoder_OppositeOrder(t *testing.T) {
	m := newOrderModel()
	factory := m.ePackage.GetEFactoryInstance()
	library := factory.Create(m.library)
	named := func(eClass ecore.EClass, name string, list ecore.EReference) ecore.EObject {
		o := factory.Create(eClass)
		o.ESet(eClass.GetEStructuralFeatureFromName("name"), name)
		library.EGet(list).(ecore.EList).Add(o)
		return o
	}
	writers := []ecore.EObject{named(m.writer, "w0", m.writers), named(m.writer, "w1", m.writers)}
	persons := []ecore.EObject{named(m.person, "p0", m.persons), named(m.person, "p1", m.persons), named(m.person, "p2", m.persons)}
	books := []ecore.EObject{}
	for i := range 5 {
		books = append(books, named(m.book, fmt.Sprintf("b%d", i), m.books))
	}
	// the books of the writers in an order that is not the order of the books
	for i, written := range [][]int{{3, 1, 0}, {4, 2}} {
		for _, j := range written {
			writers[i].EGet(m.writerBooks).(ecore.EList).Add(books[j])
		}
	}
	for i, borrowed := range [][]int{{3, 1, 2}, {2, 3, 0}, {1, 0, 3, 2, 4}} {
		for _, j := range borrowed {
			persons[i].EGet(m.borrowed).(ecore.EList).Add(books[j])
		}
	}
	// the borrowers of b2 and b3 in an order of their own
	books[2].EGet(m.borrowers).(ecore.EList).Move(2, 0)
	books[3].EGet(m.borrowers).(ecore.EList).Move(0, 2)
	before := m.describe(library)

	rs := ecore.NewEResourceSetImpl()
	rs.GetPackageRegistry().RegisterPackage(m.ePackage)
	eResource := rs.CreateResource(ecore.NewURI("file:///order.sqlite"))
	eResource.GetContents().Add(library)
	var buffer bytes.Buffer
	NewWriterEncoder(&buffer, eResource, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	for i := range 20 {
		decoded := rs.CreateResource(ecore.NewURI(fmt.Sprintf("file:///decoded%d.sqlite", i)))
		NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
		require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
		require.Equal(t, before, m.describe(decoded.GetContents().Get(0).(ecore.EObject)), "decode %d", i)
	}
}

func TestEnumLiteralByStoredLiteral(t *testing.T) {
	eEnum := ecore.GetFactory().CreateEEnum()
	empty := ecore.GetFactory().CreateEEnumLiteralFromContainer(eEnum)
	empty.SetName("_")
	empty.SetLiteral("")
	named := ecore.GetFactory().CreateEEnumLiteralFromContainer(eEnum)
	named.SetName("Named")
	named.SetLiteral("named")
	unset := ecore.GetFactory().CreateEEnumLiteralFromContainer(eEnum)
	unset.SetName("Unset")

	assert.Equal(t, empty, enumLiteralByStoredLiteral(eEnum, ""))
	assert.Equal(t, empty, enumLiteralByStoredLiteral(eEnum, "_"))
	assert.Equal(t, named, enumLiteralByStoredLiteral(eEnum, "named"))
	assert.Nil(t, enumLiteralByStoredLiteral(eEnum, "Named"))
	assert.Equal(t, unset, enumLiteralByStoredLiteral(eEnum, "Unset"))
	assert.Nil(t, enumLiteralByStoredLiteral(eEnum, "missing"))

	assert.Equal(t, []any{"", "_"}, storedEnumLiterals(empty))
	assert.Equal(t, []any{"named"}, storedEnumLiterals(named))
	assert.Equal(t, []any{"Unset"}, storedEnumLiterals(unset))
}

// a database written before the qualified tables, without their property, is decoded with the
// tables named by class: as the same model written with qualified tables and decoded
func TestSQLDecoder_LegacyTableNames(t *testing.T) {
	for _, name := range []string{"library.simple", "library.complex"} {
		ePackage := loadPackage(name + ".ecore")
		require.NotNil(t, ePackage)
		eResourceSet := ecore.NewEResourceSetImpl()
		eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

		// the model written with qualified tables, decoded
		xmlProcessor := xml.NewProcessor(xml.ProcessorPackages([]ecore.EPackage{ePackage}))
		model := xmlProcessor.LoadWithOptions(ecore.NewURI("testdata/"+name+".xml"), nil)
		require.True(t, model.GetErrors().Empty(), diagnosticError(model.GetErrors()))
		var buffer bytes.Buffer
		NewWriterEncoder(&buffer, model, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).EncodeResource()
		require.True(t, model.GetErrors().Empty(), diagnosticError(model.GetErrors()))
		expected := eResourceSet.CreateResource(ecore.NewURI("file:///" + name + ".qualified.sqlite"))
		NewReaderDecoder(bytes.NewReader(buffer.Bytes()), expected, map[string]any{OPTION_IN_MEMORY_DATABASE: true}).DecodeResource()
		require.True(t, expected.GetErrors().Empty(), diagnosticError(expected.GetErrors()))

		// the legacy database
		legacy := eResourceSet.CreateResource(ecore.NewURI("testdata/legacy/" + name + ".sqlite"))
		r, err := os.Open("testdata/legacy/" + name + ".sqlite")
		require.NoError(t, err)
		NewReaderDecoder(r, legacy, nil).DecodeResource()
		require.NoError(t, r.Close())
		require.True(t, legacy.GetErrors().Empty(), diagnosticError(legacy.GetErrors()))
		if name == "library.complex" {
			// written before the forward references were encoded by id: they are proxies, so the
			// models are only compared by their objects
			assert.Equal(t, countContents(expected), countContents(legacy), name)
			continue
		}
		assert.True(t, ecore.EqualsAll(expected.GetContents(), legacy.GetContents()), name)
	}
}

func countContents(eResource ecore.EResource) int {
	count := 0
	for it := eResource.GetAllContents(); it.HasNext(); it.Next() {
		count++
	}
	return count
}
