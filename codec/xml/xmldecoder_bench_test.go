package xml

import (
	"testing"
)

func BenchmarkXMLDecoderLongList(b *testing.B) {
	m := newLongListModel()
	document := longListDocument(20000)
	for b.Loop() {
		m.load(b, document)
	}
}

func BenchmarkXMLDecoderLongDataTypeList(b *testing.B) {
	m := newTagListModel()
	document := tagListDocument(20000)
	for b.Loop() {
		m.load(b, document)
	}
}
