// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package xml

import (
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/masagroup/soft.go/ecore"
)

type xmlSaveFeatureKind int

const (
	xsfkTransient xmlSaveFeatureKind = iota
	xsfkDataTypeSingle
	xsfkDataTypeElementSingle
	xsfkDataTypeContentSingle
	xsfkDataTypeSingleNillable
	xsfkDataTypeMany
	xsfkObjectContainSingle
	xsfkObjectContainMany
	xsfkObjectHrefSingle
	xsfkObjectHrefMany
	xsfkObjectContainSingleUnsettable
	xsfkObjectContainManyUnsettable
	xsfkObjectHrefSingleUnsettable
	xsfkObjectHrefManyUnsettable
	xsfkObjectElementSingle
	xsfkObjectElementSingleUnsettable
	xsfkObjectElementMany
	xsfkObjectElementIDRefSingle
	xsfkObjectElementIDRefSingleUnsettable
	xsfkObjectElementIDRefMany
	xsfkAttributeFeatureMap
	xsfkElementFeatureMap
	xsfkObjectAttributeSingle
	xsfkObjectAttributeMany
	xsfkObjectAttributeIDRefSingle
	xsfkObjectAttributeIDRefMany
	xsfkDataTypeAttributeMany
)

// EncoderHooks are the methods of an encoder that an encoder embedding Encoder (as the XMI one)
// can override: Encoder calls them on the object set with SetInterfaces.
type EncoderHooks interface {
	SaveNamespaces()
}

// TopObjectsEncoderHook is a hook an encoder embedding Encoder may add (the XMI one does): the
// name of the element that holds the roots of a resource with several roots, as EMF's
// XMISaveImpl.writeTopObjects writes them in xmi:XMI. Without it, the document holds the first
// root only, as EMF's XMLSaveImpl writes it, and the resource gets a warning.
type TopObjectsEncoderHook interface {
	TopObjectsElement() string
}

type Encoder struct {
	interfaces       any
	w                io.Writer
	resource         ecore.EResource
	roots            ecore.EList
	prefixesToURI    map[string]string
	uriToPrefixes    map[string][]string
	packages         map[ecore.EPackage]string
	featureKinds     map[ecore.EStructuralFeature]xmlSaveFeatureKind
	extendedMetaData *ExtendedMetaData
	str              *xmlString
	errorFn          func(diagnostic ecore.EDiagnostic)
	idAttributeName  string
	xmlVersion       string
	encoding         string
	documentType     string
	keepDefaults     bool
	useEncodedStyle  bool
	// the schemas of the document, from OPTION_SCHEMA_LOCATION or its document root: written as
	// xsi:schemaLocation, and xsi:noNamespaceSchemaLocation for the namespace ""
	schemaLocations    []schemaLocation
	hasSchemaLocations bool // OPTION_SCHEMA_LOCATION is a map: the document root is not read
	// OPTION_SCHEMA_LOCATION is true: the location of each package of the document is written
	declareSchemaLocation bool
	// rootPackage is the package of the top object: the package of the schema without namespace
	rootPackage ecore.EPackage
	// noNamespace is set by a schema without namespace: the names of the packages that are not
	// qualified (ExtendedMetaData.IsQualified) are written without namespace
	noNamespace bool
	// topObject is the object EncodeObject encodes when it is in no resource: the references to
	// its tree are written as if it were the root of the resource
	topObject ecore.EObject
	// mixedClasses are the classes whose objects were saved with both a text and child
	// elements: the save warns once per class (audit F14)
	mixedClasses map[ecore.EClass]struct{}
}

// schemaLocation is the location of the schema of a namespace, "" for a schema without namespace.
type schemaLocation struct {
	namespace string
	location  string
}

func NewEncoder(resource ecore.EResource, w io.Writer, options map[string]any) *Encoder {
	s := new(Encoder)
	s.interfaces = s
	s.resource = resource
	s.w = w
	s.xmlVersion = "1.0"
	s.encoding = "UTF-8"
	s.str = newXmlString()
	s.packages = make(map[ecore.EPackage]string)
	s.uriToPrefixes = make(map[string][]string)
	s.prefixesToURI = make(map[string]string)
	s.featureKinds = make(map[ecore.EStructuralFeature]xmlSaveFeatureKind)
	if options != nil {
		s.idAttributeName, _ = options[OPTION_ID_ATTRIBUTE_NAME].(string)
		s.roots, _ = options[OPTION_ROOT_OBJECTS].(ecore.EList)
		s.useEncodedStyle = options[OPTION_USE_ENCODED_ATTRIBUTE_STYLE] == true
		s.keepDefaults = options[OPTION_KEEP_DEFAULTS] == true
		if encoding, _ := options[OPTION_ENCODING].(string); encoding != "" {
			s.encoding = encoding
		}
		if lineWidth, isInt := options[OPTION_LINE_WIDTH].(int); isInt && lineWidth > 0 {
			s.str.lineWidth = lineWidth
		}
		if extendedMetaData := options[OPTION_EXTENDED_META_DATA]; extendedMetaData != nil {
			s.extendedMetaData = extendedMetaData.(*ExtendedMetaData)
		}
		switch locations := options[OPTION_SCHEMA_LOCATION].(type) {
		case bool:
			s.declareSchemaLocation = locations
		case map[string]string:
			s.hasSchemaLocations = true
			for _, namespace := range slices.Sorted(maps.Keys(locations)) {
				s.schemaLocations = append(s.schemaLocations, schemaLocation{namespace, locations[namespace]})
			}
		}
	}
	if s.extendedMetaData == nil {
		s.extendedMetaData = NewExtendedMetaData()
	}
	return s
}

// SetEncoding sets the encoding the document is written in, an IANA name, UTF-8 by default, as
// OPTION_ENCODING does.
func (s *Encoder) SetEncoding(encoding string) {
	s.encoding = encoding
}

// SetDocumentType sets the document type declaration written after the XML declaration, <!DOCTYPE
// TS>, none by default.
func (s *Encoder) SetDocumentType(documentType string) {
	s.documentType = documentType
}

func (s *Encoder) SetXMLVersion(xmlVersion string) {
	s.xmlVersion = xmlVersion
}

func (s *Encoder) EncodeResource() {
	s.errorFn = func(diagnostic ecore.EDiagnostic) {
		s.resource.GetErrors().Add(diagnostic)
	}
	contents := s.roots
	if contents == nil {
		contents = s.resource.GetContents()
	}
	if contents.Empty() {
		return
	}
	if size := contents.Size(); size > 1 {
		if hook, _ := s.interfaces.(TopObjectsEncoderHook); hook != nil && hook.TopObjectsElement() != "" {
			s.encodeTopObjects(hook.TopObjectsElement(), contents)
			return
		}
		s.resource.GetWarnings().Add(ecore.NewEDiagnosticImpl(
			fmt.Sprintf("The resource has %d root objects: an XML document holds the first one only", size), s.location(), 0, 0))
	}
	s.encodeTopObject(contents.Get(0).(ecore.EObject))
}

// encodeTopObjects writes every root of contents in the element name, as EMF's
// XMISaveImpl.writeTopObjects: the namespaces are declared on that element
func (s *Encoder) encodeTopObjects(name string, contents ecore.EList) {
	s.saveHeader()
	s.rootPackage = contents.Get(0).(ecore.EObject).EClass().GetEPackage()
	s.str.startElement(name)
	for it := contents.Iterator(); it.HasNext(); {
		s.saveTopObject(it.Next().(ecore.EObject))
	}
	s.str.endElement()
	s.saveDocument()
}

func (s *Encoder) EncodeObject(eObject ecore.EObject) (err error) {
	s.errorFn = func(diagnostic ecore.EDiagnostic) {
		if err == nil {
			err = diagnostic
		}
	}
	if eObject.EResource() == nil {
		s.topObject = eObject
	}
	s.encodeTopObject(eObject)
	return
}

func (s *Encoder) encodeTopObject(eObject ecore.EObject) {
	s.saveHeader()
	s.rootPackage = eObject.EClass().GetEPackage()

	// initialize prefixes if any in top
	if s.extendedMetaData != nil {
		eClass := eObject.EClass()
		// Read only when set: reading the map builds it on the object. The option names the
		// schemas instead.
		if eSchemaLocationFeature := s.extendedMetaData.GetXSISchemaLocationMapFeature(eClass); eSchemaLocationFeature != nil && !s.hasSchemaLocations && eObject.EIsSet(eSchemaLocationFeature) {
			for it := eObject.EGet(eSchemaLocationFeature).(ecore.EMap).Iterator(); it.HasNext(); {
				entry := it.Next().(ecore.EMapEntry)
				namespace, _ := entry.GetKey().(string)
				location, _ := entry.GetValue().(string)
				s.schemaLocations = append(s.schemaLocations, schemaLocation{namespace, location})
			}
		}
		for _, l := range s.schemaLocations {
			s.noNamespace = s.noNamespace || l.namespace == ""
		}
		// after the schemas: the namespace of a package written without namespace is not declared
		if ePrefixMapFeature := s.extendedMetaData.GetXMLNSPrefixMapFeature(eClass); ePrefixMapFeature != nil {
			m := eObject.EGet(ePrefixMapFeature).(ecore.EMap)
			s.setPrefixToNamespace(m)
		}
	}

	// no document when the top object writes no element: its namespaces would follow the header
	if s.saveTopObject(eObject) {
		s.saveDocument()
	}
}

// saveDocument declares the namespaces on the first element and writes the document
func (s *Encoder) saveDocument() {
	s.str.resetToFirstElementMark()
	s.interfaces.(EncoderHooks).SaveNamespaces()

	// write result
	if err := writeEncoded(s.w, s.encoding, s.str); err != nil {
		s.error(ecore.NewEDiagnosticImpl(err.Error(), s.location(), 0, 0))
	}
}

func (s *Encoder) saveHeader() {
	s.str.add(fmt.Sprintf("<?xml version=\"%v\" encoding=\"%v\"?>", s.xmlVersion, s.encoding))
	s.str.addLine()
	if s.documentType != "" {
		s.str.add(s.documentType)
		s.str.addLine()
	}
}

// saveTopObject writes eObject as a top element and returns whether it wrote one
func (s *Encoder) saveTopObject(eObject ecore.EObject) bool {
	eClass := eObject.EClass()
	if s.extendedMetaData == nil || s.extendedMetaData.GetDocumentRoot(eClass.GetEPackage()) != eClass {
		var name string
		if rootFeature := s.getRootFeature(eClass); rootFeature != nil {
			name = s.getFeatureQName(rootFeature)
		} else {
			name = s.getClassQName(eClass)
		}
		s.str.startElement(name)
		s.saveElementID(eObject)
		s.saveFeatures(eObject, false)
	} else {
		if !s.hasRootElement(eObject) {
			// nothing to write: no document, where "/>" was written (audit F17)
			s.error(ecore.NewEDiagnosticImpl("The document root of class "+eClass.GetName()+" holds no root element", s.location(), 0, 0))
			return false
		}
		s.str.startElement("")
		s.saveFeatures(eObject, false)
	}
	return true
}

// isDocumentRootFeature returns whether f is a feature of the document root of its package: a root
// element of the documents of the package.
func (s *Encoder) isDocumentRootFeature(f ecore.EStructuralFeature) bool {
	eClass := f.GetEContainingClass()
	return s.extendedMetaData != nil && eClass != nil && s.extendedMetaData.GetDocumentRoot(eClass.GetEPackage()) == eClass
}

// hasRootElement returns whether the document root eObject has a feature to write as the root
// element of the document: a feature to save, with a value (a nil single value writes nothing), that
// is not a kind="attribute" feature, a global attribute of the schema.
func (s *Encoder) hasRootElement(eObject ecore.EObject) bool {
	for it := eObject.EClass().GetEAllStructuralFeatures().Iterator(); it.HasNext(); {
		eFeature := it.Next().(ecore.EStructuralFeature)
		if s.getSaveFeatureKind(eFeature) != xsfkTransient && s.shouldSaveFeature(eObject, eFeature) &&
			(eFeature.IsMany() || eObject.EGet(eFeature) != nil) && s.extendedMetaData.GetFeatureKind(eFeature) != "attribute" {
			return true
		}
	}
	return false
}

func (s *Encoder) getRootFeature(eClassifier ecore.EClassifier) ecore.EStructuralFeature {
	if s.extendedMetaData != nil {
		// the classifiers searched already: the first super types may lead to a cycle, in an
		// invalid model
		var searched []ecore.EClassifier
		for eClassifier != nil && !slices.Contains(searched, eClassifier) {
			searched = append(searched, eClassifier)
			if eClass := s.extendedMetaData.GetDocumentRoot(eClassifier.GetEPackage()); eClass != nil {
				for it := eClass.GetEStructuralFeatures().Iterator(); it.HasNext(); {
					eFeature := it.Next().(ecore.EStructuralFeature)
					if eFeature.GetEType() == eClassifier && eFeature.IsChangeable() {
						return eFeature
					}
				}
			}
			if eClass, _ := eClassifier.(ecore.EClass); eClass != nil {
				eSuperTypes := eClass.GetESuperTypes()
				if eSuperTypes.Empty() {
					eClassifier = nil
				} else {
					eClassifier = eSuperTypes.Get(0).(ecore.EClass)
				}
			} else {
				eClassifier = nil
			}
		}
	}
	return nil
}

func (s *Encoder) SaveNamespaces() {
	prefixes := make([]string, 0, len(s.prefixesToURI))
	for prefix := range s.prefixesToURI {
		prefixes = append(prefixes, prefix)
	}
	sort.Strings(prefixes)
	for _, prefix := range prefixes {
		attribute := "xmlns"
		if len(prefix) > 0 {
			attribute += ":" + prefix
		}
		s.str.addAttribute(attribute, s.attributeValue(s.prefixesToURI[prefix]))
	}
	// The schemas of the document, as EMF writes them: the schema without namespace as
	// xsi:noNamespaceSchemaLocation. A schema without namespace and without location writes none,
	// and only makes the document a document without namespace.
	if s.declareSchemaLocation {
		s.addPackageSchemaLocations()
	}
	var pairs []string
	noNamespaceLocation := ""
	for _, l := range s.schemaLocations {
		if l.namespace == "" {
			noNamespaceLocation = l.location
		} else {
			pairs = append(pairs, l.namespace, l.location)
		}
	}
	if len(pairs) > 0 || noNamespaceLocation != "" {
		if _, ok := s.prefixesToURI["xsi"]; !ok {
			s.str.addAttribute("xmlns:xsi", "http://www.w3.org/2001/XMLSchema-instance")
		}
	}
	if len(pairs) > 0 {
		s.str.addAttribute("xsi:schemaLocation", s.attributeValue(strings.Join(pairs, " ")))
	}
	if noNamespaceLocation != "" {
		s.str.addAttribute("xsi:noNamespaceSchemaLocation", s.attributeValue(noNamespaceLocation))
	}
}

// addPackageSchemaLocations adds the location of each package of the document, for
// OPTION_SCHEMA_LOCATION true, as EMF does: the uri of the resource of the package, relative to the
// resource saved, its fragment kept unless it is the root. A package without resource, or registered
// at its namespace, as a generated package is, has none. The schemas the document names already are
// kept, and those named without location are given one. A package written without namespace is the
// schema without namespace when it is the package of the top object.
func (s *Encoder) addPackageSchemaLocations() {
	known := map[string]int{}
	for i, l := range s.schemaLocations {
		known[l.namespace] = i
	}
	for _, ePackage := range slices.SortedFunc(maps.Keys(s.packages), func(a, b ecore.EPackage) int {
		return strings.Compare(a.GetNsURI(), b.GetNsURI())
	}) {
		namespace := ePackage.GetNsURI()
		if s.isUnqualified(ePackage) {
			if ePackage != s.rootPackage {
				continue
			}
			namespace = ""
		}
		i, isKnown := known[namespace]
		if isKnown && s.schemaLocations[i].location != "" {
			continue
		}
		resource := ePackage.EResource()
		if resource == nil || resource.GetURI() == nil {
			continue
		}
		location := resource.GetURI()
		if fragment := resource.GetURIFragment(ePackage); fragment != "/" {
			location = s.getResourceHRef(resource, ePackage)
		}
		if location.String() == ePackage.GetNsURI() {
			continue
		}
		if s.resource != nil && s.resource.GetURI() != nil {
			location = s.resource.GetURI().Relativize(location)
		}
		if isKnown {
			s.schemaLocations[i].location = location.String()
		} else {
			known[namespace] = len(s.schemaLocations)
			s.schemaLocations = append(s.schemaLocations, schemaLocation{namespace, location.String()})
		}
	}
}

func (s *Encoder) saveElementID(eObject ecore.EObject) {
	if idManager := s.resource.GetObjectIDManager(); len(s.idAttributeName) > 0 && idManager != nil {
		if id := idManager.GetID(eObject); id != nil {
			s.str.addAttribute(s.idAttributeName, s.attributeValue(fmt.Sprintf("%v", id)))
		}
	}
}

func (s *Encoder) saveFeatures(eObject ecore.EObject, attributesOnly bool) bool {
	eClass := eObject.EClass()
	eAllFeatures := eClass.GetEAllStructuralFeatures()
	var elementFeatures []int
	elementCount := 0
	i := 0
	for it := eAllFeatures.Iterator(); it.HasNext(); i++ {
		// current feature
		eFeature := it.Next().(ecore.EStructuralFeature)
		// compute feature kind
		kind, ok := s.featureKinds[eFeature]
		if !ok {
			kind = s.getSaveFeatureKind(eFeature)
			s.featureKinds[eFeature] = kind
		}

		if kind != xsfkTransient && s.shouldSaveFeature(eObject, eFeature) {
			switch kind {
			case xsfkDataTypeSingle:
				s.saveDataTypeSingle(eObject, eFeature)
				continue
			case xsfkObjectAttributeSingle:
				// An attribute reference: a full href across resources, an IDREF otherwise.
				switch s.getSaveResourceKindSingle(eObject, eFeature) {
				case cross:
					s.saveEObjectSingle(eObject, eFeature)
				case same:
					s.saveIDRefSingle(eObject, eFeature)
				}
				continue
			case xsfkObjectAttributeMany:
				switch s.getSaveResourceKindMany(eObject, eFeature) {
				case cross:
					s.saveEObjectMany(eObject, eFeature)
				case same:
					s.saveIDRefMany(eObject, eFeature)
				}
				continue
			case xsfkDataTypeSingleNillable:
				if !s.isNil(eObject, eFeature) {
					s.saveDataTypeSingle(eObject, eFeature)
					continue
				}
			case xsfkObjectContainManyUnsettable:
				fallthrough
			case xsfkDataTypeMany:
				if s.isEmpty(eObject, eFeature) {
					s.saveManyEmpty(eObject, eFeature)
					continue
				}
			case xsfkObjectContainSingleUnsettable:
			case xsfkObjectContainSingle:
			case xsfkObjectContainMany:
			case xsfkDataTypeContentSingle:
			case xsfkDataTypeElementSingle:
			case xsfkObjectHrefSingleUnsettable:
				if !s.isNil(eObject, eFeature) {
					switch s.getSaveResourceKindSingle(eObject, eFeature) {
					case cross:
						if s.useEncodedStyle {
							s.saveEncodedHRefSingle(eObject, eFeature)
							continue
						}
					case same:
						s.saveIDRefSingle(eObject, eFeature)
						continue
					default:
						continue
					}
				}
			case xsfkObjectHrefSingle:
				switch s.getSaveResourceKindSingle(eObject, eFeature) {
				case cross:
					if s.useEncodedStyle {
						s.saveEncodedHRefSingle(eObject, eFeature)
						continue
					}
				case same:
					s.saveIDRefSingle(eObject, eFeature)
					continue
				default:
					continue
				}
			case xsfkObjectHrefManyUnsettable:
				if s.isEmpty(eObject, eFeature) {
					s.saveManyEmpty(eObject, eFeature)
					continue
				} else {
					switch s.getSaveResourceKindMany(eObject, eFeature) {
					case cross:
						if s.useEncodedStyle {
							s.saveEncodedHRefMany(eObject, eFeature)
							continue
						}
					case same:
						s.saveIDRefMany(eObject, eFeature)
						continue
					default:
						continue
					}
				}

			case xsfkObjectHrefMany:
				switch s.getSaveResourceKindMany(eObject, eFeature) {
				case cross:
					if s.useEncodedStyle {
						s.saveEncodedHRefMany(eObject, eFeature)
						continue
					}
				case same:
					s.saveIDRefMany(eObject, eFeature)
					continue
				default:
					continue
				}
			default:
				continue
			}
			if attributesOnly {
				continue
			}
			if elementFeatures == nil {
				elementFeatures = make([]int, eAllFeatures.Size())
			}
			elementFeatures[elementCount] = i
			elementCount++
		}
	}
	if elementFeatures == nil {
		s.str.endEmptyElement()
		return false
	}
	var textFeature ecore.EStructuralFeature
	hasChildren := false
	for i := 0; i < elementCount; i++ {
		eFeature := eAllFeatures.Get(elementFeatures[i]).(ecore.EStructuralFeature)
		kind := s.featureKinds[eFeature]
		if kind == xsfkDataTypeContentSingle {
			if s.saveDataTypeContent(eObject, eFeature) {
				textFeature = eFeature
			}
			continue
		}
		hasChildren = true
		switch kind {
		case xsfkDataTypeSingleNillable:
			s.saveNil(eObject, eFeature)
		case xsfkDataTypeMany:
			s.saveDataTypeMany(eObject, eFeature)
		case xsfkObjectContainSingleUnsettable:
			if s.isNil(eObject, eFeature) {
				s.saveNil(eObject, eFeature)
			} else {
				s.saveContainedSingle(eObject, eFeature)
			}
		case xsfkObjectContainSingle:
			s.saveContainedSingle(eObject, eFeature)
		case xsfkDataTypeElementSingle:
			s.saveDataTypeElementSingle(eObject, eFeature)
		case xsfkObjectContainManyUnsettable:
			fallthrough
		case xsfkObjectContainMany:
			s.saveContainedMany(eObject, eFeature)
		case xsfkObjectHrefSingleUnsettable:
			if s.isNil(eObject, eFeature) {
				s.saveNil(eObject, eFeature)
			} else {
				s.saveHRefSingle(eObject, eFeature)
			}
		case xsfkObjectHrefSingle:
			s.saveHRefSingle(eObject, eFeature)
		case xsfkObjectHrefManyUnsettable:
			fallthrough
		case xsfkObjectHrefMany:
			s.saveHRefMany(eObject, eFeature)
		}
	}
	if textFeature != nil && hasChildren {
		s.warnMixedContent(eClass, textFeature)
	}

	s.str.endElement()
	return true
}

// warnMixedContent warns that the objects of eClass are saved with both the text of textFeature
// and child elements: the decoder reads the text of an element without children only, so the
// text does not load back. It warns once per class.
func (s *Encoder) warnMixedContent(eClass ecore.EClass, textFeature ecore.EStructuralFeature) {
	if _, warned := s.mixedClasses[eClass]; warned {
		return
	}
	if s.mixedClasses == nil {
		s.mixedClasses = make(map[ecore.EClass]struct{})
	}
	s.mixedClasses[eClass] = struct{}{}
	s.resource.GetWarnings().Add(ecore.NewEDiagnosticImpl(
		fmt.Sprintf("An object of class %s is saved with both the text of feature %s and child elements: its text does not load back",
			eClass.GetName(), textFeature.GetName()), s.location(), 0, 0))
}

func (s *Encoder) saveDataTypeSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	val := eObject.EGetResolve(eFeature, false)
	str, ok := s.getDataType(val, eFeature, true)
	if ok {
		s.str.addAttribute(s.getFeatureQName(eFeature), s.attributeValue(str))
	}
}

// saveDataTypeElementSingle writes a kind="element" scalar attribute as a child element.
func (s *Encoder) saveDataTypeElementSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	val := eObject.EGetResolve(eFeature, false)
	str, ok := s.getDataType(val, eFeature, true)
	if ok {
		s.str.addContent(s.getFeatureQName(eFeature), s.contentValue(str))
	}
}

// saveDataTypeContent writes a kind="simple" feature as the element's text, and returns whether
// it wrote one.
func (s *Encoder) saveDataTypeContent(eObject ecore.EObject, eFeature ecore.EStructuralFeature) bool {
	val := eObject.EGetResolve(eFeature, false)
	str, ok := s.getDataType(val, eFeature, true)
	if ok {
		s.str.addContentValue(s.contentValue(str))
	}
	return ok
}

func (s *Encoder) saveDataTypeMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	l := eObject.EGetResolve(eFeature, false).(ecore.EList)
	d := eFeature.GetEType().(ecore.EDataType)
	p := d.GetEPackage()
	f := p.GetEFactoryInstance()
	name := s.getFeatureQName(eFeature)
	for it := l.Iterator(); it.HasNext(); {
		value := it.Next()
		if value == nil {
			s.str.startElement(name)
			s.str.addAttribute("xsi:nil", "true")
			s.str.endEmptyElement()
			s.uriToPrefixes[xsiURI] = []string{xsiNS}
			s.prefixesToURI[xsiNS] = xsiURI
		} else {
			str := convertToString(f, d, value)
			s.str.addContent(name, s.contentValue(str))
		}
	}
}

func (s *Encoder) saveManyEmpty(_ ecore.EObject, eFeature ecore.EStructuralFeature) {
	s.str.addAttribute(s.getFeatureQName(eFeature), "")
}

func (s *Encoder) saveEObjectSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	value, _ := eObject.EGetResolve(eFeature, false).(ecore.EObject)
	if value != nil {
		id := s.getHRef(value)
		s.str.addAttribute(s.getFeatureQName(eFeature), s.attributeValue(id))
	}
}

func (s *Encoder) saveEObjectMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	s.saveRefsAttribute(eObject, eFeature, s.getHRef)
}

// saveNil writes the xsi:nil element of eFeature, and declares the xsi prefix it uses, as EMF's
// XMLSaveImpl.saveNil sets declareXSI.
func (s *Encoder) saveNil(_ ecore.EObject, eFeature ecore.EStructuralFeature) {
	s.str.addNil(s.getFeatureQName(eFeature))
	s.uriToPrefixes[xsiURI] = []string{xsiNS}
	s.prefixesToURI[xsiNS] = xsiURI
}

func (s *Encoder) saveContainedSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	value, _ := eObject.EGetResolve(eFeature, false).(ecore.EObjectInternal)
	if value != nil {
		s.saveEObjectInternal(value, eFeature)
	}
}

func (s *Encoder) saveContainedMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	l := eObject.EGetResolve(eFeature, false).(ecore.EList)
	for it := l.Iterator(); it.HasNext(); {
		value, _ := it.Next().(ecore.EObjectInternal)
		if value != nil {
			s.saveEObjectInternal(value, eFeature)
		}
	}
}

func (s *Encoder) saveEObjectInternal(o ecore.EObjectInternal, f ecore.EStructuralFeature) {
	if o.EInternalResource() != nil || o.EIsProxy() {
		s.saveHRef(o, f)
	} else {
		s.saveEObject(o, f)
	}
}

func (s *Encoder) saveEObject(o ecore.EObject, f ecore.EStructuralFeature) {
	s.str.startElement(s.getFeatureQName(f))
	eClass := o.EClass()
	eType := f.GetEType()
	if eType != eClass {
		s.saveTypeAttribute(eClass)
	}
	s.saveElementID(o)
	s.saveFeatures(o, false)
}

func (s *Encoder) saveTypeAttribute(eClass ecore.EClass) {
	s.str.addAttribute("xsi:type", s.getClassQName(eClass))
	s.uriToPrefixes[xsiURI] = []string{xsiNS}
	s.prefixesToURI[xsiNS] = xsiURI
}

func (s *Encoder) saveHRefSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	value, _ := eObject.EGetResolve(eFeature, false).(ecore.EObject)
	if value != nil {
		s.saveHRef(value, eFeature)
	}
}

func (s *Encoder) saveHRefMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	l := eObject.EGetResolve(eFeature, false).(ecore.EList)
	for it := l.Iterator(); it.HasNext(); {
		value, _ := it.Next().(ecore.EObject)
		if value != nil {
			s.saveHRef(value, eFeature)
		}
	}
}

func (s *Encoder) saveHRef(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	href := s.getHRef(eObject)
	if href != "" {
		s.str.startElement(s.getFeatureQName(eFeature))
		eClass := eObject.EClass()
		eType, _ := eFeature.GetEType().(ecore.EClass)
		if eType != eClass && eType != nil && eType.IsAbstract() {
			s.saveTypeAttribute(eClass)
		}
		s.str.addAttribute("href", s.attributeValue(href))
		s.str.endEmptyElement()
	}
}

// saveEncodedHRefSingle saves a cross resource reference in the encoded attribute style, as EMF
// does for .ecore files: eType="ecore:EClass other.ecore#//X"
func (s *Encoder) saveEncodedHRefSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	value, _ := eObject.EGetResolve(eFeature, false).(ecore.EObject)
	if value != nil {
		if href := s.getEncodedHRef(value, eFeature); href != "" {
			s.str.addAttribute(s.getFeatureQName(eFeature), s.attributeValue(href))
		}
	}
}

func (s *Encoder) saveEncodedHRefMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	s.saveRefsAttribute(eObject, eFeature, func(value ecore.EObject) string {
		return s.getEncodedHRef(value, eFeature)
	})
}

// getEncodedHRef is the href of eObject prefixed with the qualified name of its class when the
// type of eFeature does not tell it, as the xsi:type of an href element would be.
func (s *Encoder) getEncodedHRef(eObject ecore.EObject, eFeature ecore.EStructuralFeature) string {
	href := s.getHRef(eObject)
	if href != "" {
		eClass := eObject.EClass()
		eType, _ := eFeature.GetEType().(ecore.EClass)
		if eType != eClass && eType != nil && eType.IsAbstract() {
			return s.getClassQName(eClass) + " " + href
		}
	}
	return href
}

func (s *Encoder) saveIDRefSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	value, _ := eObject.EGetResolve(eFeature, false).(ecore.EObject)
	if value != nil {
		id := s.getIDRef(value)
		if id != "" {
			s.str.addAttribute(s.getFeatureQName(eFeature), s.attributeValue(id))
		}
	}
}

func (s *Encoder) saveIDRefMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) {
	s.saveRefsAttribute(eObject, eFeature, s.getIDRef)
}

// saveRefsAttribute saves the references of a many feature as an attribute of their space
// separated ids, nothing if an id is missing. The nil elements are skipped.
func (s *Encoder) saveRefsAttribute(eObject ecore.EObject, eFeature ecore.EStructuralFeature, getID func(ecore.EObject) string) {
	l := eObject.EGetResolve(eFeature, false).(ecore.EList)
	var buffer strings.Builder
	for it := l.Iterator(); it.HasNext(); {
		value, _ := it.Next().(ecore.EObject)
		if value == nil {
			continue
		}
		id := getID(value)
		if id == "" {
			return
		}
		if buffer.Len() > 0 {
			buffer.WriteString(" ")
		}
		buffer.WriteString(id)
	}
	if buffer.Len() > 0 {
		s.str.addAttribute(s.getFeatureQName(eFeature), s.attributeValue(buffer.String()))
	}
}

func (s *Encoder) isNil(eObject ecore.EObject, eFeature ecore.EStructuralFeature) bool {
	return eObject.EGetResolve(eFeature, false) == nil
}

func (s *Encoder) isEmpty(eObject ecore.EObject, eFeature ecore.EStructuralFeature) bool {
	return eObject.EGetResolve(eFeature, false).(ecore.EList).Empty()
}

func (s *Encoder) shouldSaveFeature(o ecore.EObject, f ecore.EStructuralFeature) bool {
	return o.EIsSet(f) || (s.keepDefaults && f.GetDefaultValueLiteral() != "")
}

func (s *Encoder) getSaveFeatureKind(f ecore.EStructuralFeature) xmlSaveFeatureKind {
	if f.IsTransient() {
		return xsfkTransient
	}

	isMany := f.IsMany()
	isUnsettable := f.IsUnsettable()

	if r, _ := f.(ecore.EReference); r != nil {
		if r.IsContainment() {
			if isMany {
				if isUnsettable {
					return xsfkObjectContainManyUnsettable
				} else {
					return xsfkObjectContainMany
				}
			} else {
				if isUnsettable {
					return xsfkObjectContainSingleUnsettable
				} else {
					return xsfkObjectContainSingle
				}
			}
		}
		opposite := r.GetEOpposite()
		if opposite != nil && opposite.IsContainment() {
			return xsfkTransient
		}
		// A kind="attribute" reference is an attribute, as the decoder reads it.
		if s.extendedMetaData != nil && s.extendedMetaData.GetFeatureKind(f) == "attribute" && !s.isDocumentRootFeature(f) {
			if isMany {
				return xsfkObjectAttributeMany
			}
			return xsfkObjectAttributeSingle
		}
		if isMany {
			if isUnsettable {
				return xsfkObjectHrefManyUnsettable
			} else {
				return xsfkObjectHrefMany
			}
		} else {
			if isUnsettable {
				return xsfkObjectHrefSingleUnsettable
			} else {
				return xsfkObjectHrefSingle
			}
		}
	} else {
		// Attribute
		d := f.GetEType().(ecore.EDataType)
		if !d.IsSerializable() {
			return xsfkTransient
		}
		// A data type feature of a document root is a root element of simple type, as the decoder
		// reads it: the document root has no element to hold an attribute or a text (audit F17).
		// A kind="attribute" feature, a global attribute of the schema, is not one.
		if !isMany && s.isDocumentRootFeature(f) && s.extendedMetaData.GetFeatureKind(f) != "attribute" {
			return xsfkDataTypeElementSingle
		}
		// A kind="simple" attribute is the element text, not an attribute.
		if !isMany && s.extendedMetaData != nil && s.extendedMetaData.GetFeatureKind(f) == "simple" {
			return xsfkDataTypeContentSingle
		}
		// A kind="element" scalar attribute is a child element, as the decoder reads it.
		if !isMany && s.extendedMetaData != nil && s.extendedMetaData.GetFeatureKind(f) == "element" {
			return xsfkDataTypeElementSingle
		}
		if isMany {
			return xsfkDataTypeMany
		}
		if isUnsettable {
			return xsfkDataTypeSingleNillable
		}
		return xsfkDataTypeSingle

	}

}

const (
	skip  = iota
	same  = iota
	cross = iota
)

func (s *Encoder) getSaveResourceKindSingle(eObject ecore.EObject, eFeature ecore.EStructuralFeature) int {
	value, _ := eObject.EGetResolve(eFeature, false).(ecore.EObjectInternal)
	if value == nil {
		return skip
	} else if value.EIsProxy() {
		return cross
	} else {
		resource := value.EResource()
		if resource == s.resource || resource == nil {
			return same
		}
		return cross
	}
}

func (s *Encoder) getSaveResourceKindMany(eObject ecore.EObject, eFeature ecore.EStructuralFeature) int {
	list, _ := eObject.EGetResolve(eFeature, false).(ecore.EList)
	if list == nil || list.Empty() {
		return skip
	}
	for it := list.Iterator(); it.HasNext(); {
		o, _ := it.Next().(ecore.EObjectInternal)
		if o == nil {
			return skip
		} else if o.EIsProxy() {
			return cross
		} else {
			r := o.EResource()
			if r != nil && r != s.resource {
				return cross
			}
		}

	}
	return same
}

func (s *Encoder) getClassQName(eClass ecore.EClass) string {
	return s.getElementQName(eClass.GetEPackage(), s.getXmlName(eClass), false)
}

func (s *Encoder) getFeatureQName(eFeature ecore.EStructuralFeature) string {
	if s.extendedMetaData != nil {
		name := s.extendedMetaData.GetName(eFeature)
		namespace := s.extendedMetaData.GetNamespace(eFeature)
		if namespace == "" {
			// a feature without namespace, as an attribute is by default, is not qualified, even when
			// a package is registered for documents without namespace
			return name
		}
		ePackage := s.getPackageForSpace(namespace)
		if ePackage != nil {
			return s.getElementQName(ePackage, name, false)
		} else {
			return name
		}
	} else {
		return eFeature.GetName()
	}
}

func (s *Encoder) getElementQName(ePackage ecore.EPackage, name string, mustHavePrefix bool) string {
	nsPrefix := s.getPrefix(ePackage, mustHavePrefix)
	if nsPrefix == "" {
		return name
	} else if len(name) == 0 {
		return nsPrefix
	} else {
		return nsPrefix + ":" + name
	}
}

func (s *Encoder) getXmlName(eElement ecore.ENamedElement) string {
	if s.extendedMetaData != nil {
		return s.extendedMetaData.GetName(eElement)
	}
	return eElement.GetName()
}

func (s *Encoder) getPrefix(ePackage ecore.EPackage, mustHavePrefix bool) string {
	nsPrefix, ok := s.packages[ePackage]
	if !ok {
		if s.isUnqualified(ePackage) {
			s.packages[ePackage] = ""
			return ""
		}
		nsURI := ePackage.GetNsURI()
		found := false
		prefixes := s.uriToPrefixes[nsURI]
		for _, prefix := range prefixes {
			nsPrefix = prefix
			if !mustHavePrefix || len(nsPrefix) > 0 {
				found = true
				break
			}
		}
		if !found {
			nsPrefix = ePackage.GetNsPrefix()
			if len(nsPrefix) == 0 && mustHavePrefix {
				nsPrefix = "_"
			}

			if uri, exists := s.prefixesToURI[nsPrefix]; exists && uri != nsURI {
				index := 1
				for _, exists = s.prefixesToURI[nsPrefix+"_"+fmt.Sprintf("%d", index)]; exists; _, exists = s.prefixesToURI[nsPrefix+"_"+fmt.Sprintf("%d", index)] {
					index++
				}
				nsPrefix += "_" + fmt.Sprintf("%d", index)
			}
			s.prefixesToURI[nsPrefix] = nsURI
		}

		s.packages[ePackage] = nsPrefix
	}
	return nsPrefix
}

// isUnqualified returns whether the names of a package are written without namespace: in a
// document without namespace, those of a package that is not qualified.
func (s *Encoder) isUnqualified(ePackage ecore.EPackage) bool {
	return s.noNamespace && s.extendedMetaData != nil && !s.extendedMetaData.IsQualified(ePackage)
}

func (s *Encoder) setPrefixToNamespace(prefixToNamespaceMap ecore.EMap) {
	for it := prefixToNamespaceMap.Iterator(); it.HasNext(); {
		entry := it.Next().(ecore.EMapEntry)
		prefix := entry.GetKey().(string)
		nsURI := entry.GetValue().(string)
		ePackage := s.getPackageForSpace(nsURI)
		if ePackage != nil && s.isUnqualified(ePackage) {
			continue
		}
		if ePackage != nil {
			s.packages[ePackage] = prefix
		}
		s.prefixesToURI[prefix] = nsURI
		s.uriToPrefixes[nsURI] = append(s.uriToPrefixes[nsURI], prefix)
	}
}

func (s *Encoder) getPackageForSpace(nsURI string) ecore.EPackage {
	packageRegistry := ecore.GetPackageRegistry()
	if s.resource.GetResourceSet() != nil {
		packageRegistry = s.resource.GetResourceSet().GetPackageRegistry()
	}
	return packageRegistry.GetPackage(nsURI)
}

func (s *Encoder) getDataType(value any, f ecore.EStructuralFeature, _ bool) (string, bool) {
	if value == nil {
		return "", false
	} else {
		d := f.GetEType().(ecore.EDataType)
		p := d.GetEPackage()
		f := p.GetEFactoryInstance()
		s := convertToString(f, d, value)
		return s, true
	}
}

// convertToString is the lexical form of a data value: the one of its factory, but for the
// infinite and NaN floats, written in the XSD lexical space of xsd:double and xsd:float (INF,
// -INF, NaN) instead of the Go forms (+Inf, -Inf), and for the floats of a magnitude from 1e21
// or under 1e-6, written in the shortest exponent form, as encoding/json does. The decoder reads
// all of them.
func convertToString(eFactory ecore.EFactory, eDataType ecore.EDataType, value any) string {
	var v float64
	bitSize := 64
	switch value := value.(type) {
	case float64:
		v = value
	case float32:
		v, bitSize = float64(value), 32
	default:
		return eFactory.ConvertToString(eDataType, value)
	}
	switch {
	case math.IsInf(v, 1):
		return "INF"
	case math.IsInf(v, -1):
		return "-INF"
	case math.IsNaN(v):
		return "NaN"
	}
	if abs := math.Abs(v); abs != 0 && (abs < 1e-6 || abs >= 1e21) {
		return strconv.FormatFloat(v, 'e', -1, bitSize)
	}
	return eFactory.ConvertToString(eDataType, value)
}

func (s *Encoder) getHRef(eObject ecore.EObject) string {
	eInternal, _ := eObject.(ecore.EObjectInternal)
	if eInternal != nil {
		objectURI := eInternal.EProxyURI()
		if objectURI == nil {
			eOtherResource := eObject.EResource()
			if eOtherResource == nil {
				if s.resource != nil && s.resource.GetObjectIDManager() != nil && s.resource.GetObjectIDManager().GetID(eObject) != nil {
					objectURI = s.getResourceHRef(s.resource, eObject)
				} else {
					s.handleDanglingHREF(eObject)
					return ""
				}
			} else {
				objectURI = s.getResourceHRef(eOtherResource, eObject)
			}
		}
		// a resource without uri writes the uri as it is (audit F13)
		if resourceURI := s.resource.GetURI(); resourceURI != nil {
			objectURI = resourceURI.Relativize(objectURI)
		}
		return objectURI.String()
	}
	return ""
}

func (s *Encoder) getResourceHRef(resource ecore.EResource, object ecore.EObject) *ecore.URI {
	return ecore.NewURIBuilder(resource.GetURI()).SetFragment(resource.GetURIFragment(object)).URI()
}

// getIDRef returns the reference to eObject, an object of the document: its fragment in the
// resource, or in the tree of the top object EncodeObject encodes when that one is in no resource
// (the resource gives "/-1" to an object it does not contain, which could not be read back). An
// object in no resource and out of that tree is a dangling reference: an error of the save, and
// no reference, as EMF's XMLHelperImpl.getURIFragment reports it with handleDanglingHREF (audit F10).
func (s *Encoder) getIDRef(eObject ecore.EObject) string {
	if s.resource == nil {
		return ""
	}
	fragment := s.resource.GetURIFragment(eObject)
	if fragment == "/-1" {
		if topFragment, isInTop := s.getTopObjectFragment(eObject); isInTop {
			return "#" + topFragment
		}
		if eObject.EResource() != s.resource {
			s.handleDanglingHREF(eObject)
			return ""
		}
	}
	return "#" + fragment
}

// getTopObjectFragment returns the fragment of eObject in the tree of the top object, as the
// resource would give it if the top object were its first root, and whether eObject is in that tree
func (s *Encoder) getTopObjectFragment(eObject ecore.EObject) (string, bool) {
	if s.topObject == nil {
		return "", false
	}
	segments := []string{}
	for internal, _ := eObject.(ecore.EObjectInternal); internal != nil; {
		if ecore.EObject(internal) == s.topObject {
			return "/" + strings.Join(append([]string{""}, segments...), "/"), true
		}
		container, _ := internal.EInternalContainer().(ecore.EObjectInternal)
		if container == nil {
			break
		}
		segments = append([]string{container.EURIFragmentSegment(internal.EContainingFeature(), internal)}, segments...)
		internal = container
	}
	return "", false
}

func (s *Encoder) handleDanglingHREF(eObject ecore.EObject) {
	s.error(ecore.NewEDiagnosticImpl(fmt.Sprintf("Object '%p' is not contained in a resource.", eObject), s.location(), 0, 0))
}

func (s *Encoder) error(diagnostic ecore.EDiagnostic) {
	s.errorFn(diagnostic)
}

// attributeValue escapes str as the value of an attribute. A character no XML document can hold
// is an error of the save, as EMF reports it: written as is, it made the document unreadable.
func (s *Encoder) attributeValue(str string) string {
	if message := invalidXMLCharacter(str); message != "" {
		s.error(ecore.NewEDiagnosticImpl(message+" in the attribute value: "+fmt.Sprintf("%q", str), s.location(), 0, 0))
	}
	return escapeAttribute(str)
}

// contentValue escapes str as the content of an element; see attributeValue
func (s *Encoder) contentValue(str string) string {
	if message := invalidXMLCharacter(str); message != "" {
		s.error(ecore.NewEDiagnosticImpl(message+" in the element content: "+fmt.Sprintf("%q", str), s.location(), 0, 0))
	}
	return escapeContent(str)
}

// location is the uri of the resource in the diagnostics, empty for a resource without uri.
func (s *Encoder) location() string {
	if uri := s.resource.GetURI(); uri != nil {
		return uri.String()
	}
	return ""
}

// SetInterfaces sets the object whose EncoderHooks the encoder calls: an encoder embedding
// Encoder sets itself to override them.
func (s *Encoder) SetInterfaces(interfaces any) {
	s.interfaces = interfaces
}

// AddAttribute adds an attribute to the start tag being saved: it is meant to be called from
// SaveNamespaces.
func (s *Encoder) AddAttribute(name string, value string) {
	s.str.addAttribute(name, value)
}

// SetExtendedMetaData sets the extended metadata of the encoder, nil for none.
func (s *Encoder) SetExtendedMetaData(extendedMetaData *ExtendedMetaData) {
	s.extendedMetaData = extendedMetaData
}
