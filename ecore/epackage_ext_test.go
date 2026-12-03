package ecore

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// a renamed classifier is found by its new name only
func TestEPackageExt_GetEClassifierAfterRename(t *testing.T) {
	m := newFeaturesRegressionsModel()
	assert.Equal(t, m.eClass, m.ePackage.GetEClassifier("C"))
	m.eClass.SetName("D")
	assert.Equal(t, m.eClass, m.ePackage.GetEClassifier("D"))
	assert.Nil(t, m.ePackage.GetEClassifier("C"))
}

// with two classifiers of the same name the first one is found, as EMF
func TestEPackageExt_GetEClassifierDuplicateFirst(t *testing.T) {
	ePackage := GetFactory().CreateEPackage()
	first := GetFactory().CreateEClass()
	first.SetName("A")
	second := GetFactory().CreateEClass()
	second.SetName("A")
	ePackage.GetEClassifiers().AddAll(NewImmutableEList([]any{first, second}))
	assert.Equal(t, first, ePackage.GetEClassifier("A"))
}

// a miss does not rebuild the map; adding, removing or renaming a classifier does
func TestEPackageExt_GetEClassifierMiss(t *testing.T) {
	ePackage := GetFactory().CreateEPackage().(*EPackageExt)
	eClass := GetFactory().CreateEClass()
	eClass.SetName("A")
	ePackage.GetEClassifiers().Add(eClass)
	assert.Nil(t, ePackage.GetEClassifier("B"))
	cache := ePackage.classifierCache
	assert.Nil(t, ePackage.GetEClassifier("B"))
	assert.Equal(t, fmt.Sprintf("%p", cache), fmt.Sprintf("%p", ePackage.classifierCache))

	other := GetFactory().CreateEClass()
	other.SetName("B")
	ePackage.GetEClassifiers().Add(other)
	assert.Equal(t, other, ePackage.GetEClassifier("B"))
	other.SetName("C")
	assert.Nil(t, ePackage.GetEClassifier("B"))
	assert.Equal(t, other, ePackage.GetEClassifier("C"))
	ePackage.GetEClassifiers().Remove(other)
	assert.Nil(t, ePackage.GetEClassifier("C"))
	assert.Equal(t, eClass, ePackage.GetEClassifier("A"))
}
