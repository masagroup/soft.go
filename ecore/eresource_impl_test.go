package ecore

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestResourceURI(t *testing.T) {
	u, err := ParseURI("https://example.com/foo%2fbar")
	assert.Nil(t, err)
	r := NewEResourceImpl()
	r.SetURI(u)
	assert.Equal(t, u, r.GetURI())
}

func TestResourceURINotifications(t *testing.T) {
	r := NewEResourceImpl()
	mockEAdapter := NewMockEAdapter(t)
	mockEAdapter.EXPECT().SetTarget(r).Once()
	r.EAdapters().Add(mockEAdapter)
	mock.AssertExpectationsForObjects(t, mockEAdapter)

	u, err := ParseURI("https://example.com/foo%2fbar")
	assert.Nil(t, err)

	mockEAdapter.EXPECT().NotifyChanged(mock.Anything).Once()
	r.SetURI(u)
	assert.Equal(t, u, r.GetURI())
	mock.AssertExpectationsForObjects(t, mockEAdapter)
}

func TestResourceContents(t *testing.T) {
	r := NewEResourceImpl()

	mockEObjectInternal := NewMockEObjectInternal(t)
	mockEObjectInternal.EXPECT().ESetResource(r, mock.Anything).Return(nil)
	r.GetContents().Add(mockEObjectInternal)

	mockEObjectInternal.EXPECT().ESetResource(nil, mock.Anything).Return(nil)
	r.GetContents().Remove(mockEObjectInternal)
}

func TestResourceLoadNoCodec(t *testing.T) {
	// no codec is registered for xml in the core: the error names the package registering it
	r := NewEResourceImpl()
	r.SetURI(NewURI("model.xml"))
	r.LoadWithReader(strings.NewReader(""), nil)
	assert.False(t, r.IsLoaded())
	require.Equal(t, 1, r.GetErrors().Size())
	assert.Equal(t, "Unable to find codec for 'model.xml': import \"github.com/masagroup/soft.go/codec/xml\"", diagnosticError(r.GetErrors()))

	r = NewEResourceImpl()
	r.SetURI(NewURI("model.unknown"))
	r.SaveWithWriter(&strings.Builder{}, nil)
	assert.Equal(t, "Unable to find codec for 'model.unknown'", diagnosticError(r.GetErrors()))
}

// a decoder panicking on its input leaves an error in a loaded resource, which is not loading anymore
func TestResourceLoadDecoderPanic(t *testing.T) {
	codecs := GetCodecRegistry()
	codec := NewMockECodec(t)
	decoder := NewMockEDecoder(t)
	RegisterCodec("panicking", codec)
	t.Cleanup(func() { delete(codecs.GetExtensionToCodecMap(), "panicking") })

	r := NewEResourceImpl()
	r.SetURI(NewURI("model.panicking"))
	reader := strings.NewReader("")
	codec.EXPECT().NewDecoder(r, reader, mock.Anything).Return(decoder).Once()
	decoder.EXPECT().DecodeResource().Run(func() { panic("index out of range") }).Once()
	require.NotPanics(t, func() { r.LoadWithReader(reader, nil) })
	assert.True(t, r.IsLoaded())
	assert.False(t, r.IsLoading())
	require.Equal(t, 1, r.GetErrors().Size())
	assert.Equal(t, "Unable to load 'model.panicking': index out of range", diagnosticError(r.GetErrors()))
}

func TestResourceGetURIFragment(t *testing.T) {

	// id attribute
	{
		r := NewEResourceImpl()
		mockObject := NewMockEObject(t)
		mockClass := NewMockEClass(t)
		mockAttribute := NewMockEAttribute(t)
		mockDataType := NewMockEDataType(t)
		mockPackage := NewMockEPackage(t)
		mockFactory := NewMockEFactory(t)
		mockIDValue := 0

		mockObject.EXPECT().EClass().Return(mockClass).Once()
		mockClass.EXPECT().GetEIDAttribute().Return(mockAttribute).Once()
		mockObject.EXPECT().EIsSet(mockAttribute).Return(true).Once()
		mockObject.EXPECT().EGet(mockAttribute).Return(mockIDValue).Once()
		mockAttribute.EXPECT().GetEAttributeType().Return(mockDataType).Once()
		mockDataType.EXPECT().GetEPackage().Return(mockPackage).Once()
		mockPackage.EXPECT().GetEFactoryInstance().Return(mockFactory).Once()
		mockFactory.EXPECT().ConvertToString(mockDataType, mockIDValue).Return("id1").Once()
		assert.Equal(t, "id1", r.GetURIFragment(mockObject))
		mock.AssertExpectationsForObjects(t, mockObject, mockClass, mockAttribute, mockDataType, mockPackage, mockFactory)
	}
	// root
	{
		r := NewEResourceImpl()
		mockObject := NewMockEObjectInternal(t)
		mockObject.EXPECT().ESetResource(r, nil).Return(nil).Once()
		r.GetContents().Add(mockObject)
		mock.AssertExpectationsForObjects(t, mockObject)

		mockClass := NewMockEClass(t)
		mockObject.EXPECT().EClass().Return(mockClass).Twice()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Twice()
		mockObject.EXPECT().EInternalResource().Return(r).Once()

		assert.Equal(t, "/", r.GetURIFragment(mockObject))
		mock.AssertExpectationsForObjects(t, mockObject, mockClass)
	}
	// two roots
	{
		r := NewEResourceImpl()
		mockObject1 := NewMockEObjectInternal(t)
		mockObject2 := NewMockEObjectInternal(t)
		mockObject1.EXPECT().ESetResource(r, mock.Anything).Return(nil).Once()
		mockObject2.EXPECT().ESetResource(r, mock.Anything).Return(nil).Once()
		r.GetContents().AddAll(NewImmutableEList([]any{mockObject1, mockObject2}))
		mock.AssertExpectationsForObjects(t, mockObject1, mockObject2)

		mockClass := NewMockEClass(t)
		mockObject1.EXPECT().EClass().Return(mockClass).Twice()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Twice()
		mockObject1.EXPECT().EInternalResource().Return(r).Once()

		assert.Equal(t, "/0", r.GetURIFragment(mockObject1))
		mock.AssertExpectationsForObjects(t, mockObject1, mockObject2, mockClass)
	}
	// element - no id
	{
		r := NewEResourceImpl()
		mockRoot := NewMockEObjectInternal(t)
		mockObject := NewMockEObjectInternal(t)

		mockClass := NewMockEClass(t)
		mockFeature := NewMockEStructuralFeature(t)
		mockObject.EXPECT().EClass().Return(mockClass).Twice()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Twice()
		mockObject.EXPECT().EInternalResource().Return(nil).Once()
		mockObject.EXPECT().EInternalContainer().Return(mockRoot).Once()
		mockObject.EXPECT().EContainingFeature().Return(mockFeature).Once()
		mockRoot.EXPECT().EURIFragmentSegment(mockFeature, mockObject).Return("@fragment").Once()
		mockRoot.EXPECT().EInternalResource().Return(r).Once()
		assert.Equal(t, "//@fragment", r.GetURIFragment(mockObject))
		mock.AssertExpectationsForObjects(t, mockObject, mockRoot, mockClass, mockFeature)
	}
	// element - no id attribute - id manager
	{
		r := NewEResourceImpl()
		mockIDManager := &MockEObjectIDManager{}
		r.SetObjectIDManager(mockIDManager)

		mockRoot := NewMockEObjectInternal(t)
		mockObject := NewMockEObjectInternal(t)
		mockClass := NewMockEClass(t)
		mockObject.EXPECT().EClass().Return(mockClass).Once()
		mockClass.EXPECT().GetEIDAttribute().Return(nil).Once()
		mockObject.EXPECT().EInternalResource().Return(nil).Once()
		mockObject.EXPECT().EInternalContainer().Return(mockRoot).Once()
		mockIDManager.EXPECT().GetID(mockObject).Return("objectID").Once()
		mockRoot.EXPECT().EInternalResource().Return(r).Once()
		assert.Equal(t, "objectID", r.GetURIFragment(mockObject))
	}
}

func TestResourceGetEObject(t *testing.T) {
	{
		r := NewEResourceImpl()
		assert.Nil(t, r.GetEObject("Test"))
	}
}

func TestResourceIDManager(t *testing.T) {
	// load libray simple ecore	package
	ePackage := newLibrarySimplePackage()
	assert.NotNil(t, ePackage)

	// create a resource with an id manager
	mockIDManager := &MockEObjectIDManager{}
	eResource := NewEResourceImpl()
	eResource.SetObjectIDManager(mockIDManager)

	// create a library and add it to resource
	eFactory := ePackage.GetEFactoryInstance()
	eLibraryClass := ePackage.GetEClassifier("Library").(EClass)
	eLibrary := eFactory.Create(eLibraryClass)
	mockIDManager.EXPECT().Register(eLibrary).Once()
	eResource.GetContents().Add(eLibrary)
	mock.AssertExpectationsForObjects(t, mockIDManager)

	// create 2 books and add them to library
	eBookClass := ePackage.GetEClassifier("Book").(EClass)
	eLibraryBooksReference := eLibraryClass.GetEStructuralFeatureFromName("books").(EReference)
	eBookList := eLibrary.EGet(eLibraryBooksReference).(EList)
	eBook1 := eFactory.Create(eBookClass)
	eBook2 := eFactory.Create(eBookClass)
	mockIDManager.EXPECT().Register(eBook1).Once()
	mockIDManager.EXPECT().Register(eBook2).Once()
	eBookList.AddAll(NewImmutableEList([]any{eBook1, eBook2}))
	mock.AssertExpectationsForObjects(t, mockIDManager)
}

func TestResourceListeners(t *testing.T) {
	mockListener := NewMockEResourceListener(t)
	mockObject := newMockEContentsObject(t)
	eResource := NewEResourceImpl()
	eResource.GetResourceListeners().Add(mockListener)

	mockListener.EXPECT().Attached(mockObject).Once()
	eResource.Attached(mockObject)

	mockListener.EXPECT().Detached(mockObject).Once()
	eResource.Detached(mockObject)
}

// The errors and the warnings of a resource are lists of diagnostics, not sets: one added is not
// searched among those before it.
func TestResourceDiagnosticsAreNotUnique(t *testing.T) {
	r := NewEResourceImpl()
	diagnostic := NewEDiagnosticImpl("Unresolved reference 'a'", "location", 1, 2)
	for _, list := range []EList{r.GetErrors(), r.GetWarnings()} {
		assert.True(t, list.Add(diagnostic))
		assert.True(t, list.Add(diagnostic))
		assert.Equal(t, 2, list.Size())
	}
}

func BenchmarkResourceErrorsAdd(b *testing.B) {
	const diagnostics = 50_000
	for b.Loop() {
		errors := NewEResourceImpl().GetErrors()
		for i := range diagnostics {
			errors.Add(NewEDiagnosticImpl("Unresolved reference", "location", i, 0))
		}
	}
}
