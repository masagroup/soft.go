package sqlite

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/masagroup/soft.go/ecore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// models whose names are SQL keywords, contain characters which are not in SQL identifiers,
// or are the names of the key and idx columns, are encoded and decoded: they failed the
// encoding (duplicate column name, syntax error) (audit H14)
func TestSQLSchema_Names(t *testing.T) {
	for _, test := range []struct {
		className, attributeName string
		many                     bool
	}{
		{"Unit", "unitID", false},
		{"Unit", "unitid", false},
		{"Unit", "UNITID", true},
		{"Unit", "unitID", true},
		{"Unit", "idx", true},
		{"Unit", "IDX", true},
		{"Unit", "idx", false},
		{"Unit", "my-attr", false},
		{"Unit", "it's", false},
		{"Unit", "a\"b", false},
		{"Unit", "a\"b", true},
		{"Unit", "2d", false},
		{"Unit", "order", true},
		{"Order", "group", false},
		{"Order\"s", "group", true},
	} {
		t.Run(fmt.Sprintf("%s.%s many=%v", test.className, test.attributeName, test.many), func(t *testing.T) {
			f := ecore.GetFactory()
			ePackage := f.CreateEPackage()
			ePackage.SetName("names")
			ePackage.SetNsURI("http://names")
			ePackage.SetEFactoryInstance(f.CreateEFactory())
			eClass := f.CreateEClass()
			eClass.SetName(test.className)
			ePackage.GetEClassifiers().Add(eClass)
			eAttribute := f.CreateEAttribute()
			eAttribute.SetName(test.attributeName)
			eAttribute.SetEType(ecore.GetPackage().GetEString())
			if test.many {
				eAttribute.SetUpperBound(ecore.UNBOUNDED_MULTIPLICITY)
			}
			eClass.GetEStructuralFeatures().Add(eAttribute)
			// a reference to the class, with the name of the key column of its class table when
			// the attribute does not have it
			eReference := f.CreateEReference()
			eReference.SetName(eClass.GetName() + "ID")
			if strings.EqualFold(test.attributeName, eReference.GetName()) && !test.many {
				eReference.SetName("child")
			}
			eReference.SetEType(eClass)
			eReference.SetContainment(true)
			eClass.GetEStructuralFeatures().Add(eReference)

			options := map[string]any{OPTION_IN_MEMORY_DATABASE: true}
			rs := ecore.NewEResourceSetImpl()
			rs.GetPackageRegistry().RegisterPackage(ePackage)
			eResource := rs.CreateResource(ecore.NewURI("file:///names.sqlite"))
			root := ePackage.GetEFactoryInstance().Create(eClass)
			child := ePackage.GetEFactoryInstance().Create(eClass)
			root.ESet(eReference, child)
			if test.many {
				root.EGet(eAttribute).(ecore.EList).AddAll(ecore.NewImmutableEList([]any{"v", "w"}))
			} else {
				root.ESet(eAttribute, "v")
			}
			eResource.GetContents().Add(root)
			var buffer bytes.Buffer
			NewWriterEncoder(&buffer, eResource, options).EncodeResource()
			require.True(t, eResource.GetErrors().Empty(), diagnosticError(eResource.GetErrors()))

			decoded := rs.CreateResource(ecore.NewURI("file:///decoded.sqlite"))
			NewReaderDecoder(bytes.NewReader(buffer.Bytes()), decoded, options).DecodeResource()
			require.True(t, decoded.GetErrors().Empty(), diagnosticError(decoded.GetErrors()))
			require.Equal(t, 1, decoded.GetContents().Size())
			decodedRoot := decoded.GetContents().Get(0).(ecore.EObject)
			if test.many {
				assert.Equal(t, []any{"v", "w"}, decodedRoot.EGet(eAttribute).(ecore.EList).ToArray())
			} else {
				assert.Equal(t, "v", decodedRoot.EGet(eAttribute))
			}
			assert.NotNil(t, decodedRoot.EGet(eReference))
		})
	}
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
