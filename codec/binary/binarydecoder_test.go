package binary

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/vmihailenco/msgpack/v5"
	"github.com/vmihailenco/msgpack/v5/msgpcode"
)

func TestBinaryDecoder_Invalid(t *testing.T) {
	// file
	f, err := os.Open("testdata/invalid.bin")
	require.Nil(t, err)

	mockErrors := ecore.NewMockEList(t)
	mockResource := ecore.NewMockEResource(t)
	mockResource.EXPECT().GetURI().Return(ecore.NewURI("testdata/invalid.bin"))
	mockResource.EXPECT().GetErrors().Return(mockErrors).Once()
	mockErrors.EXPECT().Add(mock.Anything).Return(true).Once()
	binaryDecoder := NewDecoder(mockResource, f, nil)
	binaryDecoder.DecodeResource()
}

func TestBinaryDecoder_Complex(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	//
	uri := ecore.NewURI("testdata/library.complex.bin")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file
	f, err := os.Open(uri.String())
	require.Nil(t, err)

	binaryDecoder := NewDecoder(eResource, f, nil)
	binaryDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	// retrieve document root class , library class & library name attribute
	eDocumentRootClass, _ := ePackage.GetEClassifier("DocumentRoot").(ecore.EClass)
	assert.NotNil(t, eDocumentRootClass)
	eDocumentRootLibraryFeature, _ := eDocumentRootClass.GetEStructuralFeatureFromName("library").(ecore.EReference)
	assert.NotNil(t, eDocumentRootLibraryFeature)
	eLibraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	assert.NotNil(t, eLibraryClass)
	eLibraryNameAttribute, _ := eLibraryClass.GetEStructuralFeatureFromName("name").(ecore.EAttribute)
	assert.NotNil(t, eLibraryNameAttribute)

	// check library name
	eDocumentRoot, _ := eResource.GetContents().Get(0).(ecore.EObject)
	assert.NotNil(t, eDocumentRoot)
	eLibrary, _ := eDocumentRoot.EGet(eDocumentRootLibraryFeature).(ecore.EObject)
	assert.NotNil(t, eLibrary)
	assert.Equal(t, "My Library", eLibrary.EGet(eLibraryNameAttribute))

	// book class and attributes
	eLibraryBooksRefeference, _ := eLibraryClass.GetEStructuralFeatureFromName("books").(ecore.EReference)
	assert.NotNil(t, eLibraryBooksRefeference)
	eBookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, eBookClass)
	eBookTitleAttribute, _ := eBookClass.GetEStructuralFeatureFromName("title").(ecore.EAttribute)
	require.NotNil(t, eBookTitleAttribute)
	eBookDateAttribute, _ := eBookClass.GetEStructuralFeatureFromName("publicationDate").(ecore.EAttribute)
	require.NotNil(t, eBookDateAttribute)
	eBookCategoryAttribute, _ := eBookClass.GetEStructuralFeatureFromName("category").(ecore.EAttribute)
	require.NotNil(t, eBookCategoryAttribute)
	eBookAuthorReference, _ := eBookClass.GetEStructuralFeatureFromName("author").(ecore.EReference)
	require.NotNil(t, eBookAuthorReference)

	// retrive book
	eBooks, _ := eLibrary.EGet(eLibraryBooksRefeference).(ecore.EList)
	assert.NotNil(t, eBooks)
	eBook := eBooks.Get(0).(ecore.EObject)
	require.NotNil(t, eBook)

	// check book name
	assert.Equal(t, "Title 0", eBook.EGet(eBookTitleAttribute))

	// check book date
	date, _ := eBook.EGet(eBookDateAttribute).(*time.Time)
	require.NotNil(t, date)
	assert.Equal(t, time.Date(2015, time.September, 6, 4, 24, 46, 0, time.UTC), date.UTC())

	// check book category
	category := eBook.EGet(eBookCategoryAttribute)
	assert.Equal(t, 2, category)

	// check author
	author := eBook.EGet(eBookAuthorReference).(ecore.EObject)
	require.NotNil(t, author)

	eWriterClass, _ := ePackage.GetEClassifier("Writer").(ecore.EClass)
	require.NotNil(t, eWriterClass)
	eWriterNameAttribute := eWriterClass.GetEStructuralFeatureFromName("firstName").(ecore.EAttribute)
	require.NotNil(t, eWriterNameAttribute)
	authorName := author.EGet(eWriterNameAttribute).(string)
	assert.Equal(t, "First Name 0", authorName)
}

func TestBinaryDecoder_ComplexWithID(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	//
	uri := ecore.NewURI("testdata/library.complex.id.bin")
	idManager := ecore.NewUUIDManager()
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResource.SetObjectIDManager(idManager)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file
	f, err := os.Open(uri.String())
	require.Nil(t, err)

	binaryDecoder := NewDecoder(eResource, f, nil)
	binaryDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	// retrieve document root class , library class & library name attribute
	eDocumentRootClass, _ := ePackage.GetEClassifier("DocumentRoot").(ecore.EClass)
	require.NotNil(t, eDocumentRootClass)
	eDocumentRootLibraryFeature, _ := eDocumentRootClass.GetEStructuralFeatureFromName("library").(ecore.EReference)
	require.NotNil(t, eDocumentRootLibraryFeature)

	// check ids for document root and library
	eDocumentRoot, _ := eResource.GetContents().Get(0).(ecore.EObject)
	require.NotNil(t, eDocumentRoot)
	eLibrary, _ := eDocumentRoot.EGet(eDocumentRootLibraryFeature).(ecore.EObject)
	require.NotNil(t, eLibrary)
	assert.Equal(t, uuid.MustParse("dc48710b-0e2e-419f-94fb-178c7fc1370b"), idManager.GetID(eDocumentRoot))
	assert.Equal(t, uuid.MustParse("75aa92db-b419-4259-93c4-0e542d33aa35"), idManager.GetID(eLibrary))

}

// a failed decoding leaves no id in the id manager: the ids of its objects were set while they were
// decoded, and the id manager then gave objects that are nowhere (port of soft.ts audit C13)
func TestBinaryDecoder_FailedDecodingSetsNoID(t *testing.T) {
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)
	data, err := os.ReadFile("testdata/library.complex.id.bin")
	require.NoError(t, err)

	idManager := ecore.NewUUIDManager()
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(ecore.NewURI("testdata/library.complex.id.bin"))
	eResource.SetObjectIDManager(idManager)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// the input ends before its last object: the ids of the first ones are decoded
	NewDecoder(eResource, bytes.NewReader(data[:len(data)-1]), nil).DecodeResource()
	require.False(t, eResource.GetErrors().Empty())
	assert.Nil(t, idManager.GetEObject(uuid.MustParse("dc48710b-0e2e-419f-94fb-178c7fc1370b")))
	assert.Nil(t, idManager.GetEObject(uuid.MustParse("75aa92db-b419-4259-93c4-0e542d33aa35")))
}

func TestBinaryDecoder_SimpleWithEDataTypeList(t *testing.T) {
	// load package
	ePackage := loadPackage("library.datalist.ecore")
	require.NotNil(t, ePackage)

	//
	uri := ecore.NewURI("testdata/library.datalist.bin")
	idManager := ecore.NewUUIDManager()
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResource.SetObjectIDManager(idManager)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file
	f, err := os.Open(uri.String())
	require.Nil(t, err)

	binaryDecoder := NewDecoder(eResource, f, nil)
	binaryDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	// retrieve library class & library name attribute
	libraryClass, _ := ePackage.GetEClassifier("Library").(ecore.EClass)
	require.NotNil(t, libraryClass)
	libraryBooksFeature := libraryClass.GetEStructuralFeatureFromName("books")
	require.NotNil(t, libraryBooksFeature)
	bookClass, _ := ePackage.GetEClassifier("Book").(ecore.EClass)
	require.NotNil(t, bookClass)
	bookContentsFeature := bookClass.GetEStructuralFeatureFromName("contents")
	require.NotNil(t, bookContentsFeature)

	require.Equal(t, 1, eResource.GetContents().Size())
	eLibrary, _ := eResource.GetContents().Get(0).(ecore.EObject)
	require.NotNil(t, eLibrary)

	eBooks, _ := eLibrary.EGet(libraryBooksFeature).(ecore.EList)
	require.NotNil(t, eBooks)
	require.Equal(t, 4, eBooks.Size())

	eLastBook, _ := eBooks.Get(3).(ecore.EObject)
	require.NotNil(t, eLastBook)
	eContents, _ := eLastBook.EGet(bookContentsFeature).(ecore.EList)
	require.NotNil(t, eContents)
	assert.Equal(t, 3, eContents.Size())
	assert.Equal(t, "c31", eContents.Get(0))

}

func TestBinaryDecoder_ComplexBig(t *testing.T) {
	// load package
	ePackage := loadPackage("library.complex.ecore")
	require.NotNil(t, ePackage)

	//
	uri := ecore.NewURI("testdata/library.complex.big.bin")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file
	f, err := os.Open(uri.String())
	require.Nil(t, err)

	binaryDecoder := NewDecoder(eResource, f, nil)
	binaryDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
}

func TestBinaryDecoder_Maps(t *testing.T) {
	// load package
	ePackage := loadPackage("emap.ecore")
	require.NotNil(t, ePackage)

	//
	uri := ecore.NewURI("testdata/emap.bin")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file
	f, err := os.Open(uri.String())
	require.Nil(t, err)

	binaryDecoder := NewDecoder(eResource, f, nil)
	binaryDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	eMapTestClass, _ := ePackage.GetEClassifier("EMapTest").(ecore.EClass)
	require.NotNil(t, eMapTestClass)
	eMapTestKeyToValueReference, _ := eMapTestClass.GetEStructuralFeatureFromName("keyToValue").(ecore.EReference)
	require.NotNil(t, eMapTestKeyToValueReference)
	eMapTestKeyToIntReference, _ := eMapTestClass.GetEStructuralFeatureFromName("keyToInt").(ecore.EReference)
	require.NotNil(t, eMapTestKeyToIntReference)
	eKeyTypeClass, _ := ePackage.GetEClassifier("KeyType").(ecore.EClass)
	require.NotNil(t, eKeyTypeClass)
	eKeyTypeNameAttribute, _ := eKeyTypeClass.GetEStructuralFeatureFromName("name").(ecore.EAttribute)
	require.NotNil(t, eKeyTypeNameAttribute)
	eValueTypeClass, _ := ePackage.GetEClassifier("ValueType").(ecore.EClass)
	require.NotNil(t, eValueTypeClass)
	eValueTypeNameAttribute, _ := eValueTypeClass.GetEStructuralFeatureFromName("name").(ecore.EAttribute)
	require.NotNil(t, eValueTypeNameAttribute)

	mapTest := eResource.GetContents().Get(0).(ecore.EObject)
	require.Equal(t, eMapTestClass, mapTest.EClass())
	mapKeyToValue, _ := mapTest.EGet(eMapTestKeyToValueReference).(ecore.EMap)
	require.NotNil(t, mapKeyToValue)
	assert.Equal(t, 5, mapKeyToValue.Size())
	mapKeyToInt, _ := mapTest.EGet(eMapTestKeyToIntReference).(ecore.EMap)
	require.NotNil(t, mapKeyToInt)
	assert.Equal(t, 5, mapKeyToInt.Size())
}

func TestBinaryDecoder_AllTypes(t *testing.T) {

	ePackage := loadPackage("alltypes.ecore")
	require.NotNil(t, ePackage)

	// retrive library class & library name attribute
	objectClass, _ := ePackage.GetEClassifier("Object").(ecore.EClass)
	require.NotNil(t, objectClass)

	enumType := ePackage.GetEClassifier("EnumCategory").(ecore.EEnum)
	require.NotNil(t, enumType)

	objectF32Attribute := objectClass.GetEStructuralFeatureFromName("f32")
	require.NotNil(t, objectF32Attribute)

	objectF64Attribute := objectClass.GetEStructuralFeatureFromName("f64")
	require.NotNil(t, objectF64Attribute)

	objectStringAttribute := objectClass.GetEStructuralFeatureFromName("str")
	require.NotNil(t, objectStringAttribute)

	objectI8Attribute := objectClass.GetEStructuralFeatureFromName("i8")
	require.NotNil(t, objectI8Attribute)

	objectI16Attribute := objectClass.GetEStructuralFeatureFromName("i16")
	require.NotNil(t, objectI16Attribute)

	objectI32Attribute := objectClass.GetEStructuralFeatureFromName("i32")
	require.NotNil(t, objectI32Attribute)

	objectI64Attribute := objectClass.GetEStructuralFeatureFromName("i64")
	require.NotNil(t, objectI64Attribute)

	objectIntAttribute := objectClass.GetEStructuralFeatureFromName("i")
	require.NotNil(t, objectIntAttribute)

	objectBytesAttribute := objectClass.GetEStructuralFeatureFromName("bytes")
	require.NotNil(t, objectBytesAttribute)

	objectBoolAttribute := objectClass.GetEStructuralFeatureFromName("b")
	require.NotNil(t, objectBoolAttribute)

	objectEnumAttribute := objectClass.GetEStructuralFeatureFromName("e")
	require.NotNil(t, objectEnumAttribute)

	//
	uri := ecore.NewURI("testdata/alltypes.bin")
	eResource := ecore.NewEResourceImpl()
	eResource.SetURI(uri)
	eResourceSet := ecore.NewEResourceSetImpl()
	eResourceSet.GetResources().Add(eResource)
	eResourceSet.GetPackageRegistry().RegisterPackage(ePackage)

	// file
	f, err := os.Open(uri.String())
	require.Nil(t, err)

	binaryDecoder := NewDecoder(eResource, f, nil)
	binaryDecoder.DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	eObject := eResource.GetContents().Get(0).(ecore.EObject)
	require.Equal(t, float32(3.0), eObject.EGet(objectF32Attribute))
	require.Equal(t, float64(4.0), eObject.EGet(objectF64Attribute))
	require.Equal(t, "str", eObject.EGet(objectStringAttribute))
	require.Equal(t, byte('b'), eObject.EGet(objectI8Attribute))
	require.Equal(t, int16(2), eObject.EGet(objectI16Attribute))
	require.Equal(t, int32(1), eObject.EGet(objectI32Attribute))
	require.Equal(t, int64(0), eObject.EGet(objectI64Attribute))
	require.Equal(t, int(-1), eObject.EGet(objectIntAttribute))
	require.Equal(t, []byte("bytes"), eObject.EGet(objectBytesAttribute))
	require.Equal(t, true, eObject.EGet(objectBoolAttribute))
	require.Equal(t, enumType.GetDefaultValue(), eObject.EGet(objectEnumAttribute))
}

// opaqueReader hides the Len method of its reader: the decoder does not know the input length
type opaqueReader struct {
	io.Reader
}

// header returns the signature and the version of a binary resource followed by the given ints
func header(t *testing.T, ints ...int64) []byte {
	var buffer bytes.Buffer
	e := msgpack.NewEncoder(&buffer)
	require.NoError(t, e.EncodeBytes(binarySignature))
	require.NoError(t, e.EncodeInt(int64(binaryVersion)))
	for _, i := range ints {
		require.NoError(t, e.EncodeInt(i))
	}
	return buffer.Bytes()
}

// decodeErrors decodes data in a new resource and returns its errors
func decodeErrors(r io.Reader, options map[string]any) ecore.EList {
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///bounds.bin"))
	NewDecoder(eResource, r, options).DecodeResource()
	return eResource.GetErrors()
}

// a few bytes announcing 2^31 objects are refused without allocating for them, whether the
// decoder knows the length of the input or not
func TestBinaryDecoder_HugeSize(t *testing.T) {
	data := header(t, 1<<31)
	for name, r := range map[string]func() io.Reader{
		"known length":   func() io.Reader { return bytes.NewReader(data) },
		"unknown length": func() io.Reader { return opaqueReader{bytes.NewReader(data)} },
	} {
		t.Run(name, func(t *testing.T) {
			var errors ecore.EList
			assertSmallAllocation(t, func() { errors = decodeErrors(r(), nil) })
			require.False(t, errors.Empty())
		})
	}
}

// assertSmallAllocation checks that f allocates less than 1 MiB
func assertSmallAllocation(t *testing.T, f func()) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(1<<20))
}

func TestBinaryDecoder_NegativeSize(t *testing.T) {
	errors := decodeErrors(bytes.NewReader(header(t, -5)), nil)
	require.False(t, errors.Empty())
	assert.Contains(t, errors.Get(0).(ecore.EDiagnostic).GetMessage(), "invalid size -5")
}

// an object id is a scalar or an extension: an array, which msgpack allocates from its announced
// length, is refused before it is read
func TestBinaryDecoder_ObjectIDArray(t *testing.T) {
	data := []byte{msgpcode.Array32, 0x7f, 0xff, 0xff, 0xff}
	d := NewDecoder(ecore.NewEResourceImpl(), opaqueReader{bytes.NewReader(data)}, nil)
	var err error
	assertSmallAllocation(t, func() { _, err = d.decodeInterface() })
	require.Error(t, err)
}

// the uuid and ulid extensions have 16 bytes: a larger announced length is refused before
// allocating it
func TestBinaryDecoder_ExtensionLength(t *testing.T) {
	for _, extID := range []int8{ulidExtID, uuidExtID} {
		data := []byte{msgpcode.Ext32, 0xff, 0xff, 0xff, 0xf0, byte(extID)}
		var err error
		assertSmallAllocation(t, func() {
			_, err = msgpack.NewDecoder(opaqueReader{bytes.NewReader(data)}).DecodeInterface()
		})
		require.Error(t, err)
	}
}

// a byte array announcing 2 or 4 GiB is refused, or read as far as the input goes, without
// allocating its announced length: in the signature, the first bytes of every input
func TestBinaryDecoder_HugeSignature(t *testing.T) {
	for name, data := range map[string][]byte{
		"bin32": {msgpcode.Bin32, 0x7f, 0xff, 0xff, 0xff},
		"str32": {msgpcode.Str32, 0xff, 0xff, 0xff, 0xff},
	} {
		for kind, r := range map[string]func() io.Reader{
			"known length":   func() io.Reader { return bytes.NewReader(data) },
			"unknown length": func() io.Reader { return opaqueReader{bytes.NewReader(data)} },
		} {
			t.Run(name+" "+kind, func(t *testing.T) {
				var errors ecore.EList
				assertSmallAllocation(t, func() { errors = decodeErrors(r(), nil) })
				require.False(t, errors.Empty())
				assert.Contains(t, errors.Get(0).(ecore.EDiagnostic).GetMessage(), "invalid signature")
			})
		}
	}
}

// the same for a byte array read by decodeBytes (a byte array feature) and for an object id of
// type bin
func TestBinaryDecoder_HugeBytes(t *testing.T) {
	data := []byte{msgpcode.Bin32, 0x7f, 0xff, 0xff, 0xff, 1, 2, 3}
	for kind, r := range map[string]func() io.Reader{
		"known length":   func() io.Reader { return bytes.NewReader(data) },
		"unknown length": func() io.Reader { return opaqueReader{bytes.NewReader(data)} },
	} {
		t.Run("bytes "+kind, func(t *testing.T) {
			d := NewDecoder(ecore.NewEResourceImpl(), r(), nil)
			var err error
			assertSmallAllocation(t, func() { _, err = d.decodeBytes() })
			require.Error(t, err)
		})
		t.Run("object id "+kind, func(t *testing.T) {
			d := NewDecoder(ecore.NewEResourceImpl(), r(), nil)
			var err error
			assertSmallAllocation(t, func() { _, err = d.decodeInterface() })
			require.Error(t, err)
		})
	}
}

// byte arrays longer than the step of readBytes, nil and empty ones are read back whole, whether
// the decoder knows the length of the input or not
func TestBinaryDecoder_Bytes(t *testing.T) {
	long := make([]byte, 3*maxBytesPreallocation+5)
	for i := range long {
		long[i] = byte(i)
	}
	for name, value := range map[string][]byte{"long": long, "empty": {}, "nil": nil} {
		var buffer bytes.Buffer
		require.NoError(t, msgpack.NewEncoder(&buffer).EncodeBytes(value))
		data := buffer.Bytes()
		for kind, r := range map[string]func() io.Reader{
			"known length":   func() io.Reader { return bytes.NewReader(data) },
			"unknown length": func() io.Reader { return opaqueReader{bytes.NewReader(data)} },
		} {
			t.Run(name+" "+kind, func(t *testing.T) {
				d := NewDecoder(ecore.NewEResourceImpl(), r(), nil)
				b, err := d.decodeBytes()
				require.NoError(t, err)
				assert.Equal(t, value, b)
			})
		}
	}
}

// an object id of type bin is still read as bytes
func TestBinaryDecoder_ObjectIDBytes(t *testing.T) {
	var buffer bytes.Buffer
	require.NoError(t, msgpack.NewEncoder(&buffer).EncodeBytes([]byte{1, 2, 3}))
	d := NewDecoder(ecore.NewEResourceImpl(), bytes.NewReader(buffer.Bytes()), nil)
	id, err := d.decodeInterface()
	require.NoError(t, err)
	assert.Equal(t, []byte{1, 2, 3}, id)
}

// newChain returns a resource of depth objects, each one containing the next
func newChain(t *testing.T, depth int) []byte {
	f := ecore.GetFactory()
	ePackage := f.CreateEPackage()
	ePackage.SetName("chain")
	ePackage.SetNsURI("http://chain")
	ePackage.SetEFactoryInstance(f.CreateEFactory())
	eClass := f.CreateEClass()
	eClass.SetName("Node")
	ePackage.GetEClassifiers().Add(eClass)
	eReference := f.CreateEReference()
	eReference.SetName("child")
	eReference.SetContainment(true)
	eReference.SetEType(eClass)
	eClass.GetEStructuralFeatures().Add(eReference)

	// the decoder finds the package in the global registry
	ecore.GetPackageRegistry().RegisterPackage(ePackage)
	t.Cleanup(func() { ecore.GetPackageRegistry().UnregisterPackage(ePackage) })

	// the bytes the encoder writes for that chain, written directly: building and encoding a deep
	// chain is quadratic (EResource walks up the containers)
	var buffer bytes.Buffer
	e := msgpack.NewEncoder(&buffer)
	encode := func(values ...any) {
		for _, value := range values {
			require.NoError(t, e.Encode(value))
		}
	}
	encode(binarySignature, binaryVersion, 1)
	// the first object: id, package (id, ns uri, uri id, uri, fragment), class (id, name), feature
	// (id + 1, name)
	encode(0, 0, "http://chain", 0, "", "//", 0, "Node")
	for i := 1; i < depth; i++ {
		// the child feature, then the child: id, package id, class id
		encode(1)
		if i == 1 {
			encode("child")
		}
		encode(i, 0, 0)
	}
	// the end of the features of every object
	for range depth {
		encode(0)
	}
	return buffer.Bytes()
}

func TestBinaryDecoder_MaxDepthOption(t *testing.T) {
	data := newChain(t, 10)
	assert.True(t, decodeErrors(bytes.NewReader(data), map[string]any{OPTION_MAX_DEPTH: 10}).Empty())
	errors := decodeErrors(bytes.NewReader(data), map[string]any{OPTION_MAX_DEPTH: 9})
	require.False(t, errors.Empty())
	assert.Contains(t, errors.Get(0).(ecore.EDiagnostic).GetMessage(), "nested deeper than 9 objects")
}

// a nesting deeper than DefaultMaxDepth is refused with an error instead of growing the stack
func TestBinaryDecoder_DefaultMaxDepth(t *testing.T) {
	data := newChain(t, DefaultMaxDepth+1)
	errors := decodeErrors(bytes.NewReader(data), nil)
	require.False(t, errors.Empty())
	assert.Contains(t, errors.Get(0).(ecore.EDiagnostic).GetMessage(), "nested deeper than")
}

// a package found by fuzzing: its class Item is among its own super types
var superTypesCycleInput = []byte("\xc4\b\x89emf\n\r\x1a\n\x00\x00\x00\xd9%http://www.eclipse.org/emf/2002/Ecore\x00\xd9%http://www.eclipse.org/emf/2002/Ecore\xa1/\x00\xa8EPackage\x02\xa4name\xa7derived\x03\xa5nsURI\xbahttp://example.com/derived\x04\xa8nsPrefix\xa7derived\x06\xaceClassifiers\x01\x01\x00\x01\xa6EClass\x02\xa4name\xa4Item\x0e\xabeSuperTypes\x01\x01\x00\x00\x10\x00e\xa7//Named\xe6\x00\a\xaceSubPackages\x01\x00\x00\x02\xa3sub\x03\xbehttp://example.com/derived/sub\x06\x01\x04\x00\x01\x02\xa4Part\x00\x00\xf4")

func TestBinaryDecoder_SuperTypesCycle_Fuzzed(t *testing.T) {
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///cycle.bin"))
	eObject, err := NewDecoder(eResource, bytes.NewReader(superTypesCycleInput), nil).DecodeObject()
	assert.Nil(t, eObject)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cycle of super types")
}

// encodeSuperTypesCycle encodes a package of the classes a, b and c, with the super types given by
// their indices
func encodeSuperTypesCycle(t *testing.T, superTypes map[int][]int) []byte {
	ePackage := ecore.GetFactory().CreateEPackage()
	ePackage.SetName("cycle")
	ePackage.SetNsURI("http://example.com/cycle")
	classes := []ecore.EClass{}
	for _, name := range []string{"a", "b", "c"} {
		eClass := ecore.GetFactory().CreateEClass()
		eClass.SetName(name)
		eAttribute := ecore.GetFactory().CreateEAttribute()
		eAttribute.SetName(name + "Attribute")
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
		ePackage.GetEClassifiers().Add(eClass)
		classes = append(classes, eClass)
	}
	for i, supers := range superTypes {
		for _, j := range supers {
			classes[i].GetESuperTypes().Add(classes[j])
		}
	}
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///cycle.ecore"))
	eResource.GetContents().Add(ePackage)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	return buffer.Bytes()
}

// a package whose super types close a cycle is refused, by DecodeResource and DecodeObject
func TestBinaryDecoder_SuperTypesCycle(t *testing.T) {
	for name, superTypes := range map[string]map[int][]int{
		"self":          {0: {0}},
		"two classes":   {0: {1}, 1: {0}},
		"three classes": {0: {1}, 1: {2}, 2: {0}},
		"above a cycle": {2: {0}, 0: {1}, 1: {0}},
	} {
		t.Run(name, func(t *testing.T) {
			data := encodeSuperTypesCycle(t, superTypes)

			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///cycle.bin"))
			NewDecoder(eResource, bytes.NewReader(data), nil).DecodeResource()
			require.Equal(t, 1, eResource.GetErrors().Size())
			assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "cycle of super types")
			assert.True(t, eResource.GetContents().Empty())
		})
	}
}

// a hierarchy without cycle, diamond included, is decoded
func TestBinaryDecoder_SuperTypesDiamond(t *testing.T) {
	data := encodeSuperTypesCycle(t, map[int][]int{1: {0}, 2: {0, 1}})
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///diamond.bin"))
	NewDecoder(eResource, bytes.NewReader(data), nil).DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	ePackage := eResource.GetContents().Get(0).(ecore.EPackage)
	c := ePackage.GetEClassifier("c").(ecore.EClass)
	assert.Equal(t, 3, c.GetEAllAttributes().Size())
}

// encodeValues returns the signature and the version of a binary resource followed by values
func encodeValues(t *testing.T, values ...any) []byte {
	var buffer bytes.Buffer
	e := msgpack.NewEncoder(&buffer)
	for _, value := range append([]any{binarySignature, binaryVersion}, values...) {
		require.NoError(t, e.Encode(value))
	}
	return buffer.Bytes()
}

// the first EPackage of an input: id 0, package 0 (ns uri, no uri), class 0 "EPackage"
var firstEPackage = []any{0, 0, ecore.NS_URI, -1, 0, "EPackage"}

// a containment cycle in the input (a package among its own sub packages, directly or not) is
// refused: the walks of the resource would never end
func TestBinaryDecoder_ContainmentCycle(t *testing.T) {
	for name, values := range map[string][]any{
		// 1 root: the package, its feature 1 "eSubPackages" holds 1 object, itself; end of its features
		"self": append(append([]any{1}, firstEPackage...), 1, "eSubPackages", 1, 0, 0),
		// 1 root: the package a, eSubPackages holds a new package b (id 1, package 0, class 0) whose
		// eSubPackages (feature 1, known) holds a; end of the features of b, then of a
		"two": append(append([]any{1}, firstEPackage...), 1, "eSubPackages", 1, 1, 0, 0, 1, 1, 0, 0, 0),
	} {
		t.Run(name, func(t *testing.T) {
			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///cycle.bin"))
			NewDecoder(eResource, bytes.NewReader(encodeValues(t, values...)), nil).DecodeResource()
			require.False(t, eResource.GetErrors().Empty())
			assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "invalid containment")
			assert.True(t, eResource.GetContents().Empty())
		})
		t.Run(name+" object", func(t *testing.T) {
			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///cycle.bin"))
			// DecodeObject reads one object, without the number of roots
			_, err := NewDecoder(eResource, bytes.NewReader(encodeValues(t, values[1:]...)), nil).DecodeObject()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid containment")
		})
	}
}

// an object decoded before, then set in a containment feature, is moved, not refused
func TestBinaryDecoder_ContainmentOfDecodedObject(t *testing.T) {
	// 2 roots: the package a; then the package b whose eSubPackages holds a (id 0, decoded before)
	data := encodeValues(t, append(append([]any{2}, firstEPackage...), 0, 1, 0, 0, 1, "eSubPackages", 1, 0, 0)...)
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///move.bin"))
	NewDecoder(eResource, bytes.NewReader(data), nil).DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), "%v", eResource.GetErrors().ToArray())
	b := eResource.GetContents().Get(eResource.GetContents().Size() - 1).(ecore.EPackage)
	require.Equal(t, 1, b.GetESubPackages().Size())
	assert.Equal(t, b, b.GetESubPackages().Get(0).(ecore.EPackage).GetESuperPackage())
}

// firstEcoreObject returns the values of the first object of an input, of the Ecore class name: id 0,
// package 0 (ns uri, no uri), class 0
func firstEcoreObject(name string) []any {
	return []any{0, 0, ecore.NS_URI, -1, 0, name}
}

// newEcoreObject returns the values of a new object of the Ecore class name, of id and class id,
// without features
func newEcoreObject(id int, classID int, name string) []any {
	return []any{id, 0, classID, name, 0}
}

func concat(parts ...[]any) []any {
	values := []any{}
	for _, part := range parts {
		values = append(values, part...)
	}
	return values
}

// an input the metamodel does not allow is an error of DecodeResource and DecodeObject: each one
// panicked (audit G05)
func TestBinaryDecoder_InvalidInput(t *testing.T) {
	for name, test := range map[string]struct {
		object  []any // the values of one object
		message string
	}{
		"abstract class": {
			concat(firstEcoreObject("EClassifier"), []any{0}),
			"is abstract",
		},
		"derived list": {
			concat(firstEcoreObject("EClass"), []any{1, "eAllAttributes", 1}, newEcoreObject(1, 1, "EAttribute"), []any{0}),
			"it is not saved",
		},
		"derived attribute": {
			concat(firstEcoreObject("EAttribute"), []any{1, "many", true, 0}),
			"it is not saved",
		},
		"container without its containment": {
			concat(firstEcoreObject("EClass"), []any{1, "ePackage"}, newEcoreObject(1, 1, "EAnnotation"), []any{0}),
			"it is not saved",
		},
		"object of another class in a list": {
			concat(firstEcoreObject("EPackage"), []any{1, "eClassifiers", 1}, newEcoreObject(1, 1, "EAnnotation"), []any{0}),
			"is not a 'EClassifier'",
		},
		// a class found valid for a feature is not checked again: the next one still is
		"object of another class after a valid one in a list": {
			concat(firstEcoreObject("EPackage"), []any{1, "eClassifiers", 2}, newEcoreObject(1, 1, "EClass"), newEcoreObject(2, 2, "EAnnotation"), []any{0}),
			"is not a 'EClassifier'",
		},
		"object of another class in a map": {
			concat(firstEcoreObject("EAnnotation"), []any{1, "details", 1}, newEcoreObject(1, 1, "EClass"), []any{0}),
			"is not a 'EStringToStringMapEntry'",
		},
		"object of another class in super types": {
			concat(firstEcoreObject("EClass"), []any{1, "eSuperTypes", 1}, newEcoreObject(1, 1, "EPackage"), []any{0}),
			"is not a 'EClass'",
		},
		"nil in a map": {
			concat(firstEcoreObject("EAnnotation"), []any{1, "details", 1, -1, 0}),
			"a list holds no nil",
		},
		"unknown package without uri": {
			[]any{0, 0, "i", -1},
			"unable to find package 'i'",
		},
		"invalid proxy uri": {
			concat(firstEcoreObject("EClass"), []any{-2, 0, "%zz://[::1:bad uri", "", 0}),
			"invalid uri",
		},
	} {
		t.Run(name, func(t *testing.T) {
			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///invalid.bin"))
			require.NotPanics(t, func() {
				NewDecoder(eResource, bytes.NewReader(encodeValues(t, append([]any{1}, test.object...)...)), nil).DecodeResource()
			})
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), test.message)

			eResource = ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///invalid.bin"))
			var err error
			require.NotPanics(t, func() {
				_, err = NewDecoder(eResource, bytes.NewReader(encodeValues(t, test.object...)), nil).DecodeObject()
			})
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.message)
		})
	}
}

// the roots of a resource are not nil, and each one is given once: a nil root was added to the
// contents, a root given twice was added once (audit G08)
func TestBinaryDecoder_InvalidRoots(t *testing.T) {
	for name, test := range map[string]struct {
		values  []any
		message string
	}{
		"nil root": {
			[]any{1, -1},
			"invalid root 0: a resource holds no nil",
		},
		"nil root after a root": {
			concat([]any{2}, firstEcoreObject("EPackage"), []any{0, -1}),
			"invalid root 1: a resource holds no nil",
		},
		"root twice": {
			concat([]any{2}, firstEcoreObject("EPackage"), []any{0, 0}),
			"invalid root 1: an object of class 'EPackage' is already a root",
		},
	} {
		t.Run(name, func(t *testing.T) {
			eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///invalid.bin"))
			NewDecoder(eResource, bytes.NewReader(encodeValues(t, test.values...)), nil).DecodeResource()
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Equal(t, test.message, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage())
			assert.True(t, eResource.GetContents().Empty())
		})
	}

	// a root referenced by a root before it is decoded inside that root, and given by its id in the
	// roots: the super type of the class is a new object (id 1) of the known class 0, EClass
	values := concat([]any{2}, firstEcoreObject("EClass"), []any{1, "eSuperTypes", 1, 1, 0, 0, 0, 0, 1})
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///valid.bin"))
	NewDecoder(eResource, bytes.NewReader(encodeValues(t, values...)), nil).DecodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	require.Equal(t, 2, eResource.GetContents().Size())
	eClass := eResource.GetContents().Get(0).(ecore.EClass)
	assert.Equal(t, eResource.GetContents().Get(1), eClass.GetESuperTypes().Get(0))
}

// packageWithClasses returns the values of an input: a package whose eClassifiers holds n new
// classes named c1 to cn, then eClassifiers again with the classes of ids again, if not nil
func packageWithClasses(n int, again ...int) []any {
	values := append([]any{1}, firstEPackage...)
	// feature 1 "eClassifiers": n new classes (id, package 0, class 1, "EClass" the first time),
	// with their feature 1 "name" (named the first time)
	values = append(values, 1, "eClassifiers", n)
	for i := 1; i <= n; i++ {
		values = append(values, i, 0, 1)
		if i == 1 {
			values = append(values, "EClass", 1, "name")
		} else {
			values = append(values, 1)
		}
		values = append(values, fmt.Sprintf("c%d", i), 0)
	}
	// feature 1 again, with the classes decoded before
	if again != nil {
		values = append(values, 1, len(again))
		for _, id := range again {
			values = append(values, id)
		}
	}
	// end of the features of the package
	return append(values, 0)
}

func decodeValues(t *testing.T, values []any) ecore.EResource {
	eResource := ecore.NewEResourceSetImpl().CreateResource(ecore.NewURI("file:///list.bin"))
	NewDecoder(eResource, bytes.NewReader(encodeValues(t, values...)), nil).DecodeResource()
	return eResource
}

// a list feature given again with values the list does not hold all is refused: it panicked in
// list.Move with a negative index (audit G04)
func TestBinaryDecoder_ListAgainWithOtherValues(t *testing.T) {
	for name, again := range map[string][]int{
		"fewer":  {1},
		"none":   {},
		"others": {2, 3},
	} {
		t.Run(name, func(t *testing.T) {
			eResource := decodeValues(t, packageWithClasses(3, again...))
			require.False(t, eResource.GetErrors().Empty(), "no error")
			assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "invalid list")
		})
	}
}

// classNames returns the names of the classes of the package of eResource
func classNames(eResource ecore.EResource) []string {
	names := []string{}
	for eClassifier := range eResource.GetContents().Get(0).(ecore.EPackage).GetEClassifiers().All() {
		names = append(names, eClassifier.(ecore.EClassifier).GetName())
	}
	return names
}

// a list feature given again with the same values in another order takes that order
func TestBinaryDecoder_ListAgainInAnotherOrder(t *testing.T) {
	eResource := decodeValues(t, packageWithClasses(4, 3, 1, 4, 2))
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, []string{"c3", "c1", "c4", "c2"}, classNames(eResource))
}

func newBorrowModel() *borrowModel {
	f := ecore.GetFactory()
	m := &borrowModel{}
	m.ePackage = f.CreateEPackage()
	m.ePackage.SetName("borrow")
	m.ePackage.SetNsURI("http://borrow")
	m.ePackage.SetEFactoryInstance(f.CreateEFactory())
	newClass := func(name string) ecore.EClass {
		eClass := f.CreateEClass()
		eClass.SetName(name)
		m.ePackage.GetEClassifiers().Add(eClass)
		return eClass
	}
	newReference := func(eClass ecore.EClass, name string, eType ecore.EClass, containment bool) ecore.EReference {
		eReference := f.CreateEReference()
		eReference.SetName(name)
		eReference.SetEType(eType)
		eReference.SetContainment(containment)
		eReference.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
		eClass.GetEStructuralFeatures().Add(eReference)
		return eReference
	}
	m.library = newClass("Library")
	m.person = newClass("Person")
	m.book = newClass("Book")
	for _, eClass := range []ecore.EClass{m.person, m.book} {
		eAttribute := f.CreateEAttribute()
		eAttribute.SetName("name")
		eAttribute.SetEType(ecore.GetPackage().GetEString())
		eClass.GetEStructuralFeatures().Add(eAttribute)
	}
	m.persons = newReference(m.library, "persons", m.person, true)
	m.books = newReference(m.library, "books", m.book, true)
	m.borrowed = newReference(m.person, "borrowed", m.book, false)
	m.borrowers = newReference(m.book, "borrowers", m.person, false)
	m.borrowed.SetEOpposite(m.borrowers)
	m.borrowers.SetEOpposite(m.borrowed)
	return m
}

// both sides of a many-to-many reference keep their order in a binary round trip: the values
// decoded into a list the opposite had partly filled were appended, not inserted at 0 as EMF's
// BinaryResourceImpl does (audit G03)
func TestBinaryDecoder_ManyToManyOrder(t *testing.T) {
	m := newBorrowModel()
	factory := m.ePackage.GetEFactoryInstance()
	library := factory.Create(m.library)
	named := func(eClass ecore.EClass, name string, list ecore.EReference) ecore.EObject {
		o := factory.Create(eClass)
		o.ESet(eClass.GetEStructuralFeatureFromName("name"), name)
		library.EGet(list).(ecore.EList).Add(o)
		return o
	}
	persons := []ecore.EObject{named(m.person, "p0", m.persons), named(m.person, "p1", m.persons), named(m.person, "p2", m.persons)}
	books := []ecore.EObject{named(m.book, "b0", m.books), named(m.book, "b1", m.books), named(m.book, "b2", m.books), named(m.book, "b3", m.books)}
	for i, borrowed := range [][]int{{3, 1, 2}, {2, 3, 0}, {1, 0, 3, 2}} {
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
	eResource := rs.CreateResource(ecore.NewURI("file:///borrow.bin"))
	eResource.GetContents().Add(library)
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

	decoded := rs.CreateResource(ecore.NewURI("file:///decoded.bin"))
	NewDecoder(decoded, bytes.NewReader(buffer.Bytes()), nil).DecodeResource()
	require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
	assert.Equal(t, before, m.describe(decoded.GetContents().Get(0).(ecore.EObject)))
}

// encodeShop returns the bytes of testdata/shop.bin, a shop whose package testdata/shop.ecore is in no
// registry: the stream names the package by its uri
func encodeShop(t *testing.T) []byte {
	eResourceSet := ecore.NewEResourceSetImpl()
	ePackageResource := eResourceSet.GetResource(ecore.NewURI("testdata/shop.ecore"), true)
	require.True(t, ePackageResource.GetErrors().Empty(), diagnosticError(ePackageResource.GetErrors()))
	ePackage := ePackageResource.GetContents().Get(0).(ecore.EPackage)
	eShopClass := ePackage.GetEClassifier("Shop").(ecore.EClass)
	eResource := eResourceSet.CreateResource(ecore.NewURI("testdata/shop.bin"))
	eResource.GetContents().Add(ePackage.GetEFactoryInstance().Create(eShopClass))
	var buffer bytes.Buffer
	NewEncoder(eResource, &buffer, nil).EncodeResource()
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	return buffer.Bytes()
}

// decodeShop decodes data in testdata/shop.bin of eResourceSet and returns the resource
func decodeShop(eResourceSet ecore.EResourceSet, data []byte, options map[string]any) ecore.EResource {
	eResource := eResourceSet.CreateResource(ecore.NewURI("testdata/shop.bin"))
	NewDecoder(eResource, bytes.NewReader(data), options).DecodeResource()
	return eResource
}

// a package in no registry is loaded from the uri the input names, unless OPTION_NO_PACKAGE_LOADING is
// set: then only a package already in the resource set is found (audit G13)
func TestBinaryDecoder_NoPackageLoading(t *testing.T) {
	data := encodeShop(t)

	// default: the package is loaded
	eResourceSet := ecore.NewEResourceSetImpl()
	eResource := decodeShop(eResourceSet, data, nil)
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, "Shop", eResource.GetContents().Get(0).(ecore.EObject).EClass().GetName())
	assert.NotNil(t, eResourceSet.GetResource(ecore.NewURI("testdata/shop.ecore"), false))

	// the option: the package is not loaded
	eResourceSet = ecore.NewEResourceSetImpl()
	eResource = decodeShop(eResourceSet, data, map[string]any{OPTION_NO_PACKAGE_LOADING: true})
	require.False(t, eResource.GetErrors().Empty())
	assert.Contains(t, eResource.GetErrors().Get(0).(ecore.EDiagnostic).GetMessage(), "unable to find package")
	assert.Nil(t, eResourceSet.GetResource(ecore.NewURI("testdata/shop.ecore"), false))

	// the option and the package already in the resource set: it is found
	eResourceSet = ecore.NewEResourceSetImpl()
	ePackageResource := eResourceSet.GetResource(ecore.NewURI("testdata/shop.ecore"), true)
	eResource = decodeShop(eResourceSet, data, map[string]any{OPTION_NO_PACKAGE_LOADING: true})
	require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))
	assert.Equal(t, ePackageResource.GetContents().Get(0), eResource.GetContents().Get(0).(ecore.EObject).EClass().GetEPackage())
}
