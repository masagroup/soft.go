package json

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/masagroup/soft.go/ecore"
)

type Encoder struct {
	resource        ecore.EResource
	w               *jsonWriter
	featureKinds    map[ecore.EStructuralFeature]jsonFeatureKind
	errorFn         func(diagnostic ecore.EDiagnostic)
	objectRoot      ecore.EObject // the object of EncodeObject, nil for EncodeResource
	idAttributeName string
	keepDefaults    bool
}

func NewEncoder(resource ecore.EResource, w io.Writer, options map[string]any) *Encoder {
	e := &Encoder{
		w:            newJSONWriter(w),
		resource:     resource,
		featureKinds: map[ecore.EStructuralFeature]jsonFeatureKind{},
	}
	if options != nil {
		e.idAttributeName, _ = options[OPTION_ID_ATTRIBUTE_NAME].(string)
		e.keepDefaults = options[OPTION_KEEP_DEFAULTS] == true
	}
	return e
}

func (e *Encoder) EncodeResource() {
	e.errorFn = func(diagnostic ecore.EDiagnostic) {
		e.resource.GetErrors().Add(diagnostic)
	}
	if contents := e.resource.GetContents(); !contents.Empty() {
		// a JSON document holds one root object: the roots after the first would be lost
		// silently, the save fails instead
		if size := contents.Size(); size > 1 {
			e.errorFn(ecore.NewEDiagnosticImpl(
				fmt.Sprintf("The resource has %d root objects: a JSON document holds one", size), e.location(), 0, 0))
		}
		object := contents.Get(0).(ecore.EObject)
		e.encodeTopObject(object)
	}
}

// location is the uri of the resource in the diagnostics, empty for a resource without uri
func (e *Encoder) location() string {
	if uri := e.resource.GetURI(); uri != nil {
		return uri.String()
	}
	return ""
}

func (e *Encoder) EncodeObject(object ecore.EObject) (err error) {
	e.errorFn = func(diagnostic ecore.EDiagnostic) {
		if err == nil {
			err = diagnostic
		}
	}
	e.objectRoot = object
	defer func() { e.objectRoot = nil }()
	e.encodeTopObject(object)
	return
}

func (e *Encoder) encodeTopObject(eObject ecore.EObject) {
	e.w.tooDeep = false
	e.w.beginObject()
	e.encodeObject(eObject)
	e.w.endObject()
	if e.w.tooDeep {
		// encoding/json refuses the document: it is reported instead of being written unreadable
		// (audit G10)
		e.errorFn(ecore.NewEDiagnosticImpl(
			fmt.Sprintf("The model is nested deeper than the %d JSON objects and arrays a decoder reads", maxDepth),
			e.location(), 0, 0))
	}
	if err := e.w.flush(); err != nil {
		e.errorFn(ecore.NewEDiagnosticImpl(err.Error(), e.location(), 0, 0))
	}
}

func (e *Encoder) encodeObject(eObject ecore.EObject) {
	if e.w.tooDeep {
		// the document is refused: the objects below are not walked
		return
	}
	eClass := eObject.EClass()
	// class
	e.w.key("eClass")
	e.w.stringValue(e.getClassName(eClass))
	// id
	if idManager := e.resource.GetObjectIDManager(); len(e.idAttributeName) > 0 && idManager != nil {
		if id := idManager.GetID(eObject); id != nil {
			e.w.key(e.idAttributeName)
			e.w.stringValue(fmt.Sprintf("%v", id))
		}
	}
	// features
	for itFeature := eClass.GetEAllStructuralFeatures().Iterator(); itFeature.HasNext(); {
		eFeature := itFeature.Next().(ecore.EStructuralFeature)
		e.encodeFeatureValue(eObject, eFeature)
	}
}

func (e *Encoder) encodeObjectReference(eObject ecore.EObject, reference string) {
	e.w.beginObject()
	e.w.key("eClass")
	e.w.stringValue(e.getClassName(eObject.EClass()))
	e.w.key("eRef")
	e.w.stringValue(reference)
	e.w.endObject()
}

func (e *Encoder) encodeFeatureValue(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	if !e.shouldSaveFeature(eObject, eFeature) {
		return
	}

	// compute feature kind
	kind, ok := e.featureKinds[eFeature]
	if !ok {
		kind = getJSONCodecFeatureKind(eFeature)
		e.featureKinds[eFeature] = kind
	}

	value := eObject.EGetResolve(eFeature, false)
	switch kind {
	case jfkTransient:
	case jfkData:
		if str, ok := e.getData(value, eFeature); ok {
			e.w.key(eFeature.GetName())
			e.w.stringValue(str)
		}
	case jfkDataList:
		l := value.(ecore.EList)
		e.w.key(eFeature.GetName())
		e.w.beginArray()
		for it := l.Iterator(); it.HasNext(); {
			if str, ok := e.getData(it.Next(), eFeature); ok {
				e.w.stringValue(str)
			}
		}
		e.w.endArray()
	case jfkObject:
		// an unsettable feature can be set to nil : it is not written
		if eValue, _ := value.(ecore.EObject); eValue != nil {
			e.w.key(eFeature.GetName())
			e.w.beginObject()
			e.encodeObject(eValue)
			e.w.endObject()
		}
	case jfkObjectList:
		l := value.(ecore.EList)
		e.w.key(eFeature.GetName())
		e.w.beginArray()
		for it := l.Iterator(); it.HasNext(); {
			e.w.beginObject()
			e.encodeObject(it.Next().(ecore.EObject))
			e.w.endObject()
		}
		e.w.endArray()
	case jfkObjectReference:
		// an object without reference is not written: getReference reports it (audit G11)
		if eValue, _ := value.(ecore.EObject); eValue != nil {
			if reference, ok := e.getReference(eValue); ok {
				e.w.key(eFeature.GetName())
				e.encodeObjectReference(eValue, reference)
			}
		}
	case jfkObjectReferenceList:
		l := value.(ecore.EList)
		e.w.key(eFeature.GetName())
		e.w.beginArray()
		for it := l.Iterator(); it.HasNext(); {
			eValue := it.Next().(ecore.EObject)
			if reference, ok := e.getReference(eValue); ok {
				e.encodeObjectReference(eValue, reference)
			}
		}
		e.w.endArray()
	}
}

func (e *Encoder) shouldSaveFeature(o ecore.EObject, f ecore.EStructuralFeature) bool {
	return o.EIsSet(f) || (e.keepDefaults && f.GetDefaultValueLiteral() != "")
}

func (e *Encoder) getClassName(eClass ecore.EClass) string {
	ePackage := eClass.GetEPackage()
	return ePackage.GetNsURI() + "#//" + eClass.GetName()
}

func (e *Encoder) getData(value any, f ecore.EStructuralFeature) (string, bool) {
	if value == nil {
		return "", false
	} else {
		d := f.GetEType().(ecore.EDataType)
		p := d.GetEPackage()
		f := p.GetEFactoryInstance()
		s := f.ConvertToString(d, value)
		return s, true
	}
}

// getReference returns the reference to eObject and true, or false when it has none: an object in no
// resource and without id is a dangling reference, an error of the save, as the XML codec reports it
// (audit G11)
func (e *Encoder) getReference(eObject ecore.EObject) (string, bool) {
	eInternal, _ := eObject.(ecore.EObjectInternal)
	if eInternal == nil {
		e.handleDanglingReference(eObject)
		return "", false
	}
	// EncodeObject: a reference to the root or to one of its descendants is relative to the root
	// (audit G09)
	if e.objectRoot != nil && !eInternal.EIsProxy() && ecore.IsAncestor(e.objectRoot, eObject) {
		return "#" + getRootFragment(e.objectRoot, eInternal), true
	}
	objectURI := eInternal.EProxyURI()
	if objectURI == nil {
		eOtherResource := eObject.EResource()
		if eOtherResource == nil {
			if e.resource != nil && e.resource.GetObjectIDManager() != nil && e.resource.GetObjectIDManager().GetID(eObject) != nil {
				objectURI = e.getResourceReference(e.resource, eObject)
			} else {
				e.handleDanglingReference(eObject)
				return "", false
			}
		} else {
			objectURI = e.getResourceReference(eOtherResource, eObject)
		}
	}
	relativeURI := objectURI
	if resourceURI := e.resource.GetURI(); resourceURI != nil {
		relativeURI = resourceURI.Relativize(objectURI)
	}
	reference := relativeURI.String()
	if e.objectRoot != nil && strings.HasPrefix(reference, "#") {
		// EncodeObject: an object of the document outside the root is not in the decoded object,
		// whose "#" references are relative to its root: it is written with the name of its
		// resource, relative as the other references, a proxy for the decoder, as the binary
		// encoder does (audit G09)
		path := objectURI.Path()
		name := path[strings.LastIndex(path, "/")+1:]
		reference = name + reference
		if name == "" {
			e.errorFn(ecore.NewEDiagnosticImpl(
				"Unable to reference an object of class '"+eObject.EClass().GetName()+"' outside the encoded object: its resource has no uri",
				e.location(), 0, 0))
			return "", false
		}
	}
	return reference, true
}

func (e *Encoder) handleDanglingReference(eObject ecore.EObject) {
	e.errorFn(ecore.NewEDiagnosticImpl(fmt.Sprintf("Object '%p' is not contained in a resource.", eObject), e.location(), 0, 0))
}

// getRootFragment returns the fragment of eObject relative to root, a descendant of root or root
// itself: the fragment of eObject in a resource whose single root is root ("/" for root,
// "//@books.0/@author" below it).
func getRootFragment(root ecore.EObject, eObject ecore.EObjectInternal) string {
	segments := []string{}
	for current := eObject; current != root; {
		eContainer := current.EInternalContainer().(ecore.EObjectInternal)
		segments = append(segments, eContainer.EURIFragmentSegment(current.EContainingFeature(), current))
		current = eContainer
	}
	if len(segments) == 0 {
		return "/"
	}
	slices.Reverse(segments)
	return "//" + strings.Join(segments, "/")
}

func (e *Encoder) getResourceReference(resource ecore.EResource, object ecore.EObject) *ecore.URI {
	return ecore.NewURIBuilder(resource.GetURI()).SetFragment(resource.GetURIFragment(object)).URI()
}
