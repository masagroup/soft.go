package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

const libraryNSURI = "http:///org/eclipse/emf/examples/library/library.ecore/1.0.0"

// newSQLMockEPackageRegistry returns a mock package registry without factory registered by nsURI:
// the decoder creates the objects with the factory instances of the packages.
func newSQLMockEPackageRegistry(t interface {
	mock.TestingT
	Cleanup(func())
}) *ecore.MockEPackageRegistry {
	r := ecore.NewMockEPackageRegistry(t)
	r.EXPECT().GetFactory(mock.Anything).Return(nil).Maybe()
	return r
}

type dynamicSQLEObjectImpl struct {
	ecore.DynamicEObjectImpl
	sqlID int64
	store ecore.EStore
}

func newDynamicSQLEObjectImpl() *dynamicSQLEObjectImpl {
	o := new(dynamicSQLEObjectImpl)
	o.SetInterfaces(o)
	o.Initialize()
	return o
}

func (o *dynamicSQLEObjectImpl) SetSQLID(sqlID int64) {
	o.sqlID = sqlID
}

func (o *dynamicSQLEObjectImpl) GetSQLID() int64 {
	return o.sqlID
}

func (o *dynamicSQLEObjectImpl) SetEStore(store ecore.EStore) {
	o.store = store
}

func (o *dynamicSQLEObjectImpl) GetEStore() ecore.EStore {
	return o.store
}

type dynamicSQLFactory struct {
	ecore.EFactoryExt
}

func newDynamicSQLFactory() *dynamicSQLFactory {
	eFactory := new(dynamicSQLFactory)
	eFactory.SetInterfaces(eFactory)
	eFactory.Initialize()
	return eFactory
}

func (eFactory *dynamicSQLFactory) Create(eClass ecore.EClass) ecore.EObject {
	if eFactory.GetEPackage() != eClass.GetEPackage() || eClass.IsAbstract() {
		panic("The class '" + eClass.GetName() + "' is not a valid classifier")
	}
	if ecore.IsMapEntry(eClass) {
		eEntry := ecore.NewDynamicEMapEntryImpl()
		eEntry.SetEClass(eClass)
		return eEntry
	} else {
		eObject := newDynamicSQLEObjectImpl()
		eObject.SetEClass(eClass)
		return eObject
	}
}

func closeFile(f *os.File, reported *error) {
	if err := f.Close(); *reported == nil {
		*reported = err
	}
}

func copyFile(src, dest string) (err error) {
	if err = os.MkdirAll(filepath.Dir(dest), os.ModePerm); err != nil {
		return
	}

	d, err := os.Create(dest)
	if err != nil {
		return
	}
	defer closeFile(d, &err)

	s, err := os.Open(src)
	if err != nil {
		return
	}
	defer closeFile(s, &err)

	_, err = io.Copy(d, s)
	return
}

func TestSQLStore_Constructor_Create(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	require.NoError(t, err)
	require.NoError(t, s.Close())
	require.FileExists(t, dbPath)
}

func TestSQLStore_Constructor_Existing(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	require.NoError(t, err)
	require.NoError(t, s.Close())
}

func TestSQLStore_Memory_Create(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "library.base.sqlite")
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
	require.Nil(t, err)
	require.NotNil(t, s)
	require.NoError(t, err)
	require.NoError(t, s.Close())
	require.FileExists(t, dbPath)
}

func TestSQLStore_Memory_Existing(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
	require.Nil(t, err)
	require.NotNil(t, s)
	require.NoError(t, err)
	require.NoError(t, s.Close())
}

func TestSQLStore_Get_Int(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("copies")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	objectID := int64(7)
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID).Once()
	mockObject.EXPECT().SetSQLID(objectID).Return().Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	v := s.Get(mockObject, eFeature, -1)
	assert.Equal(t, 3, v)
}

func TestSQLStore_Get_Enum(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("category")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// Mystery == 0
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(7)).Once()
	mockObject.EXPECT().SetSQLID(int64(7)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Once()
	v := s.Get(mockObject, eFeature, -1)
	assert.Equal(t, 0, v)

	// Biography == 2
	mockObject.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockObject.EXPECT().SetSQLID(int64(6)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	v = s.Get(mockObject, eFeature, -1)
	assert.Equal(t, 2, v)
}

func TestSQLStore_Get_String_Null(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("name")
	require.NotNil(t, eFeature)

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	// database
	dbPath := filepath.Join(t.TempDir(), "library.owner.sqlite")
	err := copyFile("testdata/library.owner.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	v := s.Get(mockObject, eFeature, -1)
	assert.Equal(t, "", v)
}

func TestSQLStore_Get_Object_Nil(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("ownerPdg")
	require.NotNil(t, eFeature)

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	v := s.Get(mockObject, eFeature, -1)
	assert.Nil(t, v)
}

func TestSQLStore_Get_Object(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	ePackage.SetEFactoryInstance(newDynamicSQLFactory())

	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eLibraryClass)

	eLibraryOwnerFeature := eLibraryClass.GetEStructuralFeatureFromName("ownerPdg")
	require.NotNil(t, eLibraryOwnerFeature)

	ePersonClass, _ := ePackage.GetEClassifier("Person").(ecore.EClass)
	require.NotNil(t, ePersonClass)

	ePersonAdressAttribute, _ := ePersonClass.GetEStructuralFeatureFromName("address").(ecore.EAttribute)
	require.NotNil(t, ePersonAdressAttribute)

	ePersonFirstNameAttribute, _ := ePersonClass.GetEStructuralFeatureFromName("firstName").(ecore.EAttribute)
	require.NotNil(t, ePersonFirstNameAttribute)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.owner.sqlite")
	err := copyFile("testdata/library.owner.sqlite", dbPath)
	require.Nil(t, err)

	mockObject := NewMockObject(t)
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Once()
	mockObject.EXPECT().EClass().Return(eLibraryClass).Twice()
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Once()
	v, _ := s.Get(mockObject, eLibraryOwnerFeature, -1).(ecore.EObject)
	require.NotNil(t, v)
	assert.Equal(t, ePersonClass, v.EClass())

	sqlObject, _ := v.(Object)
	require.NotNil(t, sqlObject)
	assert.Equal(t, int64(2), sqlObject.GetSQLID())

	storeObject, _ := v.(ecore.EStoreProvider)
	require.NotNil(t, storeObject)
	assert.Equal(t, s, storeObject.GetEStore())
}

func TestSQLStore_Get_Reference_WithFragment(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("author")
	require.NotNil(t, eFeature)

	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	mockObject := NewMockObject(t)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.ref.sqlite")
	err := copyFile("testdata/library.ref.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockObject.EXPECT().SetSQLID(int64(6)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	v, _ := s.Get(mockObject, eFeature, -1).(ecore.EObject)
	require.NotNil(t, v)
	assert.True(t, v.EIsProxy())
	assert.Equal(t, "#//@library/@writers.0", v.(ecore.EObjectInternal).EProxyURI().String())
}

func TestSQLStore_Get_Reference_WithSQLID(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)

	eWriterClass, _ := ePackage.GetEClassifier("Writer").(ecore.EClass)
	require.NotNil(t, eWriterClass)

	eWriterFirstNameAttribute, _ := eWriterClass.GetEStructuralFeatureFromName("firstName").(ecore.EAttribute)
	require.NotNil(t, eWriterFirstNameAttribute)

	eFeature := eBookClass.GetEStructuralFeatureFromName("author")
	require.NotNil(t, eFeature)

	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	mockObject := NewMockObject(t)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.ref.sqlite")
	err := copyFile("testdata/library.ref.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject.EXPECT().GetSQLID().Return(int64(7)).Once()
	mockObject.EXPECT().SetSQLID(int64(7)).Once()
	mockObject.EXPECT().EClass().Return(eBookClass).Twice()
	mockPackageRegitry.EXPECT().GetPackage("http:///org/eclipse/emf/examples/library/library.ecore/1.0.0").Return(ePackage).Once()
	v, _ := s.Get(mockObject, eFeature, -1).(ecore.EObject)
	require.NotNil(t, v)
	assert.False(t, v.EIsProxy())
	require.Equal(t, "", v.EGet(eWriterFirstNameAttribute))
}

func TestSQLStore_Set_Int(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("copies")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// set
	objectID := int64(6)
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID).Once()
	mockObject.EXPECT().SetSQLID(objectID).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	oldValue := s.Set(mockObject, eFeature, -1, 5, true)
	assert.Equal(t, 4, oldValue)

	// check result by querying store directly
	copies := -1
	err = s.ExecuteQuery(context.Background(), "SELECT copies FROM Lendable WHERE lendableID=6",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			copies = stmt.ColumnInt(0)
			return nil
		}})
	require.NoError(t, err)
	assert.Equal(t, 5, copies)
}

func TestSQLStore_Set_Reference_Nil(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("author")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.ref.sqlite")
	err := copyFile("testdata/library.ref.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// set
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockObject.EXPECT().SetSQLID(int64(6)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	oldValue, _ := s.Set(mockObject, eFeature, -1, nil, true).(ecore.EObject)
	require.NotNil(t, oldValue)
	assert.True(t, oldValue.EIsProxy())
	assert.Equal(t, "#//@library/@writers.0", oldValue.(ecore.EObjectInternal).EProxyURI().String())

	// check result by querying store directly
	var author string
	err = s.ExecuteQuery(context.Background(), "SELECT author FROM book WHERE bookID=6",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			author = stmt.ColumnText(0)
			return nil
		}})
	require.NoError(t, err)
	require.Empty(t, author)
}

func TestSQLStore_Set_List_Primitive(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	oldValue := s.Set(mockObject, eFeature, 1, "c4", true)
	require.Equal(t, "c32", oldValue)

	// check result by querying store directly
	content := ""
	err = s.ExecuteQuery(context.Background(), "SELECT contents FROM book_contents WHERE bookID=5 AND idx=2.0",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			content = stmt.ColumnText(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, "c4", content)
}

func TestSQLStore_Get_List_String(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	v := s.Get(mockObject, eFeature, 1)
	require.Equal(t, "c32", v)
}

func TestSQLStore_IsSet_SingleValue_NotSet(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("ownerPdg")
	require.NotNil(t, eFeature)

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	isSet := s.IsSet(mockObject, eFeature)
	assert.False(t, isSet)
}

func TestSQLStore_IsSet_SingleValue(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("ownerPdg")
	require.NotNil(t, eFeature)

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	// database
	dbPath := filepath.Join(t.TempDir(), "library.owner.sqlite")
	err := copyFile("testdata/library.owner.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	isSet := s.IsSet(mockObject, eFeature)
	assert.True(t, isSet)
}

func TestSQLStore_IsSet_ManyValue_NotSet(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	// database
	dbPath := filepath.Join(t.TempDir(), "library.owner.sqlite")
	err := copyFile("testdata/library.owner.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	isSet := s.IsSet(mockObject, eFeature)
	assert.False(t, isSet)
}

func TestSQLStore_IsSet_ManyValue_Set(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	isSet := s.IsSet(mockObject, eFeature)
	assert.True(t, isSet)
}

func TestSQLStore_UnSet_Single(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("copies")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// unset
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockObject.EXPECT().SetSQLID(int64(6)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.UnSet(mockObject, eFeature)

	// check result by querying store directly
	copies := -1
	err = s.ExecuteQuery(context.Background(), "SELECT copies FROM Lendable WHERE lendableID=6",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			copies = stmt.ColumnInt(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, 0, copies)
}

func TestSQLStore_UnSet_Many(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// unset
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.UnSet(mockObject, eFeature)

	// check result by querying store directly
	count := -1
	err = s.ExecuteQuery(context.Background(), "SELECT COUNT(contents) FROM book_contents WHERE bookID=5",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, 0, count)
}

func TestSQLStore_IsEmpty_False(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.False(t, s.IsEmpty(mockObject, eFeature))
}

func TestSQLStore_IsEmpty_True(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("borrowers")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.True(t, s.IsEmpty(mockObject, eFeature))
}

func TestSQLStore_IsEmpty_NonExisting(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("borrowers")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Maybe()
	mockObject.EXPECT().EClass().Return(eClass).Once()
	assert.True(t, s.IsEmpty(mockObject, eFeature))
}

func TestSQLStore_Size(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.Equal(t, 3, s.Size(mockObject, eFeature))
}

func TestSQLStore_Size_Empty(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("borrowers")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.Equal(t, 0, s.Size(mockObject, eFeature))
}

func TestSQLStore_Size_NonExisting(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("borrowers")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Maybe()
	mockObject.EXPECT().EClass().Return(eClass).Once()
	assert.Equal(t, 0, s.Size(mockObject, eFeature))
}

func TestSQLStore_Contains_Primitive(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.True(t, s.Contains(mockObject, eFeature, "c31"))
}

func TestSQLStore_Contains_Reference(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockRef := NewMockObject(t)
	mockRef.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockRef.EXPECT().SetSQLID(int64(6)).Once()
	mockRef.EXPECT().EClass().Return(ePackage.GetEClassifier("Book").(ecore.EClass)).Maybe()
	assert.True(t, s.Contains(mockObject, eFeature, mockRef))
}

func TestSQLStore_Contains_NoTable(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("borrowers")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(1)).Once()
	mockObject.EXPECT().SetSQLID(int64(1)).Maybe()
	mockObject.EXPECT().EClass().Return(eClass).Once()
	assert.False(t, s.Contains(mockObject, eFeature, nil))
}

func TestSQLStore_IndexOf_Existing(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockRef := NewMockObject(t)
	mockRef.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockRef.EXPECT().SetSQLID(int64(6)).Once()
	mockRef.EXPECT().EClass().Return(ePackage.GetEClassifier("Book").(ecore.EClass)).Maybe()
	assert.Equal(t, 0, s.IndexOf(mockObject, eFeature, mockRef))
}

func TestSQLStore_IndexOf_NonExisting(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockRef := NewMockObject(t)
	mockRef.EXPECT().GetSQLID().Return(int64(3)).Once()
	mockRef.EXPECT().SetSQLID(int64(3)).Maybe()
	mockRef.EXPECT().EClass().Return(ePackage.GetEClassifier("Book").(ecore.EClass)).Maybe()
	assert.Equal(t, -1, s.IndexOf(mockObject, eFeature, mockRef))
}

func TestSQLStore_IndexOf_Multiple(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.indexof.sqlite")
	err := copyFile("testdata/library.indexof.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.Equal(t, 1, s.IndexOf(mockObject, eFeature, "c2"))
}

func TestSQLStore_LastIndexOf_Existing(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockRef := NewMockObject(t)
	mockRef.EXPECT().GetSQLID().Return(int64(7)).Once()
	mockRef.EXPECT().SetSQLID(int64(7)).Once()
	mockRef.EXPECT().EClass().Return(ePackage.GetEClassifier("Book").(ecore.EClass)).Maybe()
	assert.Equal(t, 1, s.LastIndexOf(mockObject, eFeature, mockRef))
}

func TestSQLStore_LastIndexOf_NonExisting(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockRef := NewMockObject(t)
	mockRef.EXPECT().GetSQLID().Return(int64(3)).Once()
	mockRef.EXPECT().SetSQLID(int64(3)).Maybe()
	mockRef.EXPECT().EClass().Return(ePackage.GetEClassifier("Book").(ecore.EClass)).Maybe()
	assert.Equal(t, -1, s.LastIndexOf(mockObject, eFeature, mockRef))
}

func TestSQLStore_LastIndexOf_Multiple(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.indexof.sqlite")
	err := copyFile("testdata/library.indexof.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.Equal(t, 2, s.LastIndexOf(mockObject, eFeature, "c2"))
}

func TestSQLStore_Remove_Object(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	ePackage.SetEFactoryInstance(newDynamicSQLFactory())

	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eLibraryClass)

	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)

	eBooksFeature := eLibraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eBooksFeature)

	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eLibraryClass).Twice()
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Once()
	book, _ := s.Remove(mockObject, eBooksFeature, 0, true).(Object)
	require.NotNil(t, book)
	assert.Equal(t, eBookClass, book.EClass())
	assert.Equal(t, int64(6), book.GetSQLID())
}

func TestSQLStore_Remove_NonExisting(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	ePackage.SetEFactoryInstance(newDynamicSQLFactory())

	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eLibraryClass)

	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)

	eBooksFeature := eLibraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eBooksFeature)

	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eLibraryClass).Twice()
	previous := s.Remove(mockObject, eBooksFeature, 2, true)
	assert.Nil(t, previous)
}

func TestSQLStore_Clear(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// clear
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Clear(mockObject, eFeature)

	// check result by querying store directly
	count := -1
	err = s.ExecuteQuery(context.Background(), "SELECT COUNT(contents) FROM book_contents WHERE bookID=5",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, 0, count)
}

func TestSQLStore_Add_First_Empty(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.emptylist.sqlite")
	err := copyFile("testdata/library.emptylist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// add
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Add(mockObject, eFeature, 0, "c0")

	// check result by querying store directly
	content := ""
	err = s.ExecuteQuery(context.Background(), "SELECT contents FROM book_contents WHERE bookID=5 ORDER BY idx ASC LIMIT 1",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			content = stmt.ColumnText(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, "c0", content)

	// check result by querying store directly
	count := -1
	err = s.ExecuteQuery(context.Background(), "SELECT COUNT(contents) FROM book_contents WHERE bookID=5",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestSQLStore_Add_First_NonEmpty(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Add(mockObject, eFeature, 0, "c0")

	// check result by querying store directly
	content := ""
	err = s.ExecuteQuery(context.Background(), "SELECT contents FROM book_contents WHERE bookID=5 ORDER BY idx ASC LIMIT 1",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			content = stmt.ColumnText(0)
			return nil
		}})
	require.NoError(t, err)
	require.Equal(t, "c0", content)
}

func TestSQLStore_Add_Last(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Add(mockObject, eFeature, 3, "c5")

	// check result by querying store directly
	content := ""
	err = s.ExecuteQuery(context.Background(), "SELECT contents FROM book_contents WHERE bookID=5 ORDER BY idx DESC LIMIT 1",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			content = stmt.ColumnText(0)
			return nil
		}})
	assert.NoError(t, err)
	assert.Equal(t, "c5", content)
}

func TestSQLStore_Add_Middle(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Add(mockObject, eFeature, 1, "c12")

	// check result by querying store directly
	content := ""
	err = s.ExecuteQuery(context.Background(), "SELECT contents FROM book_contents WHERE bookID=5 ORDER BY idx ASC LIMIT 1 OFFSET 1",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			content = stmt.ColumnText(0)
			return nil
		}})
	assert.NoError(t, err)
	assert.Equal(t, "c12", content)
}

func TestSQLStore_Add_Invalid(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	logger := newTestLogger(t.Name(), t)
	options := map[string]any{OPTION_LOGGER: logger}
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, options)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass)
	s.Add(mockObject, eFeature, 6, "c")
}

func TestSQLStore_AddAll(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()

	s.AddAll(mockObject, eFeature, 3, ecore.NewImmutableEList([]any{"c34", "c35"}))

	// check result by querying store directly
	count := 0
	err = s.ExecuteQuery(context.Background(), "SELECT COUNT(contents) FROM book_contents WHERE bookID=5",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		}})
	assert.NoError(t, err)
	assert.Equal(t, 5, count)
}

func TestSQLStore_Move_End(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// move operation
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Move(mockObject, eFeature, 0, 2, true)

	// check result by querying store directly
	idx := -1.0
	err = s.ExecuteQuery(context.Background(), "SELECT idx FROM book_contents WHERE bookID=5 ORDER BY idx DESC LIMIT 1",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			idx = stmt.ColumnFloat(0)
			return nil
		}})
	assert.NoError(t, err)
	assert.Equal(t, 4.0, idx)
}

func TestSQLStore_Move_Begin(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// move operation
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	s.Move(mockObject, eFeature, 2, 0, true)

	// check result by querying store directly
	idx := -1.0
	err = s.ExecuteQuery(context.Background(), "SELECT idx FROM book_contents WHERE bookID=5 ORDER BY idx ASC LIMIT 1",
		&sqlitex.ExecOptions{ResultFunc: func(stmt *sqlite.Stmt) error {
			idx = stmt.ColumnFloat(0)
			return nil
		}})
	assert.NoError(t, err)
	assert.Equal(t, 0.5, idx)
}

func TestSQLStore_ToArray_Primitive(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// create store
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5)).Once()
	mockObject.EXPECT().SetSQLID(int64(5)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	assert.Equal(t, []any{"c31", "c32", "c33"}, s.ToArray(mockObject, eFeature))
}

func TestSQLStore_ToArray_Objects(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	ePackage.SetEFactoryInstance(newDynamicSQLFactory())

	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eLibraryClass)

	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)

	eBooksFeature := eLibraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, eBooksFeature)

	// create store
	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	err := copyFile("testdata/library.complex.sqlite", dbPath)
	require.Nil(t, err)

	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(2)).Once()
	mockObject.EXPECT().SetSQLID(int64(2)).Once()
	mockObject.EXPECT().EClass().Return(eLibraryClass).Twice()
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Once()
	a := s.ToArray(mockObject, eBooksFeature)
	require.Equal(t, 2, len(a))
	b, _ := a[0].(ecore.EObject)
	require.NotNil(t, b)
	require.Equal(t, eBookClass, b.EClass())
}

func TestSQLStore_GetContainer(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	ePackage.SetEFactoryInstance(newDynamicSQLFactory())

	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, eLibraryClass)

	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)

	// create store
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	objectID := int64(6)
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID).Once()
	mockObject.EXPECT().SetSQLID(objectID).Once()
	mockObject.EXPECT().EClass().Return(eBookClass).Once()
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Once()

	container, feature := s.GetContainer(mockObject)
	require.NotNil(t, container)
	require.Equal(t, "Library", container.EClass().GetName())
	require.NotNil(t, feature)
	require.Equal(t, "books", feature.GetName())

}

func TestSQLStore_Serialize(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	//
	bytes, err := s.Serialize(context.Background()).Await(context.Background())
	require.NoError(t, err)
	require.NotNil(t, bytes)
	requireSameDB(t, "testdata/library.store.sqlite", bytes)
}

func TestSQLStore_SerializeBig(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_MAX_ALLOC_SIZE: 0})
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	//
	bytes, err := s.Serialize(context.Background()).Await(context.Background())
	require.NoError(t, err)
	require.NotNil(t, bytes)
	requireSameDB(t, "testdata/library.store.sqlite", bytes)
}

func TestSQLStore_GetRoots(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Once()
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	roots := s.GetRoots()
	require.Equal(t, 1, len(roots))
}

func TestSQLStore_RemoveRoot(t *testing.T) {
	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	eDocumentRootClass, _ := ePackage.GetEClassifier("DocumentRoot").(ecore.EClass)
	require.NotNil(t, eDocumentRootClass)

	objectID := int64(1)
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID)
	mockObject.EXPECT().SetSQLID(objectID).Return()
	mockObject.EXPECT().EClass().Return(eDocumentRootClass)

	s.RemoveRoot(mockObject)
	roots := s.GetRoots()
	require.Equal(t, 0, len(roots))
}

func TestSQLStore_AddRoot(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)

	eBookName := eBookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, eBookName)

	// create a book
	eFactory := ePackage.GetEFactoryInstance()
	eBook := eFactory.Create(eBookClass)
	eBook.ESet(eBookName, "MyBook")

	// database
	dbPath := filepath.Join(t.TempDir(), "library.add.sqlite")

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()
	roots := s.GetRoots()
	require.Equal(t, 0, len(roots))

	s.AddRoot(eBook)

	roots = s.GetRoots()
	require.Equal(t, 1, len(roots))
}

func TestSQLStore_ParallelRead(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("copies")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// object
	objectID := int64(7)
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID)
	mockObject.EXPECT().SetSQLID(objectID).Return()
	mockObject.EXPECT().EClass().Return(eClass)

	// readers
	numReaders := 10
	done := &sync.WaitGroup{}
	done.Add(numReaders)
	for range numReaders {
		go func() {
			v := s.Get(mockObject, eFeature, -1)
			assert.Equal(t, 3, v)
			done.Done()
		}()
	}
	done.Wait()
}

func TestSQLStore_Parallel_GetSet(t *testing.T) {
	logger := newDebugLogger()
	require.NotNil(t, logger)

	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("copies")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_LOGGER: logger})
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// object
	objectID := int64(7)
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID)
	mockObject.EXPECT().SetSQLID(objectID).Return()
	mockObject.EXPECT().EClass().Return(eClass)

	// readers
	numOperations := 20
	done := &sync.WaitGroup{}
	done.Add(numOperations)
	for i := range numOperations {
		if i%4 == 0 {
			go func() {
				v := s.Set(mockObject, eFeature, -1, 3, true)
				assert.Equal(t, 3, v)
				done.Done()
			}()
		} else {
			go func() {
				v := s.Get(mockObject, eFeature, -1)
				assert.Equal(t, 3, v)
				done.Done()
			}()
		}
	}
	done.Wait()
}

func TestSQLStore_Parallel_AddSize(t *testing.T) {
	logger := newTestLogger(t.Name(), t)
	require.NotNil(t, logger)

	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)

	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	err := copyFile("testdata/legacy/library.datalist.sqlite", dbPath)
	require.Nil(t, err)

	// create store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, map[string]any{OPTION_LOGGER: logger})
	require.Nil(t, err)
	require.NotNil(t, s)
	defer s.Close()

	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(5))
	mockObject.EXPECT().SetSQLID(int64(5))
	mockObject.EXPECT().EClass().Return(eClass)

	// readers
	numOperations := 20
	index := s.Size(mockObject, eFeature)
	for i := range numOperations {
		if i%4 == 0 {
			s.Add(mockObject, eFeature, index, fmt.Sprintf("c4%v", index))
			index++
		} else {
			size := s.Size(mockObject, eFeature)
			assert.NotEqual(t, 0, size)
		}
	}
}

func TestSQLStore_UnRegister(t *testing.T) {
	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	objectID := int64(1)
	mockObject := NewMockObject(t)
	mockObject2 := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID)
	mockObject2.EXPECT().GetSQLID().Return(2)
	mockObject.EXPECT().EContents().Return(ecore.NewImmutableEList([]any{mockObject2})).Once()
	mockObject2.EXPECT().EContents().Return(ecore.NewImmutableEList([]any{})).Once()
	// their sql ids are forgotten (audit I10)
	mockObject.EXPECT().SetSQLID(int64(0)).Once()
	mockObject2.EXPECT().SetSQLID(int64(0)).Once()
	_, err = s.UnRegister(mockObject, true).Await(context.Background())
	require.NoError(t, err)
}

func TestSQLStore_Panics(t *testing.T) {
	logger := newTestLogger(t.Name(), t)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	options := map[string]any{OPTION_LOGGER: logger}
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, options)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// a panic in an operation executed by the writer is an error of the operation
	_, err = s.execute(newOperation("test", operationWrite, nil, nil, 0, nil, func() (any, error) {
		panic("invalid test")
	}, withWait()))
	require.EqualError(t, err, "invalid test")

	_, err = s.execute(newOperation("test", operationWrite, nil, nil, 0, nil, func() (any, error) {
		panic(errors.New("invalid test"))
	}, withWait()))
	require.EqualError(t, err, "invalid test")

	// a panic in a read executed on a pool connection too
	_, err = s.execute(newOperation("test", operationRead, nil, nil, 0, nil, func() (any, error) {
		panic("invalid read")
	}, withWait()))
	require.EqualError(t, err, "invalid read")

	// the store still works : the errors are reported once by the flush
	size := 0
	require.NoError(t, s.ExecuteQuery(context.Background(), "SELECT COUNT(*) from library_books", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			size = stmt.ColumnInt(0)
			return nil
		},
	}))
	require.Equal(t, 2, size)
	require.Error(t, s.WaitOperations(context.Background(), nil))
	require.NoError(t, s.WaitOperations(context.Background(), nil))
}

func TestSQLStore_UnlockOperation_Simple(t *testing.T) {
	//t.Setenv("TestLogger", "true")
	logger := newTestLogger(t.Name(), t)

	// database
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	err := copyFile("testdata/library.store.sqlite", dbPath)
	require.Nil(t, err)

	// store
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	options := map[string]any{OPTION_LOGGER: logger, OPTION_OPERATION_TIMEOUT: 25 * time.Millisecond}
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, options)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	size := 0
	err = s.ExecuteQuery(context.Background(), "SELECT COUNT(*) from library_books", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			time.Sleep(50 * time.Millisecond)
			size = stmt.ColumnInt(0)
			return nil
		},
	})
	require.NoError(t, err)
	require.Equal(t, 2, size)
}

func newTestLogger(name string, t require.TestingT) *zap.Logger {
	var logger *zap.Logger
	testLoggerEnv := os.Getenv("TestLogger")
	isLogger, _ := strconv.ParseBool(testLoggerEnv)
	if isLogger {
		f, _ := os.Create(fmt.Sprintf("%s.log", strings.ReplaceAll(name, "/", "_")))
		pe := zap.NewDevelopmentEncoderConfig()
		pe.EncodeTime = zapcore.ISO8601TimeEncoder
		fileEncoder := zapcore.NewJSONEncoder(pe)
		consoleEncoder := zapcore.NewConsoleEncoder(pe)
		level := zap.DebugLevel
		core := zapcore.NewTee(
			zapcore.NewCore(fileEncoder, zapcore.AddSync(f), level),
			zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level),
		)
		logger = zap.New(core)
	} else {
		logger = zap.NewNop()
		require.NotNil(t, logger)
	}
	return logger
}

func newDebugLogger() *zap.Logger {
	pe := zap.NewDevelopmentEncoderConfig()
	pe.EncodeTime = zapcore.ISO8601TimeEncoder
	fileEncoder := zapcore.NewJSONEncoder(pe)
	level := zap.DebugLevel
	core := zapcore.NewTee(zapcore.NewCore(fileEncoder, &NoWriter{}, level))
	return zap.New(core)
}

// a literal set to "" was stored as its name: the stored name still decodes
// to the literal, and a lookup of the literal finds the stored row
func TestSQLStore_Enum_EmptyLiteralStoredAsName(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("category")
	require.NotNil(t, eFeature)
	eEnum, _ := eFeature.GetEType().(ecore.EEnum)
	require.NotNil(t, eEnum)
	biography := eEnum.GetEEnumLiteralByName("Biography")
	require.NotNil(t, biography)
	biography.SetLiteral("")

	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	require.NoError(t, copyFile("testdata/library.store.sqlite", dbPath))
	mockPackageRegitry := newSQLMockEPackageRegistry(t)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, mockPackageRegitry, nil)
	require.NoError(t, err)
	require.NotNil(t, s)
	defer s.Close()

	// lookup : the row stored as "Biography"
	categorySchema, err := s.getFeatureSchema(newLendable(t, eClass, 6), eFeature)
	require.NoError(t, err)
	encoded, isEncoded, err := s.encodeLookupValue(categorySchema, 2)
	require.NoError(t, err)
	require.True(t, isEncoded)
	require.Equal(t, int64(1), encoded)

	// decoding : Biography == 2
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(int64(6)).Once()
	mockObject.EXPECT().SetSQLID(int64(6)).Once()
	mockObject.EXPECT().EClass().Return(eClass).Twice()
	mockPackageRegitry.EXPECT().GetPackage(libraryNSURI).Return(ePackage).Maybe()
	assert.Equal(t, 2, s.Get(mockObject, eFeature, -1))
}

// a store reads and writes the features whose names are those of the technical columns, or
// need quoting (audit H14)
func TestSQLStore_Names(t *testing.T) {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("names")
	ePackage.SetNsURI("http://names")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Unit")
	ePackage.GetEClassifiers().Add(eClass)
	newAttribute := func(name string, many bool) ecore.EAttribute {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName(name)
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		if many {
			eAttribute.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		}
		eClass.GetEStructuralFeatures().Add(eAttribute)
		return eAttribute
	}
	unitID := newAttribute("unitID", false)
	quoted := newAttribute("a\"b", false)
	idx := newAttribute("idx", true)

	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "names.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()
	unit := ecore.NewEStoreEObjectImpl(false)
	unit.SetEClass(eClass)
	s.AddRoot(unit)
	require.NoError(t, s.Flush(ctx))
	unit.ESet(unitID, "u")
	unit.ESet(quoted, "q")
	unit.EGet(idx).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{"v", "w"}))
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, "u", s.Get(unit, unitID, -1))
	assert.Equal(t, "q", s.Get(unit, quoted, -1))
	assert.Equal(t, []any{"v", "w"}, s.ToArray(unit, idx))
}

// newDataListTestStore returns a store of a copy of the datalist test database, the book of id 5
// and its contents feature, a list of strings.
func newDataListTestStore(tb testing.TB, options map[string]any) (*Store, string, *MockObject, ecore.EStructuralFeature) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(tb, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(tb, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(tb, eFeature)

	dbPath := filepath.Join(tb.TempDir(), "library.datalist.sqlite")
	require.NoError(tb, copyFile("testdata/legacy/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, newSQLMockEPackageRegistry(tb), options)
	require.NoError(tb, err)

	book := NewMockObject(tb)
	book.EXPECT().GetSQLID().Return(int64(5)).Maybe()
	book.EXPECT().SetSQLID(int64(5)).Return().Maybe()
	book.EXPECT().EClass().Return(eClass).Maybe()
	return s, dbPath, book, eFeature
}

// countLogs returns the number of queries the store executed whose text holds part.
func countLogs(logs *observer.ObservedLogs, part string) int {
	return logs.FilterMessage("executing").Filter(func(entry observer.LoggedEntry) bool {
		return strings.Contains(entry.ContextMap()["query"].(string), part)
	}).Len()
}

// TestSQLStore_AppendWithoutWalk checks appending to a list does not read the idx of the last
// element at each append: that query walks the list from its start.
func TestSQLStore_AppendWithoutWalk(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	s, _, book, eFeature := newDataListTestStore(t, map[string]any{OPTION_LOGGER: zap.New(core)})
	defer s.Close()
	size := s.Size(book, eFeature)
	const n = 200
	for i := range n {
		s.Add(book, eFeature, size+i, fmt.Sprintf("content %d", i))
	}
	require.NoError(t, s.Flush(context.Background()))
	require.LessOrEqual(t, countLogs(logs, "LIMIT ? OFFSET ?"), 1)
	require.Equal(t, size+n, s.Size(book, eFeature))
	require.Equal(t, "content 199", s.Get(book, eFeature, size+n-1))
}

// TestSQLStore_AppendAfterWrites appends between the other writes of a list, and a write of
// another connection: the list is the one expected.
func TestSQLStore_AppendAfterWrites(t *testing.T) {
	s, dbPath, book, eFeature := newDataListTestStore(t, nil)
	defer s.Close()
	s.Clear(book, eFeature)
	expected := []any{}
	add := func(index int, value string) {
		s.Add(book, eFeature, index, value)
		expected = slices.Insert(expected, index, any(value))
	}
	appendValues := func(prefix string, n int) {
		for i := range n {
			add(len(expected), fmt.Sprintf("%s %d", prefix, i))
		}
	}
	check := func() {
		t.Helper()
		require.NoError(t, s.Flush(context.Background()))
		require.Equal(t, expected, s.ToArray(book, eFeature))
	}
	appendValues("a", 5)
	add(0, "first")
	appendValues("b", 2)
	s.Remove(book, eFeature, 3, false)
	expected = slices.Delete(expected, 3, 4)
	appendValues("c", 2)
	s.Move(book, eFeature, 0, len(expected)-1, false)
	expected = append(expected[1:], expected[0])
	appendValues("d", 2)
	s.AddAll(book, eFeature, len(expected), ecore.NewImmutableEList([]any{"e 0", "e 1"}))
	expected = append(expected, "e 0", "e 1")
	appendValues("f", 2)
	s.Move(book, eFeature, len(expected)-1, 0, false)
	expected = append([]any{expected[len(expected)-1]}, expected[:len(expected)-1]...)
	appendValues("g", 2)
	check()

	// another connection moves the last element far after: the next append is after it
	conn, err := sqlite.OpenConn(dbPath)
	require.NoError(t, err)
	var table string
	require.NoError(t, sqlitex.ExecuteTransient(conn, "SELECT name FROM sqlite_master WHERE type='table' AND name LIKE '%contents%'", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			table = stmt.ColumnText(0)
			return nil
		}}))
	require.NotEmpty(t, table)
	require.NoError(t, sqlitex.ExecuteTransient(conn, "UPDATE "+table+" SET idx=idx+100 WHERE rowid=(SELECT rowid FROM "+table+" WHERE bookID=5 ORDER BY idx DESC LIMIT 1)", nil))
	require.NoError(t, conn.Close())
	appendValues("h", 2)
	check()

	s.Clear(book, eFeature)
	expected = expected[:0]
	appendValues("i", 3)
	check()
}

// Delete deletes the rows of an object and of its contents, refuses an object still in the
// store's tree, and forgets the objects, which keep their values: the rows of the removed objects
// stayed in the database for ever (audit I08)
func TestSQLStore_Delete(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	branches := m.libraryClass.GetEStructuralFeatureFromName("branches")
	require.NotNil(t, branches)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()

	count := func(table string, where string, args ...any) int {
		var n int
		require.NoError(t, s.ExecuteQuery(ctx, `SELECT COUNT(*) FROM `+sqlEscapeIdentifier(table)+where, &sqlitex.ExecOptions{
			Args:       args,
			ResultFunc: func(stmt *sqlite.Stmt) error { n = stmt.ColumnInt(0); return nil },
		}))
		return n
	}
	newBook := func(name string) *ecore.EStoreEObjectImpl {
		book := ecore.NewEStoreEObjectImpl(false)
		book.SetEClass(m.bookClass)
		book.ESet(title, name)
		return book
	}
	newLibrary := func() *ecore.EStoreEObjectImpl {
		library := ecore.NewEStoreEObjectImpl(false)
		library.SetEClass(m.libraryClass)
		return library
	}

	// library { books: [kept, leaf], branches: [branch { books: [b1, b2] }] }
	library := newLibrary()
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	books := library.EGet(m.libraryBooks).(ecore.EList)
	kept, leaf := newBook("kept"), newBook("leaf")
	books.AddAll(ecore.NewImmutableEList([]any{kept, leaf}))
	branch := newLibrary()
	library.EGet(branches).(ecore.EList).Add(branch)
	b1, b2 := newBook("b1"), newBook("b2")
	branch.EGet(m.libraryBooks).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{b1, b2}))
	require.NoError(t, s.Flush(ctx))

	bookTable := s.schema.getClassSchema(m.bookClass).table.name
	libraryTable := s.schema.getClassSchema(m.libraryClass).table.name
	booksTable := s.schema.getClassSchema(m.libraryClass).getFeatureSchema(m.libraryBooks).table.name
	require.Equal(t, 6, count(".objects", ""))
	require.Equal(t, 4, count(bookTable, ""))
	require.Equal(t, 2, count(libraryTable, ""))
	require.Equal(t, 4, count(booksTable, ""))

	sqlID := func(object ecore.EObject) int64 {
		id, isID := s.sqlIDManager.GetObjectID(object)
		require.True(t, isID)
		return id
	}
	refused := func(object ecore.EObject, withContents bool, message string) {
		t.Helper()
		_, err := s.Delete(object, withContents).Await(ctx)
		require.ErrorContains(t, err, message)
		require.ErrorContains(t, s.Flush(ctx), message, "reported by Flush")
		assert.Equal(t, 6, count(".objects", ""), "nothing deleted")
		assert.Equal(t, 4, count(bookTable, ""), "nothing deleted")
		assert.Equal(t, 4, count(booksTable, ""), "nothing deleted")
		assert.True(t, object.(ecore.EStoreProvider).GetEStore() == ecore.EStore(s), "not detached")
	}

	// refused: a root, a contained object, an object with contents without them, an unknown object
	refused(library, true, "a root")
	refused(leaf, false, "contained")
	refused(branch, true, "contained")
	library.EGet(branches).(ecore.EList).Remove(branch)
	require.NoError(t, s.Flush(ctx))
	refused(branch, false, "has contents")
	_, err = s.Delete(newBook("unknown"), false).Await(ctx)
	require.ErrorContains(t, err, "not in the store")
	require.Error(t, s.Flush(ctx))

	// a leaf
	books.Remove(leaf)
	require.NoError(t, s.Flush(ctx))
	leafID := sqlID(leaf)
	_, err = s.Delete(leaf, false).Await(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, 5, count(".objects", ""))
	assert.Equal(t, 0, count(".objects", " WHERE objectID=?", leafID))
	assert.Equal(t, 0, count(bookTable, " WHERE "+s.schema.getClassSchema(m.bookClass).table.keyName()+"=?", leafID))
	assert.Equal(t, 3, count(bookTable, ""))
	assert.Nil(t, leaf.GetEStore(), "detached")
	assert.Equal(t, "leaf", leaf.EGet(title), "with its values")
	_, registered := s.sqlIDManager.GetObjectID(leaf)
	assert.False(t, registered, "forgotten")

	// a subtree
	branchID := sqlID(branch)
	_, err = s.Delete(branch, true).Await(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, 2, count(".objects", ""), "the library and the kept book")
	assert.Equal(t, 1, count(bookTable, ""))
	assert.Equal(t, 1, count(libraryTable, ""))
	assert.Equal(t, 1, count(booksTable, ""), "the list rows of the branch")
	assert.Equal(t, 0, count(booksTable, " WHERE "+s.schema.getClassSchema(m.libraryClass).table.keyName()+"=?", branchID))
	for _, object := range []*ecore.EStoreEObjectImpl{branch, b1, b2} {
		assert.Nil(t, object.GetEStore(), "detached")
	}
	assert.Equal(t, "b1", b1.EGet(title))
	assert.Equal(t, []any{b1, b2}, branch.EGet(m.libraryBooks).(ecore.EList).ToArray(), "with its contents")
	assert.Equal(t, "kept", s.Get(kept, title, -1), "the other objects are kept")

	// added again : encoded again, under a new id
	books.Add(leaf)
	require.NoError(t, s.Flush(ctx))
	assert.NotEqual(t, leafID, sqlID(leaf))
	assert.Equal(t, "leaf", s.Get(leaf, title, -1))
	assert.Equal(t, 3, count(".objects", ""))
}

// tableCount returns the number of tables of the database file at path
func tableCount(t *testing.T, path string) int {
	conn, err := sqlite.OpenConn(path, sqlite.OpenReadOnly)
	require.NoError(t, err)
	defer conn.Close()
	count := 0
	require.NoError(t, sqlitex.ExecuteTransient(conn, "SELECT count(*) FROM sqlite_master WHERE type='table'", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			count = stmt.ColumnInt(0)
			return nil
		},
	}))
	return count
}

// two in-memory stores of files of the same name in other directories each have their own
// database: they used one, and the second emptied the first, on disk too (audit I01)
func TestSQLStore_Memory_SameFileName(t *testing.T) {
	pathA := filepath.Join(t.TempDir(), "history.sqlite")
	pathB := filepath.Join(t.TempDir(), "history.sqlite")
	require.NoError(t, copyFile("testdata/library.store.sqlite", pathA))
	tables := tableCount(t, pathA)
	require.Greater(t, tables, 0)

	options := map[string]any{OPTION_IN_MEMORY_DATABASE: true}
	a, err := NewStore(pathA, ecore.NewURI(""), nil, nil, options)
	require.NoError(t, err)
	b, err := NewStore(pathB, ecore.NewURI(""), nil, nil, options)
	require.NoError(t, err)
	require.NoError(t, b.Close())
	require.NoError(t, a.Close())

	require.Equal(t, tables, tableCount(t, pathA))
}

// goroutines reading the store in the body of an All loop, as many as the connections of the pool,
// all end: each took a second connection while it held one, and they waited for each other for ever
// (audit I02)
func TestSQLStore_NestedReadsInAll(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/legacy/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()
	book := newLendable(t, eClass, 5)
	// the types of the features are resolved before the goroutines read: the proxies of a
	// metamodel are resolved without synchronization (ecore GetEType)
	require.Len(t, s.ToArray(book, eFeature), 3)

	const n = 10 // the connections of the pool
	var inside, done sync.WaitGroup
	inside.Add(n)
	sizes := make([][]int, n)
	for g := range n {
		done.Go(func() {
			first := true
			for range s.All(book, eFeature) {
				if first {
					// the goroutines are all in their loop body, each holding a connection
					first = false
					inside.Done()
					inside.Wait()
				}
				sizes[g] = append(sizes[g], s.Size(book, eFeature))
			}
		})
	}
	ended := make(chan struct{})
	go func() {
		done.Wait()
		close(ended)
	}()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "the goroutines reading the store in an All loop wait for each other")
	}
	for g := range n {
		require.Equal(t, []int{3, 3, 3}, sizes[g])
	}
}

// a database above the allocation limit is serialized by the writer, after a write or in memory:
// the backup was refused in the transaction of the writer, and left the store unable to close
// (audit I05)
func TestSQLStore_SerializeBigByWriter(t *testing.T) {
	for _, memory := range []bool{false, true} {
		t.Run(map[bool]string{false: "file", true: "memory"}[memory], func(t *testing.T) {
			s, _, eClass, eFeature := newWriterTestStore(t, map[string]any{
				OPTION_MAX_ALLOC_SIZE:     0,
				OPTION_IN_MEMORY_DATABASE: memory,
			})
			ctx := context.Background()
			bytes, err := s.Serialize(ctx).Await(ctx)
			require.NoError(t, err)
			require.NotEmpty(t, bytes)

			// pending write: the writer serializes
			s.Set(newLendable(t, eClass, 6), eFeature, -1, 9, false)
			bytes, err = s.Serialize(ctx).Await(ctx)
			require.NoError(t, err)
			require.NotEmpty(t, bytes)
			require.NoError(t, s.Close())
		})
	}
}

func newStoreSQLEObjectImpl(eClass ecore.EClass) *storeSQLEObjectImpl {
	o := &storeSQLEObjectImpl{}
	o.SetInterfaces(o)
	o.Initialize()
	o.SetEClass(eClass)
	return o
}

func countObjects(t *testing.T, s *Store) int {
	var objects int
	require.NoError(t, s.ExecuteQuery(context.Background(), `SELECT COUNT(*) FROM ".objects"`, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error { objects = stmt.ColumnInt(0); return nil },
	}))
	return objects
}

// an Object carrying the sql id of the row of an object of another class, from another database,
// is encoded with a new id: it was bound to that row, its values were lost and its writes updated
// the rows of the other object (audit I10)
func TestSQLStore_ObjectWithForeignSQLID(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	libraryName := m.libraryClass.GetEStructuralFeatureFromName("name")
	require.NotNil(t, libraryName)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()

	library := newStoreSQLEObjectImpl(m.libraryClass)
	library.ESet(libraryName, "L")
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	libraryID := library.GetSQLID()
	require.NotZero(t, libraryID)

	// a book of another database, with the id of the library here
	book := newStoreSQLEObjectImpl(m.bookClass)
	book.ESet(title, "T")
	book.SetSQLID(libraryID)
	library.EGet(m.libraryBooks).(ecore.EList).Add(book)
	require.NoError(t, s.Flush(ctx))
	assert.NotEqual(t, libraryID, book.GetSQLID())
	assert.Equal(t, 2, countObjects(t, s), "the book is encoded")
	assert.Equal(t, "T", s.Get(book, title, -1))
	s.Set(book, title, -1, "U", false)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, "U", s.Get(book, title, -1))
	assert.Equal(t, "L", s.Get(library, libraryName, -1))
}

// an Object unregistered forgets its sql id, and is encoded again, with its values, when added
// again: it kept its id and was bound again to its old rows (audit I10)
func TestSQLStore_ObjectUnRegisteredForgetsSQLID(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer func() { _ = s.Close() }()

	library := newStoreSQLEObjectImpl(m.libraryClass)
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	books := library.EGet(m.libraryBooks).(ecore.EList)
	book := newStoreSQLEObjectImpl(m.bookClass)
	book.ESet(title, "T")
	books.Add(book)
	require.NoError(t, s.Flush(ctx))
	oldID := book.GetSQLID()
	require.NotZero(t, oldID)

	books.Remove(book)
	_, err = s.UnRegister(book, true).Await(ctx)
	require.NoError(t, err)
	require.NoError(t, s.Flush(ctx))
	assert.Zero(t, book.GetSQLID(), "the sql id is forgotten")
	assert.Nil(t, book.GetEStore(), "detached")
	assert.Equal(t, "T", book.EGet(title), "with its values")

	books.Add(book)
	require.NoError(t, s.Flush(ctx))
	assert.NotZero(t, book.GetSQLID())
	assert.NotEqual(t, oldID, book.GetSQLID(), "encoded again")
	assert.Equal(t, "T", s.Get(book, title, -1))
}

// a read of a dirty object waits for a writer busy longer than the operation timeout, and returns
// the content of the store: it returned an empty content, which a caching list kept (audit I03)
func TestSQLStore_ReadWaitsForBusyWriter(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/legacy/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_OPERATION_TIMEOUT: 50 * time.Millisecond})
	require.NoError(t, err)
	defer s.Close()
	book := newLendable(t, eClass, 5)

	// a long operation, or a backlog: the writer is busy 4 timeouts
	release := blockWriter(t, s)
	time.AfterFunc(200*time.Millisecond, release)
	s.Add(book, eFeature, 3, "c34") // the book is dirty
	assert.Equal(t, 4, s.Size(book, eFeature))
	assert.Equal(t, []any{"c31", "c32", "c33", "c34"}, s.ToArray(book, eFeature))
	require.NoError(t, s.Flush(context.Background()))
}

// an operation gives up after the operation timeout once the writer waits for the lock of an
// object, which the caller may hold
func TestSQLStore_OperationGivesUpWhenWriterWaitsForLock(t *testing.T) {
	timeout := 50 * time.Millisecond
	s, _, _, _ := newWriterTestStore(t, map[string]any{OPTION_OPERATION_TIMEOUT: timeout})
	defer s.Close()

	release := blockWriter(t, s)
	// as encodeObject waiting for the lock of an object
	s.lockWaitStart.Store(time.Now().UnixNano())
	start := time.Now()
	require.ErrorIs(t, s.ExecuteQuery(context.Background(), "UPDATE lendable SET copies=5 WHERE lendableID=6", nil), ErrStoreOperationTimeout)
	assert.Less(t, time.Since(start), maxOperationTimeouts*timeout)
	s.lockWaitStart.Store(0)
	release()
	require.ErrorIs(t, s.Flush(context.Background()), ErrStoreOperationTimeout)
}

// Flush and Close wait for a writer busy longer than the operation timeout, and return the errors
// of the operations: they returned ErrStoreOperationTimeout, and the flush, executed later, took
// the errors nobody read (audit I06)
func TestSQLStore_FlushWaitsAndReportsErrors(t *testing.T) {
	timeout := 20 * time.Millisecond
	for _, close := range []bool{false, true} {
		s, _, _, _ := newWriterTestStore(t, map[string]any{OPTION_OPERATION_TIMEOUT: timeout})
		s.AddRoot(nil) // a failing write
		release := blockWriter(t, s)
		time.AfterFunc(2*maxOperationTimeouts*timeout, release)
		var err error
		if close {
			err = s.Close()
		} else {
			err = s.Flush(context.Background())
		}
		assert.Error(t, err, "close %v", close)
		assert.NotErrorIs(t, err, ErrStoreOperationTimeout, "close %v", close)
		if !close {
			assert.NoError(t, s.Flush(context.Background()), "reported once")
			require.NoError(t, s.Close())
		}
	}
}

// newLendable creates a mock of the lendable whose id is objectID in the test database
func newLendable(t *testing.T, eClass ecore.EClass, objectID int64) *MockObject {
	mockObject := NewMockObject(t)
	mockObject.EXPECT().GetSQLID().Return(objectID).Maybe()
	mockObject.EXPECT().SetSQLID(objectID).Return().Maybe()
	// forgotten by UnRegister (audit I10)
	mockObject.EXPECT().SetSQLID(int64(0)).Return().Maybe()
	mockObject.EXPECT().EClass().Return(eClass).Maybe()
	return mockObject
}

// blockWriter gives the writer an operation that blocks until the returned function is called :
// the operations enqueued meanwhile stay pending
func blockWriter(t *testing.T, s *Store) (release func()) {
	blocking := newLendable(t, nil, -1)
	started := make(chan struct{})
	releaseCh := make(chan struct{})
	op := newOperation("block", operationWrite, blocking, nil, -1, nil, func() (any, error) {
		close(started)
		<-releaseCh
		return nil, nil
	})
	s.enqueue(op)
	<-started
	return func() { close(releaseCh) }
}

// onWriter gives the writer an operation executing fn, on an object of its own; the returned
// channel is closed once it is executed
func onWriter(t *testing.T, s *Store, fn func()) <-chan struct{} {
	op := newOperation("test", operationWrite, newLendable(t, nil, -1), nil, -1, nil, func() (any, error) {
		fn()
		return nil, nil
	}, withWait())
	s.enqueue(op)
	return op.done
}

// queueLen is the number of operations waiting for the writer
func queueLen(s *Store) int {
	s.mutexWriter.Lock()
	defer s.mutexWriter.Unlock()
	return len(s.queue)
}

func TestSQLStore_Writer_GroupCommit(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// the writer is blocked in a transaction : the writes pile up in the queue
	release := blockWriter(t, s)
	require.True(t, s.isTransactionOpen())
	for i := range 100 {
		s.Set(lendable, eFeature, -1, 10+i, false)
	}
	s.mutexWriter.Lock()
	queued := len(s.queue)
	s.mutexWriter.Unlock()
	require.Equal(t, 100, queued)

	// nothing is committed yet
	require.Equal(t, 4, countCopies(t, dbPath, 6))

	// released : the writes are executed and committed in one transaction
	release()
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.False(t, s.isTransactionOpen())
	require.Equal(t, 109, countCopies(t, dbPath, 6))
	require.Equal(t, 109, s.Get(lendable, eFeature, -1))
}

func TestSQLStore_Writer_ReadPendingWrite(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	release := blockWriter(t, s)
	defer release()

	// a pending Set is read without waiting for the writer
	s.Set(lendable, eFeature, -1, 9, false)
	require.Equal(t, 9, s.Get(lendable, eFeature, -1))
	require.True(t, s.IsSet(lendable, eFeature))

	// an UnSet too
	go s.UnSet(lendable, eFeature)
	require.Eventually(t, func() bool {
		return s.pendingOperation(lendable, eFeature, -1) != nil && s.pendingOperation(lendable, eFeature, -1).cmd == "UnSet"
	}, time.Second, time.Millisecond)
	require.Equal(t, 0, s.Get(lendable, eFeature, -1)) // the default
	require.False(t, s.IsSet(lendable, eFeature))
}

func TestSQLStore_Writer_ReadDirtyObjectOrdered(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	release := blockWriter(t, s)
	s.Add(lendable, eFeature, 0, nil) // an invalid write on the object : it is dirty, the read waits for the writer
	got := make(chan any, 1)
	go func() { got <- s.Get(lendable, eFeature, -1) }()
	select {
	case <-got:
		require.Fail(t, "the read of a dirty object was executed before the pending write")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case v := <-got:
		require.Equal(t, 4, v)
	case <-time.After(5 * time.Second):
		require.Fail(t, "the read was not executed")
	}
}

func TestSQLStore_Writer_ReadCleanObjectNotBlocked(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	dirty := newLendable(t, eClass, 6)
	clean := newLendable(t, eClass, 7)

	release := blockWriter(t, s)
	defer release()
	s.Set(dirty, eFeature, -1, 9, false)

	// the read of an object untouched by the pending writes runs on a pool connection
	start := time.Now()
	require.Equal(t, 3, s.Get(clean, eFeature, -1))
	require.Less(t, time.Since(start), time.Second)
}

func TestSQLStore_Writer_MemoryDatabase_ReadAfterWrite(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
	lendable := newLendable(t, eClass, 6)

	s.Set(lendable, eFeature, -1, 9, false)
	require.Equal(t, 9, s.Get(lendable, eFeature, -1))
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 9, s.Get(lendable, eFeature, -1))

	// the memory database is written to the file at close
	require.NoError(t, s.Close())
	require.Equal(t, 9, countCopies(t, dbPath, 6))
}

func TestSQLStore_Writer_ClosePendingOperations(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	lendable := newLendable(t, eClass, 6)

	release := blockWriter(t, s)
	for i := range 50 {
		s.Set(lendable, eFeature, -1, 100+i, false)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		release()
	}()
	require.NoError(t, s.Close())
	require.Equal(t, 149, countCopies(t, dbPath, 6))

	// operations after close are rejected
	require.Error(t, s.ExecuteQuery(context.Background(), "SELECT 1", nil))
}

func TestSQLStore_Writer_ErrorNoPoison(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// a failing write
	require.Error(t, s.ExecuteQuery(context.Background(), "INSERT INTO unknown VALUES (1)", nil))

	// the next operations work, the error is reported once
	s.Set(lendable, eFeature, -1, 9, false)
	require.NoError(t, s.ExecuteQuery(context.Background(), "SELECT 1", nil))
	require.Equal(t, 9, s.Get(lendable, eFeature, -1))
	require.Error(t, s.WaitOperations(context.Background(), nil))
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 9, s.Get(lendable, eFeature, -1))
}

func TestSQLStore_Writer_FlushReentrant(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, newSQLMockEPackageRegistry(t), nil)
	require.NoError(t, err)
	defer s.Close()

	book := NewMockObject(t)
	book.EXPECT().GetSQLID().Return(int64(5)).Maybe()
	book.EXPECT().SetSQLID(int64(5)).Return().Maybe()
	book.EXPECT().EClass().Return(eClass).Maybe()

	// a write makes the book dirty : its reads are executed by the writer
	size := s.Size(book, eFeature)
	s.Add(book, eFeature, size, "last")

	// the writer iterates the contents; the iteration calls the store back :
	// a nested iteration of the same feature, and a flush
	outer := 0
	for range s.All(book, eFeature) {
		outer++
		inner := 0
		for range s.All(book, eFeature) {
			inner++
		}
		require.Equal(t, size+1, inner)
		require.NoError(t, s.WaitOperations(context.Background(), nil))
	}
	require.Equal(t, size+1, outer)
}

func TestSQLStore_Writer_SerializeCancelledWhileQueued(t *testing.T) {
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()

	release := blockWriter(t, s)
	s.AddRoot(nil) // a global write : the serialization waits for the writer
	ctx, cancel := context.WithCancel(context.Background())
	p := s.Serialize(ctx)
	cancel()
	_, err := p.Await(context.Background())
	require.ErrorIs(t, err, context.Canceled)
	release()
	require.Error(t, s.WaitOperations(context.Background(), nil)) // the AddRoot of nil
}

func TestSQLStore_Writer_SerializeCommitsPending(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	s.Set(lendable, eFeature, -1, 9, false)
	bytes, err := s.Serialize(context.Background()).Await(context.Background())
	require.NoError(t, err)

	// the serialized database holds the write
	serializedPath := filepath.Join(t.TempDir(), "serialized.sqlite")
	require.NoError(t, os.WriteFile(serializedPath, bytes, 0644))
	require.Equal(t, 9, countCopies(t, serializedPath, 6))
}

func TestSQLStore_Writer_ContainsUnknownObject(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	booksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, booksFeature)
	bookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, bookClass)

	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	require.NoError(t, copyFile("testdata/library.complex.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()

	countObjects := func() (count int) {
		require.NoError(t, s.ExecuteQuery(context.Background(), `SELECT COUNT(*) FROM ".objects"`, &sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				count = stmt.ColumnInt(0)
				return nil
			}}))
		return
	}
	objects := countObjects()

	// an object unknown to the store is not in the list, and looking for it does not write it
	library := newLendable(t, libraryClass, 2)
	unknown := NewMockObject(t)
	unknown.EXPECT().GetSQLID().Return(int64(0)).Maybe()
	unknown.EXPECT().EClass().Return(bookClass).Maybe()
	require.False(t, s.Contains(library, booksFeature, unknown))
	require.Equal(t, -1, s.IndexOf(library, booksFeature, unknown))
	require.Equal(t, -1, s.LastIndexOf(library, booksFeature, unknown))
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, objects, countObjects())

	// a known one is found
	book := newLendable(t, bookClass, 6)
	require.True(t, s.Contains(library, booksFeature, book))
	require.GreaterOrEqual(t, s.IndexOf(library, booksFeature, book), 0)
}

func TestSQLStore_Writer_ParallelWritersReaders(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	wg := sync.WaitGroup{}
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Set(lendable, eFeature, -1, i, i%2 == 0)
			v := s.Get(lendable, eFeature, -1)
			assert.IsType(t, 0, v)
		}()
	}
	wg.Wait()
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, s.Get(lendable, eFeature, -1), countCopies(t, dbPath, 6))
}

func TestSQLStore_Writer_CommitMaxOperations(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, map[string]any{OPTION_COMMIT_MAX_OPERATIONS: 10})
	defer s.Close()
	lendable6 := newLendable(t, eClass, 6)
	lendable7 := newLendable(t, eClass, 7)

	// the blocking operation and 9 Set are 10 operations : the writer commits after them,
	// although its queue is not empty
	release := blockWriter(t, s)
	for i := range 9 {
		s.Set(lendable6, eFeature, -1, 10+i, false)
	}
	type state struct {
		copies     int
		err        error
		clean      bool
		stillDirty bool
	}
	got := make(chan state, 1)
	onWriter(t, s, func() {
		copies, err := committedCopies(dbPath, 6)
		got <- state{
			copies: copies,
			err:    err,
			// the object written before the commit is clean, the one of a still queued operation is not
			clean:      s.canReadConcurrently(newOperation("Get", operationRead, lendable6, eFeature, -1, nil, nil)),
			stillDirty: !s.canReadConcurrently(newOperation("Get", operationRead, lendable7, eFeature, -1, nil, nil)),
		}
	})
	s.Set(lendable7, eFeature, -1, 20, false)
	release()

	st := <-got
	require.NoError(t, st.err)
	require.Equal(t, 18, st.copies)
	require.True(t, st.clean)
	require.True(t, st.stillDirty)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 20, countCopies(t, dbPath, 7))
}

func TestSQLStore_Writer_CommitMaxDuration(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, map[string]any{OPTION_COMMIT_MAX_DURATION: 50 * time.Millisecond})
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// a transaction open longer than the duration is committed, although the queue is not empty
	release := blockWriter(t, s)
	s.Set(lendable, eFeature, -1, 9, false)
	onWriter(t, s, func() { time.Sleep(100 * time.Millisecond) })
	type result struct {
		copies int
		err    error
	}
	got := make(chan result, 1)
	onWriter(t, s, func() {
		copies, err := committedCopies(dbPath, 6)
		got <- result{copies, err}
	})
	release()

	r := <-got
	require.NoError(t, r.err)
	require.Equal(t, 9, r.copies)
}

func TestSQLStore_Writer_ErrorRollsTransactionBack(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	lendable6 := newLendable(t, eClass, 6)
	lendable7 := newLendable(t, eClass, 7)
	copies7 := countCopies(t, dbPath, 7)

	// a write, then an error rolling the transaction back, then a write
	release := blockWriter(t, s)
	s.Set(lendable6, eFeature, -1, 9, false)
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.ExecuteQuery(context.Background(), `INSERT OR ROLLBACK INTO ".objects" (objectID, classID) VALUES (1, 1)`, nil)
	}()
	require.Eventually(t, func() bool { return queueLen(s) == 2 }, time.Second, time.Millisecond)
	s.Set(lendable7, eFeature, -1, 8, false)
	release()

	require.ErrorContains(t, <-errCh, "constraint")
	err := s.WaitOperations(context.Background(), nil)
	require.ErrorIs(t, err, ErrStoreFailed)
	require.ErrorContains(t, err, "constraint")
	require.False(t, s.isTransactionOpen())

	// the write before the error is lost with the transaction : the store has failed
	require.ErrorIs(t, s.Err(), ErrStoreFailed)
	require.Equal(t, 4, countCopies(t, dbPath, 6))
	// the write after the error is not executed
	require.Equal(t, copies7, countCopies(t, dbPath, 7))

	// no operation is accepted anymore
	require.Nil(t, s.Get(lendable6, eFeature, -1))
	s.Set(lendable6, eFeature, -1, 10, false)
	require.ErrorIs(t, s.WaitOperations(context.Background(), nil), ErrStoreFailed)
	require.Equal(t, 4, countCopies(t, dbPath, 6))
	require.ErrorIs(t, s.ExecuteQuery(context.Background(), "UPDATE lendable SET copies=5 WHERE lendableID=6", nil), ErrStoreFailed)
	_, err = s.Serialize(context.Background()).Await(context.Background())
	require.ErrorIs(t, err, ErrStoreFailed)

	// close reports the failure and closes the connections
	require.ErrorIs(t, s.Close(), ErrStoreFailed)
	require.Equal(t, 4, countCopies(t, dbPath, 6))
}

// the ids registered by a lost transaction are wrong : the store fails instead of writing
// references to objects that are not in the database
func TestSQLStore_Writer_ErrorRollsTransactionBack_NewObjects(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	booksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, booksFeature)
	bookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, bookClass)
	titleFeature := bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, titleFeature)

	dbPath := filepath.Join(t.TempDir(), "library.sqlite")
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	library := ecore.NewEStoreEObjectImpl(false)
	library.SetEClass(libraryClass)
	library.SetEStore(s)
	s.AddRoot(library)
	require.NoError(t, s.Flush(context.Background()))

	// a new book encoded in a transaction rolled back by an error
	book := ecore.NewEStoreEObjectImpl(false)
	book.SetEClass(bookClass)
	book.SetEStore(s)
	release := blockWriter(t, s)
	s.Add(library, booksFeature, 0, book)
	go func() {
		_ = s.ExecuteQuery(context.Background(), `INSERT OR ROLLBACK INTO ".objects" (objectID, classID) VALUES (1, 1)`, nil)
	}()
	require.Eventually(t, func() bool { return queueLen(s) == 2 }, time.Second, time.Millisecond)
	release()
	require.ErrorIs(t, s.Flush(context.Background()), ErrStoreFailed)

	// the book has an id but no row : the store refuses to write it
	s.Set(book, titleFeature, -1, "title", false)
	require.ErrorIs(t, s.Flush(context.Background()), ErrStoreFailed)
	require.ErrorIs(t, s.Close(), ErrStoreFailed)

	// the database holds the library without book
	conn, err := sqlite.OpenConn(dbPath, sqlite.OpenReadOnly)
	require.NoError(t, err)
	defer conn.Close()
	objects, err := sqlitex.ResultInt(conn.Prep(`SELECT count(*) FROM ".objects"`))
	require.NoError(t, err)
	require.Equal(t, 1, objects)
}

func TestSQLStore_Writer_BeginError(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// the writer fails at once when the database is locked
	<-onWriter(t, s, func() { s.writerConn.SetBusyTimeout(0) })
	require.NoError(t, s.WaitOperations(context.Background(), nil))

	// another connection holds the write lock : the writer can't begin its transaction
	conn, err := sqlite.OpenConn(dbPath, sqlite.OpenReadWrite|sqlite.OpenWAL)
	require.NoError(t, err)
	defer conn.Close()
	require.NoError(t, sqlitex.ExecuteTransient(conn, "BEGIN IMMEDIATE;", nil))
	s.Set(lendable, eFeature, -1, 9, false)
	require.ErrorContains(t, s.WaitOperations(context.Background(), nil), "locked")
	require.False(t, s.isTransactionOpen())

	// the failed write is not pending anymore
	require.NoError(t, sqlitex.ExecuteTransient(conn, "ROLLBACK;", nil))
	require.Equal(t, 4, s.Get(lendable, eFeature, -1))

	// the next write begins a transaction
	s.Set(lendable, eFeature, -1, 10, false)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 10, countCopies(t, dbPath, 6))
}

func TestSQLStore_Writer_CommitError(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// foreign keys are enabled outside of a transaction : a flush operation has none
	_, err := s.execute(newOperation("foreign keys", operationWrite, nil, nil, -1, nil, func() (any, error) {
		return nil, sqlitex.ExecuteTransient(s.writerConn, "PRAGMA foreign_keys=ON;", nil)
	}, withFlush(), withWait()))
	require.NoError(t, err)
	require.NoError(t, s.ExecuteQuery(context.Background(), "CREATE TABLE parent (id INTEGER PRIMARY KEY)", nil))
	require.NoError(t, s.ExecuteQuery(context.Background(), "CREATE TABLE child (parentID INTEGER REFERENCES parent(id) DEFERRABLE INITIALLY DEFERRED)", nil))
	require.NoError(t, s.WaitOperations(context.Background(), nil))

	// a write, and a deferred violation detected by the commit
	release := blockWriter(t, s)
	s.Set(lendable, eFeature, -1, 9, false)
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.ExecuteQuery(context.Background(), "INSERT INTO child VALUES (42)", nil)
	}()
	require.Eventually(t, func() bool { return queueLen(s) == 2 }, time.Second, time.Millisecond)
	release()
	require.NoError(t, <-errCh)

	// the commit error is reported by the next wait, the transaction is rolled back and
	// the store has failed
	err = s.WaitOperations(context.Background(), nil)
	require.ErrorIs(t, err, ErrStoreFailed)
	require.ErrorContains(t, err, "FOREIGN KEY")
	require.False(t, s.isTransactionOpen())
	require.Equal(t, 4, countCopies(t, dbPath, 6))

	// the next write is refused
	s.Set(lendable, eFeature, -1, 10, false)
	require.ErrorIs(t, s.WaitOperations(context.Background(), nil), ErrStoreFailed)
	require.Equal(t, 4, countCopies(t, dbPath, 6))
}

func TestSQLStore_Writer_OperationTimeout(t *testing.T) {
	core, logs := observer.New(zap.WarnLevel)
	// The waits after release() are operations too, bounded by the same timeout: ten times it for
	// a busy writer leaves it time to run the operation it held and the wait, on a busy machine.
	timeout := 50 * time.Millisecond
	s, dbPath, _, _ := newWriterTestStore(t, map[string]any{
		OPTION_LOGGER:            zap.New(core),
		OPTION_OPERATION_TIMEOUT: timeout,
	})
	defer s.Close()

	// the writer is busy longer than the timeout, not waiting for a lock: the wait goes on
	release := blockWriter(t, s)
	time.AfterFunc(3*timeout, release)
	require.NoError(t, s.ExecuteQuery(context.Background(), "UPDATE lendable SET copies=5 WHERE lendableID=6", nil))
	require.Equal(t, 0, logs.FilterMessage("timeout").Len())
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 5, countCopies(t, dbPath, 6))

	// the writer is busy longer than ten times the timeout : the wait fails, the write is executed
	// anyway, and the next flush reports the timeout
	release = blockWriter(t, s)
	require.ErrorIs(t, s.ExecuteQuery(context.Background(), "UPDATE lendable SET copies=6 WHERE lendableID=6", nil), ErrStoreOperationTimeout)
	require.Equal(t, 1, logs.FilterMessage("timeout").Len())
	release()
	require.ErrorIs(t, s.WaitOperations(context.Background(), nil), ErrStoreOperationTimeout)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 6, countCopies(t, dbPath, 6))

	// a read timing out is not executed
	release = blockWriter(t, s)
	read := false
	require.ErrorIs(t, s.ExecuteQuery(context.Background(), "SELECT copies FROM lendable WHERE lendableID=6", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			read = true
			return nil
		},
	}), ErrStoreOperationTimeout)
	require.Equal(t, 2, logs.FilterMessage("timeout").Len())
	release()
	require.ErrorIs(t, s.WaitOperations(context.Background(), nil), ErrStoreOperationTimeout)
	require.False(t, read)

	// a context done before the timeout stops the wait
	release = blockWriter(t, s)
	defer release()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	require.ErrorIs(t, s.ExecuteQuery(ctx, "UPDATE lendable SET copies=7 WHERE lendableID=6", nil), context.DeadlineExceeded)
	require.Equal(t, 2, logs.FilterMessage("timeout").Len())
}

// a reader holds a store list while it waits for the writer, and the writer needs the list
// to encode its owner : the reader times out and releases the list
func TestSQLStore_Writer_OperationTimeout_ReaderHoldingList(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	booksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, booksFeature)

	dbPath := filepath.Join(t.TempDir(), "library.sqlite")
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, map[string]any{OPTION_OPERATION_TIMEOUT: 100 * time.Millisecond})
	require.NoError(t, err)
	defer s.Close()

	// a new library : the writer encodes it, locking its books list
	library := ecore.NewEStoreEObjectImpl(false)
	library.SetEClass(libraryClass)
	library.SetEStore(s)
	books := library.EGet(booksFeature).(*ecore.EStoreList)

	release := blockWriter(t, s)
	s.AddRoot(library)

	// a reader holds the books list while it waits for the writer, the library being dirty
	read := make(chan struct{})
	go func() {
		defer close(read)
		books.ToArray()
	}()
	time.Sleep(20 * time.Millisecond)
	release()

	select {
	case <-read:
	case <-time.After(5 * time.Second):
		require.Fail(t, "the reader holding the list and the writer encoding its owner wait for each other")
	}
	require.NoError(t, s.Flush(context.Background()))
	require.Len(t, s.GetRoots(), 1)
}

func TestSQLStore_Writer_ReadDirtyValueOrdered(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	libraryBooks := libraryClass.GetEStructuralFeatureFromName("books")
	writerClass, _ := ePackage.GetEClassifier("Writer").(ecore.EClass)
	require.NotNil(t, writerClass)
	writerBooks := writerClass.GetEStructuralFeatureFromName("books")
	bookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, bookClass)

	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()
	library := newLendable(t, libraryClass, 2)
	writer := newLendable(t, writerClass, 3)
	book6 := newLendable(t, bookClass, 6)
	book7 := newLendable(t, bookClass, 7)

	// a pending write with book6 as value : book6 is dirty
	release := blockWriter(t, s)
	s.Add(writer, writerBooks, 2, book6)
	require.False(t, s.canReadConcurrently(newOperation("Contains", operationRead, library, libraryBooks, -1, book6, nil)))
	require.True(t, s.canReadConcurrently(newOperation("Contains", operationRead, library, libraryBooks, -1, book7, nil)))

	// a read of a clean object with the dirty value waits for the writer
	got := make(chan bool, 1)
	go func() { got <- s.Contains(library, libraryBooks, book6) }()
	select {
	case <-got:
		require.Fail(t, "the read of a dirty value was executed before the pending write")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case v := <-got:
		require.True(t, v)
	case <-time.After(5 * time.Second):
		require.Fail(t, "the read was not executed")
	}
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 2, s.IndexOf(writer, writerBooks, book6))
}

func TestSQLStore_Writer_MemoryDatabase_ReadsByWriter(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, map[string]any{OPTION_IN_MEMORY_DATABASE: true})
	defer s.Close()
	clean := newLendable(t, eClass, 7)

	// tables are locked in a memory database : even the read of a clean object waits for the writer
	release := blockWriter(t, s)
	got := make(chan any, 1)
	go func() { got <- s.Get(clean, eFeature, -1) }()
	select {
	case <-got:
		require.Fail(t, "the read was executed on a pool connection")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case v := <-got:
		require.Equal(t, 3, v)
	case <-time.After(5 * time.Second):
		require.Fail(t, "the read was not executed")
	}
}

// libraryModel holds the classes and features of library.complex.ecore used by the tests
type libraryModel struct {
	ePackage        ecore.EPackage
	libraryClass    ecore.EClass
	libraryBooks    ecore.EStructuralFeature
	writerClass     ecore.EClass
	writerBooks     ecore.EStructuralFeature
	bookClass       ecore.EClass
	bookCategory    ecore.EStructuralFeature
	lendableClass   ecore.EClass
	copies          ecore.EStructuralFeature
	itemClass       ecore.EClass
	publicationDate ecore.EStructuralFeature
}

func newLibraryModel(t *testing.T) *libraryModel {
	m := &libraryModel{}
	m.ePackage = loadPackage("library.complex.ecore")
	require.NotNil(t, m.ePackage)
	m.libraryClass, _ = m.ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, m.libraryClass)
	m.libraryBooks = m.libraryClass.GetEStructuralFeatureFromName("books")
	m.writerClass, _ = m.ePackage.GetEClassifier("Writer").(ecore.EClass)
	require.NotNil(t, m.writerClass)
	m.writerBooks = m.writerClass.GetEStructuralFeatureFromName("books")
	m.bookClass, _ = m.ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, m.bookClass)
	m.bookCategory = m.bookClass.GetEStructuralFeatureFromName("category")
	m.lendableClass, _ = m.ePackage.GetEClassifier("Lendable").(ecore.EClass)
	require.NotNil(t, m.lendableClass)
	m.copies = m.lendableClass.GetEStructuralFeatureFromName("copies")
	m.itemClass, _ = m.ePackage.GetEClassifier("Item").(ecore.EClass)
	require.NotNil(t, m.itemClass)
	m.publicationDate = m.itemClass.GetEStructuralFeatureFromName("publicationDate")
	require.NotNil(t, m.libraryBooks)
	require.NotNil(t, m.writerBooks)
	require.NotNil(t, m.bookCategory)
	require.NotNil(t, m.copies)
	require.NotNil(t, m.publicationDate)
	return m
}

// containerOf reads the container columns of an object, from any goroutine
func containerOf(s *Store, objectID int64) (container any, feature any, err error) {
	err = s.ExecuteQuery(context.Background(), `SELECT containerID,containerFeatureID FROM ".objects" WHERE objectID=?`, &sqlitex.ExecOptions{
		Args: []any{objectID},
		ResultFunc: func(stmt *sqlite.Stmt) error {
			container = decodeAny(stmt, 0)
			feature = decodeAny(stmt, 1)
			return nil
		}})
	return
}

func TestSQLStore_Writer_SetContainer(t *testing.T) {
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()
	library := newLendable(t, m.libraryClass, 2)
	book := newLendable(t, m.bookClass, 6)
	branches := m.libraryClass.GetEStructuralFeatureFromName("branches")
	branchesID := int64(m.libraryClass.GetFeatureID(branches))

	// a container and its feature
	s.SetContainer(book, library, branches)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	container, feature, err := containerOf(s, 6)
	require.NoError(t, err)
	require.Equal(t, int64(2), container)
	require.Equal(t, branchesID, feature)

	// no container
	s.SetContainer(book, nil, nil)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	container, feature, err = containerOf(s, 6)
	require.NoError(t, err)
	require.Nil(t, container)
	require.Nil(t, feature)
	c, f := s.GetContainer(book)
	require.Nil(t, c)
	require.Nil(t, f)

	// from an operation being executed : executed at once, on the writer connection
	type result struct {
		container, feature any
		err                error
	}
	got := make(chan result, 1)
	<-onWriter(t, s, func() {
		s.SetContainer(book, library, m.libraryBooks)
		container, feature, err := containerOf(s, 6)
		got <- result{container, feature, err}
	})
	r := <-got
	require.NoError(t, r.err)
	require.Equal(t, int64(2), r.container)
	require.Equal(t, int64(m.libraryClass.GetFeatureID(m.libraryBooks)), r.feature)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
}

func TestSQLStore_Writer_LookupObjectReferences(t *testing.T) {
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()
	writer := newLendable(t, m.writerClass, 3)

	// an object outside of the store is looked up by its uri
	proxy := func(uri string) ecore.EObject {
		o := ecore.NewDynamicEObjectImpl()
		o.SetEClass(m.bookClass)
		o.ESetProxyURI(ecore.NewURI(uri))
		return o
	}
	book1 := proxy("#//@library/@books.1")
	require.True(t, s.Contains(writer, m.writerBooks, book1))
	require.Equal(t, 1, s.IndexOf(writer, m.writerBooks, book1))
	require.Equal(t, 1, s.LastIndexOf(writer, m.writerBooks, book1))
	unknown := proxy("#//@library/@books.5")
	require.False(t, s.Contains(writer, m.writerBooks, unknown))
	require.Equal(t, -1, s.IndexOf(writer, m.writerBooks, unknown))

	// an object of the store by its id
	book6 := newLendable(t, m.bookClass, 6)
	require.False(t, s.Contains(writer, m.writerBooks, book6))
	s.Add(writer, m.writerBooks, 2, book6)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.True(t, s.Contains(writer, m.writerBooks, book6))
	require.Equal(t, 2, s.IndexOf(writer, m.writerBooks, book6))
}

func TestSQLStore_Writer_LookupData(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, newSQLMockEPackageRegistry(t), nil)
	require.NoError(t, err)
	defer s.Close()
	book := newLendable(t, eClass, 4)

	require.True(t, s.Contains(book, eFeature, "c22"))
	require.Equal(t, 1, s.IndexOf(book, eFeature, "c22"))
	require.Equal(t, 1, s.LastIndexOf(book, eFeature, "c22"))
	require.False(t, s.Contains(book, eFeature, "c99"))
	require.Equal(t, -1, s.IndexOf(book, eFeature, "c99"))
	require.False(t, s.Contains(book, eFeature, nil))
}

func TestSQLStore_Writer_LookupEnumAndDate(t *testing.T) {
	// Contains and IndexOf are for many features : the enum and date encodings of a
	// lookup are tested directly
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()
	book := newLendable(t, m.bookClass, 6)

	categorySchema, err := s.getFeatureSchema(book, m.bookCategory)
	require.NoError(t, err)
	// a literal of the database : looked up in the database, then known
	for range 2 {
		encoded, isEncoded, err := s.encodeLookupValue(categorySchema, 2) // Biography
		require.NoError(t, err)
		require.True(t, isEncoded)
		require.Equal(t, int64(1), encoded)
	}
	// a literal never written is not in the database
	encoded, isEncoded, err := s.encodeLookupValue(categorySchema, 0) // Mystery
	require.NoError(t, err)
	require.False(t, isEncoded)
	require.Nil(t, encoded)

	dateSchema, err := s.getFeatureSchema(book, m.publicationDate)
	require.NoError(t, err)
	date := time.Date(2015, time.September, 6, 4, 24, 46, 0, time.UTC)
	encoded, isEncoded, err = s.encodeLookupValue(dateSchema, &date)
	require.NoError(t, err)
	require.True(t, isEncoded)
	require.Equal(t, "2015-09-06T04:24:46Z", encoded)
}

func TestSQLStore_Writer_UnRegister(t *testing.T) {
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()
	book := newLendable(t, m.bookClass, 6)
	isRegistered := func() bool {
		_, registered := s.sqlIDManager.GetObjectID(book)
		return registered
	}

	// without its contents
	require.Equal(t, 4, s.Get(book, m.copies, -1))
	require.True(t, isRegistered())
	_, err := s.UnRegister(book, false).Await(context.Background())
	require.NoError(t, err)
	require.False(t, isRegistered())

	// from an operation being executed : at once
	require.Equal(t, 4, s.Get(book, m.copies, -1))
	require.True(t, isRegistered())
	type result struct {
		err        error
		registered bool
	}
	got := make(chan result, 1)
	<-onWriter(t, s, func() {
		_, err := s.UnRegister(book, false).Await(context.Background())
		got <- result{err, isRegistered()}
	})
	r := <-got
	require.NoError(t, r.err)
	require.False(t, r.registered)
}

func TestSQLStore_Writer_AllInterrupted(t *testing.T) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	eFeature := eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, eFeature)

	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, newSQLMockEPackageRegistry(t), nil)
	require.NoError(t, err)
	defer s.Close()
	book := newLendable(t, eClass, 4)

	first := func() any {
		for v := range s.All(book, eFeature) {
			return v
		}
		return nil
	}

	// on a pool connection
	require.Equal(t, "c21", first())
	require.Equal(t, []any{"c21", "c22", "c23"}, s.ToArray(book, eFeature))

	// by the writer : the object is dirty
	release := blockWriter(t, s)
	s.Add(book, eFeature, 3, "c24")
	got := make(chan any, 1)
	go func() { got <- first() }()
	release()
	require.Equal(t, "c21", <-got)
	// the writer connection is usable : the next writes are committed
	s.Add(book, eFeature, 4, "c25")
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, []any{"c21", "c22", "c23", "c24", "c25"}, s.ToArray(book, eFeature))
}

func TestSQLStore_Writer_MissingTables(t *testing.T) {
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()
	library := newLendable(t, m.libraryClass, 2)
	book6 := newLendable(t, m.bookClass, 6)

	for _, table := range []string{"lendable", "library_books", `".contents"`} {
		require.NoError(t, s.ExecuteQuery(context.Background(), "DROP TABLE "+table, nil))
	}
	require.NoError(t, s.WaitOperations(context.Background(), nil))

	// the reads return zero values
	require.Nil(t, s.Get(book6, m.copies, -1))
	require.False(t, s.IsSet(book6, m.copies))
	require.Equal(t, 0, s.Size(library, m.libraryBooks))
	require.True(t, s.IsEmpty(library, m.libraryBooks))
	require.False(t, s.Contains(library, m.libraryBooks, book6))
	require.Equal(t, -1, s.IndexOf(library, m.libraryBooks, book6))
	require.Empty(t, s.ToArray(library, m.libraryBooks))
	require.Empty(t, s.GetRoots())

	// the writes reading a missing table fail, the errors are reported by the next wait
	s.Set(book6, m.copies, -1, 9, false)
	require.ErrorContains(t, s.WaitOperations(context.Background(), nil), "no such table: lendable")
	s.RemoveRoot(library)
	require.ErrorContains(t, s.WaitOperations(context.Background(), nil), "no such table: .contents")
}

func TestSQLStore_Writer_MissingObjectsTable(t *testing.T) {
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	defer s.Close()

	require.NoError(t, s.ExecuteQuery(context.Background(), `DROP TABLE ".objects"`, nil))
	require.NoError(t, s.WaitOperations(context.Background(), nil))

	// objects unknown to the store can not be looked up : the reads return zero values
	library := newLendable(t, m.libraryClass, 2)
	book := newLendable(t, m.bookClass, 6)
	require.Nil(t, s.Get(book, m.copies, -1))
	require.False(t, s.IsSet(book, m.copies))
	require.Equal(t, 0, s.Size(library, m.libraryBooks))
	require.False(t, s.Contains(library, m.libraryBooks, book))
	require.Equal(t, -1, s.IndexOf(library, m.libraryBooks, book))
	require.Equal(t, -1, s.LastIndexOf(library, m.libraryBooks, book))
	require.Empty(t, s.ToArray(library, m.libraryBooks))
	c, f := s.GetContainer(book)
	require.Nil(t, c)
	require.Nil(t, f)

	// and the writes fail
	s.RemoveRoot(library)
	require.Error(t, s.WaitOperations(context.Background(), nil))
}

func TestSQLStore_IndexResult(t *testing.T) {
	require.Equal(t, 2, indexResult(2, nil))
	require.Equal(t, -1, indexResult(-1, nil))
	// an error, or no index : not found
	require.Equal(t, -1, indexResult(nil, errors.New("error")))
	require.Equal(t, -1, indexResult(0, errors.New("error")))
	require.Equal(t, -1, indexResult(nil, nil))
}

func TestSQLStore_Writer_PromisesAfterClose(t *testing.T) {
	m := newLibraryModel(t)
	s, _, _, _ := newWriterTestStore(t, nil)
	book := newLendable(t, m.bookClass, 6)
	require.NoError(t, s.Close())

	// the promises of a closed store are rejected, they don't block
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := s.UnRegister(book, false).Await(ctx)
	require.ErrorContains(t, err, "closed")
	_, err = s.Serialize(context.Background()).Await(ctx)
	require.ErrorContains(t, err, "closed")
}

// inheritanceModel is a model with multiple inheritance : Derived extends Named and Parent,
// so the id of the inherited children feature is 0 in Parent and 1 in Derived
type inheritanceModel struct {
	ePackage     ecore.EPackage
	namedClass   ecore.EClass
	name         ecore.EAttribute
	parentClass  ecore.EClass
	children     ecore.EReference
	derivedClass ecore.EClass
	childClass   ecore.EClass
}

func newInheritanceModel() *inheritanceModel {
	m := &inheritanceModel{}
	f := ecore.GetFactory()
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("inheritance")
	m.ePackage.SetNsPrefix("inheritance")
	m.ePackage.SetNsURI("http:///inheritance.ecore")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())

	m.childClass = f.CreateEClass()
	m.childClass.SetName("Child")

	m.namedClass = f.CreateEClass()
	m.namedClass.SetName("Named")
	m.name = f.CreateEAttribute()
	m.name.SetName("name")
	m.name.SetEType(ecore.GetPackage().GetEString())
	m.namedClass.GetEStructuralFeatures().Add(m.name)

	m.parentClass = f.CreateEClass()
	m.parentClass.SetName("Parent")
	m.children = f.CreateEReference()
	m.children.SetName("children")
	m.children.SetEType(m.childClass)
	m.children.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
	m.children.SetContainment(true)
	m.parentClass.GetEStructuralFeatures().Add(m.children)

	m.derivedClass = f.CreateEClass()
	m.derivedClass.SetName("Derived")
	m.derivedClass.GetESuperTypes().AddAll(ecore.NewImmutableEList([]any{m.namedClass, m.parentClass}))

	m.ePackage.GetEClassifiers().AddAll(ecore.NewImmutableEList([]any{m.childClass, m.namedClass, m.parentClass, m.derivedClass}))
	return m
}

func TestSQLStore_InheritedFeatures(t *testing.T) {
	m := newLibraryModel(t)
	s, dbPath, _, _ := newWriterTestStore(t, nil)
	defer s.Close()

	// copies and borrowers are declared by Lendable, publicationDate by Item
	book := newLendable(t, m.bookClass, 6)
	borrowers := m.lendableClass.GetEStructuralFeatureFromName("borrowers")
	require.Equal(t, 4, s.Get(book, m.copies, -1))
	require.True(t, s.IsSet(book, m.copies))
	require.Equal(t, 0, s.Size(book, borrowers))
	require.True(t, s.IsEmpty(book, borrowers))
	date, isDate := s.Get(book, m.publicationDate, -1).(*time.Time)
	require.True(t, isDate)
	require.Equal(t, time.Date(2015, time.September, 6, 4, 24, 46, 0, time.UTC), date.UTC())

	// written in the table of the declaring class
	s.Set(book, m.copies, -1, 9, false)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, 9, countCopies(t, dbPath, 6))
	require.Equal(t, 9, s.Get(book, m.copies, -1))

	// a feature neither declared nor inherited is unknown
	require.Nil(t, s.Get(book, m.libraryBooks, -1))
}

func TestSQLStore_InheritedContainmentFeatureID(t *testing.T) {
	m := newInheritanceModel()
	require.Equal(t, 0, m.parentClass.GetFeatureID(m.children))
	require.Equal(t, 1, m.derivedClass.GetFeatureID(m.children))

	dbPath := filepath.Join(t.TempDir(), "inheritance.sqlite")
	packageRegistry := newSQLMockEPackageRegistry(t)
	packageRegistry.EXPECT().GetPackage(m.ePackage.GetNsURI()).Return(m.ePackage).Maybe()
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, packageRegistry, nil)
	require.NoError(t, err)
	defer s.Close()

	eFactory := m.ePackage.GetEFactoryInstance()
	derived := eFactory.Create(m.derivedClass)
	derived.ESet(m.name, "derived")
	child := eFactory.Create(m.childClass)
	derived.EGet(m.children).(ecore.EList).Add(child)
	s.AddRoot(derived)
	require.NoError(t, s.WaitOperations(context.Background(), nil))

	// the child is contained by the feature 1 of Derived, not by its feature 0 (name)
	derivedID, isDerivedID := s.sqlIDManager.GetObjectID(derived)
	require.True(t, isDerivedID)
	childID, isChildID := s.sqlIDManager.GetObjectID(child)
	require.True(t, isChildID)
	containerID, featureID, err := containerOf(s, childID)
	require.NoError(t, err)
	require.Equal(t, derivedID, containerID)
	require.Equal(t, int64(1), featureID)
	container, feature := s.GetContainer(child)
	require.Equal(t, derived, container)
	require.Equal(t, m.children, feature)

	// the inherited features are read and written through the derived object
	require.Equal(t, "derived", s.Get(derived, m.name, -1))
	require.Equal(t, 1, s.Size(derived, m.children))
	s.Set(derived, m.name, -1, "renamed", false)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, "renamed", s.Get(derived, m.name, -1))
}

// newRegistryStore creates a store on a copy of testdata/library.store.sqlite with a registry
// of the library package : the objects of the database can be decoded
func newRegistryStore(t *testing.T, m *libraryModel) (*Store, string) {
	dbPath := filepath.Join(t.TempDir(), "library.store.sqlite")
	require.NoError(t, copyFile("testdata/library.store.sqlite", dbPath))
	registry := ecore.NewEPackageRegistryImpl()
	registry.RegisterPackage(m.ePackage)
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, registry, nil)
	require.NoError(t, err)
	return s, dbPath
}

func newDataListStore(t *testing.T) (s *Store, book *MockObject, contents ecore.EStructuralFeature) {
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)
	eClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eClass)
	contents = eClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, contents)
	dbPath := filepath.Join(t.TempDir(), "library.datalist.sqlite")
	require.NoError(t, copyFile("testdata/library.datalist.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, newSQLMockEPackageRegistry(t), nil)
	require.NoError(t, err)
	book = newLendable(t, eClass, 4)
	return
}

func TestSQLStore_Writer_FlushReportsCommitError(t *testing.T) {
	s, dbPath, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)
	_, err := s.execute(newOperation("foreign keys", operationWrite, nil, nil, -1, nil, func() (any, error) {
		return nil, sqlitex.ExecuteTransient(s.writerConn, "PRAGMA foreign_keys=ON;", nil)
	}, withFlush(), withWait()))
	require.NoError(t, err)
	require.NoError(t, s.ExecuteQuery(context.Background(), "CREATE TABLE parent (id INTEGER PRIMARY KEY)", nil))
	require.NoError(t, s.ExecuteQuery(context.Background(), "CREATE TABLE child (parentID INTEGER REFERENCES parent(id) DEFERRABLE INITIALLY DEFERRED)", nil))
	require.NoError(t, s.WaitOperations(context.Background(), nil))

	// a write, a deferred violation, and a flush queued before the commit : the flush
	// commits first and reports the error of the commit
	release := blockWriter(t, s)
	s.Set(lendable, eFeature, -1, 9, false)
	go func() { _ = s.ExecuteQuery(context.Background(), "INSERT INTO child VALUES (42)", nil) }()
	require.Eventually(t, func() bool { return queueLen(s) == 2 }, time.Second, time.Millisecond)
	flushErr := make(chan error, 1)
	go func() { flushErr <- s.WaitOperations(context.Background(), nil) }()
	require.Eventually(t, func() bool { return queueLen(s) == 3 }, time.Second, time.Millisecond)
	release()
	require.ErrorContains(t, <-flushErr, "FOREIGN KEY")
	require.ErrorIs(t, s.WaitOperations(context.Background(), nil), ErrStoreFailed)
	require.Equal(t, 4, countCopies(t, dbPath, 6))
}

func TestSQLStore_AddAll_Order(t *testing.T) {
	s, book, contents := newDataListStore(t)
	defer s.Close()
	wait := func() { require.NoError(t, s.WaitOperations(context.Background(), nil)) }

	// between two elements, before the first, after the last
	s.AddAll(book, contents, 1, ecore.NewImmutableEList([]any{"x", "y"}))
	wait()
	require.Equal(t, []any{"c21", "x", "y", "c22", "c23"}, s.ToArray(book, contents))
	s.AddAll(book, contents, 1, ecore.NewImmutableEList([]any{"p", "q", "r"}))
	wait()
	require.Equal(t, []any{"c21", "p", "q", "r", "x", "y", "c22", "c23"}, s.ToArray(book, contents))
	s.AddAll(book, contents, 0, ecore.NewImmutableEList([]any{"a", "b", "c"}))
	wait()
	require.Equal(t, []any{"a", "b", "c", "c21", "p", "q", "r", "x", "y", "c22", "c23"}, s.ToArray(book, contents))
	s.AddAll(book, contents, 11, ecore.NewImmutableEList([]any{"z1", "z2"}))
	wait()
	require.Equal(t, []any{"a", "b", "c", "c21", "p", "q", "r", "x", "y", "c22", "c23", "z1", "z2"}, s.ToArray(book, contents))
	s.AddAll(book, contents, 0, ecore.NewImmutableEList([]any{"first"}))
	wait()
	require.Equal(t, "first", s.Get(book, contents, 0))
	require.Equal(t, "a", s.Get(book, contents, 1))

	// out of bounds
	s.AddAll(book, contents, 20, ecore.NewImmutableEList([]any{"out"}))
	require.ErrorContains(t, s.WaitOperations(context.Background(), nil), "not in list bounds")

	// repeated inserts at the same place keep the order : beyond the precision of the float idx
	// (about 50 halvings), the list is renumbered
	const n = 100
	for i := range n {
		s.Add(book, contents, 2, fmt.Sprintf("i%d", i))
	}
	wait()
	values := s.ToArray(book, contents)
	require.Equal(t, "first", values[0])
	require.Equal(t, "a", values[1])
	for i := range n {
		require.Equal(t, fmt.Sprintf("i%d", n-1-i), values[2+i])
	}
	require.Equal(t, "b", values[n+2])
}

func TestSQLStore_Add_NotAList(t *testing.T) {
	s, _, eClass, eFeature := newWriterTestStore(t, nil)
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// a list operation on a single valued feature is an error, not a panic holding a lock
	s.Add(lendable, eFeature, 0, 1)
	require.ErrorContains(t, s.WaitOperations(context.Background(), nil), "is not a list")
	s.Clear(lendable, eFeature)
	require.ErrorContains(t, s.WaitOperations(context.Background(), nil), "is not a list")
	require.Equal(t, 0, s.Size(lendable, eFeature))
	require.True(t, s.IsEmpty(lendable, eFeature))
	require.Equal(t, 4, s.Get(lendable, eFeature, -1))
}

func TestSQLStore_IsSet_Default(t *testing.T) {
	m := newLibraryModel(t)
	s, _ := newRegistryStore(t, m)
	defer s.Close()
	book := newLendable(t, m.bookClass, 6)
	pages := m.bookClass.GetEStructuralFeatureFromName("pages")
	wait := func() { require.NoError(t, s.WaitOperations(context.Background(), nil)) }

	// a numeric feature holding its default is not set
	require.True(t, s.IsSet(book, m.copies))
	s.Set(book, m.copies, -1, 0, false)
	wait()
	require.False(t, s.IsSet(book, m.copies))
	require.True(t, s.IsSet(book, pages))
	s.Set(book, pages, -1, 100, false)
	wait()
	require.False(t, s.IsSet(book, pages))
	s.Set(book, pages, -1, 101, false)
	wait()
	require.True(t, s.IsSet(book, pages))

	// an enum holding its default is not set
	require.True(t, s.IsSet(book, m.bookCategory))
	s.UnSet(book, m.bookCategory)
	wait()
	require.False(t, s.IsSet(book, m.bookCategory))

	// an object
	library := newLendable(t, m.libraryClass, 2)
	ownerPdg := m.libraryClass.GetEStructuralFeatureFromName("ownerPdg")
	require.False(t, s.IsSet(library, ownerPdg))
}

func TestSQLStore_UnSet_Enum(t *testing.T) {
	m := newLibraryModel(t)
	s, _ := newRegistryStore(t, m)
	defer s.Close()
	book := newLendable(t, m.bookClass, 6)
	require.Equal(t, 2, s.Get(book, m.bookCategory, -1)) // Biography

	// the default literal is encoded : it is read back
	s.UnSet(book, m.bookCategory)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Equal(t, m.bookCategory.GetDefaultValue(), s.Get(book, m.bookCategory, -1))
	require.Equal(t, 0, s.Get(book, m.bookCategory, -1)) // Mystery

	// the date too
	s.UnSet(book, m.publicationDate)
	require.NoError(t, s.WaitOperations(context.Background(), nil))
	require.Nil(t, s.Get(book, m.publicationDate, -1))
}

func TestSQLStore_Writer_NestedReadKeepsBinding(t *testing.T) {
	m := newLibraryModel(t)
	s, _ := newRegistryStore(t, m)
	defer s.Close()
	library := newLendable(t, m.libraryClass, 2)
	book7 := newLendable(t, m.bookClass, 7)

	// a read on a pool connection from a read on a pool connection : the connection of
	// the outer read is bound again once the inner read is done
	books := 0
	for range s.All(library, m.libraryBooks) {
		require.NotNil(t, s.boundConn())
		require.Equal(t, 3, s.Get(book7, m.copies, -1))
		require.NotNil(t, s.boundConn())
		books++
	}
	require.Equal(t, 2, books)
	require.Nil(t, s.boundConn())
}

func TestSQLStore_DecodeObject_Concurrent(t *testing.T) {
	m := newLibraryModel(t)
	s, _ := newRegistryStore(t, m)
	defer s.Close()
	library := newLendable(t, m.libraryClass, 2)

	// the first book is decoded by many goroutines at once : one object
	decoded := make(chan any, 50)
	wg := sync.WaitGroup{}
	for range cap(decoded) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			decoded <- s.Get(library, m.libraryBooks, 0)
		}()
	}
	wg.Wait()
	close(decoded)
	first := <-decoded
	require.NotNil(t, first)
	for book := range decoded {
		require.Same(t, first, book)
	}
}

// a reader holds an object while it waits for the writer : the writer must never need
// the object, in particular to walk the contents it unregisters
func TestSQLStore_Writer_UnRegisterContents_ReaderHoldingObject(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	booksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, booksFeature)

	dbPath := filepath.Join(t.TempDir(), "library.complex.sqlite")
	require.NoError(t, copyFile("testdata/library.complex.sqlite", dbPath))
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()

	// a store object without cache : its features are read from the store
	library := ecore.NewEStoreEObjectImpl(false)
	library.SetEClass(libraryClass)
	library.SetEStore(s)

	// the writer is blocked, an unregistration of the library and its contents is pending
	release := blockWriter(t, s)
	unregistered := s.UnRegister(library, true)

	// a reader holds the library while it waits for the writer, the library being dirty
	read := make(chan struct{})
	go func() {
		defer close(read)
		library.EGet(booksFeature)
	}()
	time.Sleep(20 * time.Millisecond)
	release()

	// both finish
	_, err = unregistered.Await(context.Background())
	require.NoError(t, err)
	select {
	case <-read:
	case <-time.After(5 * time.Second):
		require.Fail(t, "the reader holding the object and the writer unregistering it wait for each other")
	}
}

// a reader holds an object while it waits for the writer : the writer must never need
// the object, in particular to encode it when it is the value of a pending write
func TestSQLStore_Writer_EncodeObject_ReaderHoldingObject(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	booksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, booksFeature)
	bookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, bookClass)
	titleFeature := bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, titleFeature)

	dbPath := filepath.Join(t.TempDir(), "library.sqlite")
	s, err := NewStore(dbPath, ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()

	library := ecore.NewEStoreEObjectImpl(false)
	library.SetEClass(libraryClass)
	library.SetEStore(s)

	// a new store object without cache : its features are read from the store
	book := ecore.NewEStoreEObjectImpl(false)
	book.SetEClass(bookClass)
	book.SetEStore(s)

	// the writer is blocked, an addition of the book is pending : the writer encodes the book
	release := blockWriter(t, s)
	s.Add(library, booksFeature, 0, book)

	// a reader holds the book while it waits for the writer, the book being dirty
	read := make(chan struct{})
	go func() {
		defer close(read)
		book.EGet(titleFeature)
	}()
	time.Sleep(20 * time.Millisecond)
	release()

	select {
	case <-read:
	case <-time.After(5 * time.Second):
		require.Fail(t, "the reader holding the object and the writer encoding it wait for each other")
	}
	require.NoError(t, s.Flush(context.Background()))
}

// a store object without id of its own, unregistered then added again, is encoded with its
// values: it was read through the store with its new id, whose rows did not exist yet, and
// encoded empty (audit I08)
func TestSQLStore_Writer_UnRegisteredObjectAddedAgain(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	booksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, booksFeature)
	bookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, bookClass)
	titleFeature := bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, titleFeature)

	for _, cache := range []bool{false, true} {
		ctx := context.Background()
		s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
		require.NoError(t, err)

		library := ecore.NewEStoreEObjectImpl(false)
		library.SetEClass(libraryClass)
		s.AddRoot(library)
		require.NoError(t, s.Flush(ctx))
		books := library.EGet(booksFeature).(ecore.EList)

		book := ecore.NewEStoreEObjectImpl(cache)
		book.SetEClass(bookClass)
		book.ESet(titleFeature, "T")
		books.Add(book)
		require.NoError(t, s.Flush(ctx))
		// the title is in the store only
		book.ClearCache()

		books.Remove(book)
		_, err = s.UnRegister(book, true).Await(ctx)
		require.NoError(t, err)
		require.NoError(t, s.Flush(ctx))
		assert.Equal(t, "T", book.EGet(titleFeature), "cache %v: detached with its values", cache)

		books.Add(book)
		require.NoError(t, s.Flush(ctx))
		book.ClearCache()
		assert.Equal(t, "T", book.EGet(titleFeature), "cache %v: encoded with its values", cache)
		require.NoError(t, s.Close())
	}
}

// an object whose encoding failed is not registered: it stayed registered, half written, and every
// later write skipped its encoding and updated rows that did not exist (audit I09)
func TestSQLStore_Writer_FailedEncodingNotRegistered(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()

	book := ecore.NewEStoreEObjectImpl(false)
	book.SetEClass(m.bookClass)
	book.ESet(title, "T")
	book.ESet(m.publicationDate, "not a date") // the encoder fails on it
	s.AddRoot(book)
	require.Error(t, s.Flush(ctx))
	_, registered := s.sqlIDManager.GetObjectID(book)
	assert.False(t, registered)

	date := time.Date(2015, time.September, 6, 4, 24, 46, 0, time.UTC)
	book.ESet(m.publicationDate, &date)
	s.AddRoot(book)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, "T", s.Get(book, title, -1))
	if stored, _ := s.Get(book, m.publicationDate, -1).(*time.Time); assert.NotNil(t, stored) {
		assert.True(t, date.Equal(*stored))
	}
}

// the contents encoded before the failure of their container are forgotten with it, and keep
// their values (audit I09)
func TestSQLStore_Writer_FailedEncodingForgetsContents(t *testing.T) {
	m := newLibraryModel(t)
	title := m.bookClass.GetEStructuralFeatureFromName("title")
	require.NotNil(t, title)
	ctx := context.Background()
	s, err := NewStore(filepath.Join(t.TempDir(), "library.sqlite"), ecore.NewURI(""), nil, nil, nil)
	require.NoError(t, err)
	defer s.Close()

	newBook := func(name string, date any) ecore.EObject {
		book := ecore.NewEStoreEObjectImpl(false)
		book.SetEClass(m.bookClass)
		book.ESet(title, name)
		book.ESet(m.publicationDate, date)
		return book
	}
	date := time.Date(2015, time.September, 6, 4, 24, 46, 0, time.UTC)
	library := ecore.NewEStoreEObjectImpl(false)
	library.SetEClass(m.libraryClass)
	good, bad := newBook("good", &date), newBook("bad", "not a date")
	library.EGet(m.libraryBooks).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{good, bad}))
	s.AddRoot(library)
	require.Error(t, s.Flush(ctx))
	for _, object := range []ecore.EObject{library, good, bad} {
		_, registered := s.sqlIDManager.GetObjectID(object)
		assert.False(t, registered)
	}
	assert.True(t, good.(ecore.EStoreProvider).GetEStore() == nil, "detached")
	assert.Equal(t, "good", good.EGet(title), "with its values")

	bad.ESet(m.publicationDate, &date)
	s.AddRoot(library)
	require.NoError(t, s.Flush(ctx))
	assert.Equal(t, "good", s.Get(good, title, -1))
	assert.Equal(t, "bad", s.Get(bad, title, -1))
	assert.Equal(t, 2, s.Size(library, m.libraryBooks))
	var objects int
	require.NoError(t, s.ExecuteQuery(ctx, `SELECT COUNT(*) FROM ".objects"`, &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error { objects = stmt.ColumnInt(0); return nil },
	}))
	assert.Equal(t, 3, objects, "the rows of the failed encoding are deleted")
}

// UnSet and Move without result do not wait for the writer (audit I11): their callers hold the
// lock of the object or of its list, which the writer may need
func TestSQLStore_Writer_UnSetMoveNoWait(t *testing.T) {
	s, _, book, eFeature := newDataListTestStore(t, nil)
	defer s.Close()
	expected := s.ToArray(book, eFeature)
	require.Greater(t, len(expected), 1)

	release := sync.OnceFunc(blockWriter(t, s))
	defer release() // before Close, on a failure
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		s.Move(book, eFeature, 0, len(expected)-1, false)
		s.UnSet(book, eFeature)
	}()
	select {
	case <-returned:
	case <-time.After(5 * time.Second):
		require.Fail(t, "UnSet or Move without result waits for the writer")
	}
	// Move with a result waits
	moved := make(chan any, 1)
	go func() { moved <- s.Move(book, eFeature, 0, 0, true) }()
	select {
	case <-moved:
		require.Fail(t, "Move with a result does not wait for the writer")
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case <-moved:
	case <-time.After(5 * time.Second):
		require.Fail(t, "Move with a result is not executed")
	}
	require.NoError(t, s.Flush(context.Background()))
	require.Empty(t, s.ToArray(book, eFeature))
}

func TestSQLStore_Contains_NotAList(t *testing.T) {
	core, logs := observer.New(zap.ErrorLevel)
	s, _, eClass, eFeature := newWriterTestStore(t, map[string]any{OPTION_LOGGER: zap.New(core)})
	defer s.Close()
	lendable := newLendable(t, eClass, 6)

	// a list lookup on a single valued feature is an error, not a panic
	require.False(t, s.Contains(lendable, eFeature, 4))
	require.Equal(t, -1, s.IndexOf(lendable, eFeature, 4))
	require.Equal(t, -1, s.LastIndexOf(lendable, eFeature, 4))
	require.Zero(t, logs.FilterMessage("panic").Len())
	require.Equal(t, 3, logs.FilterMessage("error").FilterField(zap.Error(errors.New("feature copies is not a list"))).Len())
}

// a store whose creation fails leaves no goroutine: the ants pool stayed (audit I12)
func TestSQLStore_FailedNewStoreLeaksNothing(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "library.store.sqlite")
	require.NoError(t, copyFile("testdata/library.store.sqlite", dbPath))
	invalidPath := filepath.Join(dir, "invalid.sqlite")
	require.NoError(t, os.WriteFile(invalidPath, bytes.Repeat([]byte("not a database"), 300), 0o600))
	for name, test := range map[string]struct {
		path    string
		options map[string]any
	}{
		"version":        {dbPath, map[string]any{OPTION_CODEC_VERSION: 2}},
		"memory version": {dbPath, map[string]any{OPTION_CODEC_VERSION: 2, OPTION_IN_MEMORY_DATABASE: true}},
		"memory invalid": {invalidPath, map[string]any{OPTION_IN_MEMORY_DATABASE: true}},
	} {
		t.Run(name, func(t *testing.T) {
			runtime.GC()
			before := runtime.NumGoroutine()
			for range 20 {
				s, err := NewStore(test.path, ecore.NewURI(""), nil, nil, test.options)
				require.Error(t, err)
				require.Nil(t, s)
			}
			assertGoroutines(t, before)
		})
	}
}

// an All executed by the writer whose caller stopped waiting does not run the body of the loop
// after the loop ended (audit I12)
func TestSQLStore_Writer_AllAbandoned(t *testing.T) {
	s, _, book, eFeature := newDataListTestStore(t, map[string]any{OPTION_OPERATION_TIMEOUT: 5 * time.Millisecond})
	defer s.Close()
	require.Greater(t, s.Size(book, eFeature), 2)

	// the object is dirty: the read is executed by the writer
	s.Add(book, eFeature, 0, "first")
	var ended atomic.Bool
	var late atomic.Int32
	for range s.All(book, eFeature) {
		if ended.Load() {
			late.Add(1)
		}
		// longer than the timeouts of the caller
		time.Sleep(200 * time.Millisecond)
	}
	ended.Store(true)
	require.ErrorIs(t, s.Flush(context.Background()), ErrStoreOperationTimeout)
	require.Zero(t, late.Load(), "the body of the loop was executed after its end")
}
