package ecore

import (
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
