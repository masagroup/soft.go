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
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/masagroup/soft.go/ecore"
)

const (
	href                            = "href"
	typeAttrib                      = "type"
	nilAttrib                       = "nil"
	schemaLocationAttrib            = "schemaLocation"
	noNamespaceSchemaLocationAttrib = "noNamespaceSchemaLocation"
	xsiURI                          = "http://www.w3.org/2001/XMLSchema-instance"
	xsiNS                           = "xsi"
	xmlNS                           = "xmlns"
)

type xmlLoadFeatureKind int

const (
	xlfkSingle xmlLoadFeatureKind = iota
	xlfkMany
	xlfkManyAdd
	xlfkManyMove
	xlfkOther
)

const (
	load_object_type = "object"
	load_error_type  = "error"
)

type xmlReference struct {
	object  ecore.EObject
	feature ecore.EStructuralFeature
	id      string
	pos     int
}

// DecoderHooks are the methods of a decoder that a decoder embedding Decoder (as the XMI one)
// can override: Decoder calls them on the object set with SetInterfaces.
type DecoderHooks interface {
	GetXSIType() string
	HandleAttributes(object ecore.EObject)
}

// TopObjectsDecoderHook is a hook a decoder embedding Decoder may add (the XMI one does): it
// reports whether the top element {space}local holds the roots of the document (xmi:XMI, as EMF's
// XMIHandler reads it). Its children are read as the roots, and the element is no error.
type TopObjectsDecoderHook interface {
	IsTopObjectsElement(space string, local string) bool
}

type Decoder struct {
	resource               ecore.EResource
	interfaces             any
	spacesToFactories      map[string]ecore.EFactory
	attachFn               func(object ecore.EObject)
	errorFn                func(diagnostic ecore.EDiagnostic)
	extendedMetaData       *ExtendedMetaData
	prefixesToURI          map[string]string
	decoder                *xml.Decoder
	textBuilder            *strings.Builder
	namespaces             *xmlNamespaces
	xmlVersion             string
	encoding               string
	documentType           string
	idAttributeName        string
	references             []xmlReference
	attributes             []xml.Attr
	sameDocumentProxies    []ecore.EObject
	notFeatures            []xml.Name
	types                  []any
	objects                []ecore.EObject
	deferred               []ecore.EObject
	elements               []string
	simpleFeatures         map[ecore.EClass]ecore.EStructuralFeature
	isSuppressDocumentRoot bool
	// isDecodeObject tells that DecodeObject decodes the document: its root is in no resource
	isDecodeObject bool
	// objectRoot is the root DecodeObject decodes: the fragment paths of the document are resolved
	// in its tree
	objectRoot ecore.EObject
	// invalidProxy is the object whose href is not a uri, not kept by the element that created it
	invalidProxy ecore.EObject
	// ids are the ids of the objects of the document set by SetObjectID (xmi:id): its references by id
	// resolve with them, without an object id manager
	ids               map[string]ecore.EObject
	isResolveDeferred bool
	// options are the load options of the document: a package it names in xsi:schemaLocation loads
	// with them
	options map[string]any
	// xsiSchemaLocation is the xsi:schemaLocation of the root element as written, recorded in the
	// document root: pairs of a namespace and the location of its schema.
	xsiSchemaLocation string
	// xsiNoNamespaceSchemaLocation is the xsi:noNamespaceSchemaLocation of the root element,
	// recorded in the document root under the namespace "".
	xsiNoNamespaceSchemaLocation string
	// urisToLocations are the locations of the xsi:schemaLocation of the document by namespace, the
	// location of xsi:noNamespaceSchemaLocation under ""
	urisToLocations map[string]*ecore.URI
	// locationErrors are the reasons why the package at the location of a namespace did not load
	locationErrors map[string]string
	// subClasses are the classes of the document given super types: checked for a cycle of super
	// types at its end
	subClasses []ecore.EObject
}

func NewDecoder(resource ecore.EResource, r io.Reader, options map[string]any) *Decoder {
	l := new(Decoder)
	l.interfaces = l
	l.resource = resource
	r, l.encoding = newDocumentReader(r)
	l.decoder = xml.NewDecoder(r)
	l.decoder.CharsetReader = charsetReader(l.encoding)
	l.namespaces = newXMLNamespaces()
	l.prefixesToURI = make(map[string]string)
	l.spacesToFactories = make(map[string]ecore.EFactory)
	l.simpleFeatures = make(map[ecore.EClass]ecore.EStructuralFeature)
	// xsi:nil too: EMF's SAXXMLHandler.handleObjectAttribs sets no feature of an xsi attribute
	l.notFeatures = append(l.notFeatures, xml.Name{Space: xsiURI, Local: typeAttrib}, xml.Name{Space: xsiURI, Local: schemaLocationAttrib}, xml.Name{Space: xsiURI, Local: noNamespaceSchemaLocationAttrib}, xml.Name{Space: xsiURI, Local: nilAttrib})
	l.options = options
	if options != nil {
		l.idAttributeName, _ = options[OPTION_ID_ATTRIBUTE_NAME].(string)
		l.isResolveDeferred = options[OPTION_DEFERRED_REFERENCE_RESOLUTION] == true
		l.isSuppressDocumentRoot = options[OPTION_SUPPRESS_DOCUMENT_ROOT] == true
		if extendedMetaData := options[OPTION_EXTENDED_META_DATA]; extendedMetaData != nil {
			l.extendedMetaData = extendedMetaData.(*ExtendedMetaData)
		}
		if options[OPTION_DEFERRED_ROOT_ATTACHMENT] == true {
			l.deferred = []ecore.EObject{}
		}
	}
	if l.extendedMetaData == nil {
		l.extendedMetaData = NewExtendedMetaData()
	}
	return l
}

func (l *Decoder) GetXMLVersion() string {
	return l.xmlVersion
}

// GetEncoding returns the encoding of the document as its declaration names it, "UTF-16" for one
// in UTF-16 without declaration, "" for none.
func (l *Decoder) GetEncoding() string {
	return l.encoding
}

// GetDocumentType returns the document type declaration of the document as it was written,
// <!DOCTYPE TS>, "" for none.
func (l *Decoder) GetDocumentType() string {
	return l.documentType
}

func (l *Decoder) DecodeResource() {
	l.attachFn = func(object ecore.EObject) {
		l.resource.GetContents().Add(object)
	}
	l.errorFn = func(diagnostic ecore.EDiagnostic) {
		l.resource.GetErrors().Add(diagnostic)
	}
	l.decodeTopObject()
}

// DecodeObject decodes the root of the document, in no resource, and returns it with the first
// error. The fragment paths of the document ("//@books.0", "/0/@books.0") are resolved in the tree
// of that root, as EncodeObject writes them for an object in no resource.
func (l *Decoder) DecodeObject() (eObject ecore.EObject, err error) {
	l.isDecodeObject = true
	l.attachFn = func(o ecore.EObject) {
		if eObject == nil {
			eObject = o
		}
	}
	l.errorFn = func(diagnostic ecore.EDiagnostic) {
		if err == nil {
			err = diagnostic
		}
	}
	l.decodeTopObject()
	return
}

func (l *Decoder) decodeTopObject() {
	for {
		t, tokenErr := l.decoder.Token()
		if tokenErr != nil {
			if tokenErr != io.EOF {
				l.error(l.newDiagnostic(tokenErr.Error()))
			}
			break
		}
		switch t := t.(type) {
		case xml.StartElement:
			l.startElement(t)
		case xml.EndElement:
			l.endElement(t)
		case xml.CharData:
			l.text(string([]byte(t)))
		case xml.Comment:
			l.comment(string([]byte(t)))
		case xml.ProcInst:
			l.processingInstruction(t)
		case xml.Directive:
			l.directive(string([]byte(t)))
		}
	}
}

func (l *Decoder) startElement(e xml.StartElement) {
	l.elements = append(l.elements, e.Name.Local)
	l.setAttributes(e.Attr)
	l.namespaces.pushContext()
	l.handlePrefixMapping()
	if len(l.objects) == 0 {
		l.handleSchemaLocation()
	}
	l.processElement(e.Name.Space, e.Name.Local)
}

func (l *Decoder) endElement(_ xml.EndElement) {
	if len(l.elements) > 0 {
		l.elements = l.elements[:len(l.elements)-1]
	}

	// remove last object
	var eRoot ecore.EObject
	var eObject ecore.EObject
	if len(l.objects) > 0 {
		eRoot = l.objects[0]
		eObject = l.objects[len(l.objects)-1]
		l.objects = l.objects[:len(l.objects)-1]
	}

	// remove last type
	var eType any
	if len(l.types) > 0 {
		eType = l.types[len(l.types)-1]
		l.types = l.types[:len(l.types)-1]
	}
	if l.textBuilder != nil {
		if eType == load_object_type {
			if l.textBuilder.Len() > 0 {
				// Element text is the class's simple content when it has one, else a proxy URI.
				if sf := l.getSimpleFeature(eObject.EClass()); sf != nil {
					l.setFeatureValue(eObject, sf, l.textBuilder.String(), -1)
				} else {
					l.handleProxy(eObject, l.textBuilder.String())
				}
			}
		} else if eType != load_error_type {
			if eObject == nil && len(l.objects) > 0 {
				eObject = l.objects[len(l.objects)-1]
			}
			l.setFeatureValue(eObject, eType.(ecore.EStructuralFeature), l.textBuilder.String(), -1)
		}
	}
	l.textBuilder = nil

	// end of the document
	if len(l.elements) == 0 {
		// attached as the roots that are not deferred: DecodeObject returns its root, not added to
		// the resource (audit F11)
		for _, deferred := range l.deferred {
			l.attachFn(deferred)
		}
		l.handleReferences()
		if err := checkSuperTypes(l.subClasses); err != nil {
			l.error(l.newDiagnostic(err.Error()))
		}
		l.subClasses = nil
		l.recordSchemaLocations(eRoot)
	}

	context := l.namespaces.popContext()
	for _, p := range context {
		delete(l.spacesToFactories, p[1].(string))
	}

}

func (l *Decoder) setAttributes(attributes []xml.Attr) []xml.Attr {
	old := l.attributes
	l.attributes = attributes
	return old
}

func (l *Decoder) GetAttributeValue(uri string, local string) string {
	if l.attributes != nil {
		for _, attr := range l.attributes {
			if attr.Name.Space == uri && attr.Name.Local == local {
				return attr.Value
			}
		}
	}
	return ""
}

func (l *Decoder) GetXSIType() string {
	return l.GetAttributeValue(xsiURI, typeAttrib)
}

func (l *Decoder) handleSchemaLocation() {
	xsiSchemaLocation := l.GetAttributeValue(xsiURI, schemaLocationAttrib)
	if len(xsiSchemaLocation) > 0 {
		l.handleXSISchemaLocation(xsiSchemaLocation)
	}

	xsiNoNamespaceSchemaLocation := l.GetAttributeValue(xsiURI, noNamespaceSchemaLocationAttrib)
	if len(xsiNoNamespaceSchemaLocation) > 0 {
		l.handleXSINoNamespaceSchemaLocation(xsiNoNamespaceSchemaLocation)
	}
}

// handleXSISchemaLocation records the locations of xsi:schemaLocation, pairs of a namespace and a
// location, a relative location resolved against the uri of the resource. The package of a namespace
// loads from its location when the package registry does not know it (see getPackageFromLocation).
func (l *Decoder) handleXSISchemaLocation(loc string) {
	l.xsiSchemaLocation = loc
	fields := strings.Fields(loc)
	for i := 0; i+1 < len(fields); i += 2 {
		l.putLocation(fields[i], fields[i+1])
	}
}

// handleXSINoNamespaceSchemaLocation records the location of the elements without namespace.
func (l *Decoder) handleXSINoNamespaceSchemaLocation(loc string) {
	l.xsiNoNamespaceSchemaLocation = strings.TrimSpace(loc)
	l.putLocation("", strings.TrimSpace(loc))
}

func (l *Decoder) putLocation(space, location string) {
	uri, err := ecore.ParseURI(location)
	if err != nil {
		return
	}
	if resourceURI := l.resource.GetURI(); resourceURI != nil && !uri.IsAbsolute() {
		uri = resourceURI.Resolve(uri)
	}
	if l.urisToLocations == nil {
		l.urisToLocations = map[string]*ecore.URI{}
	}
	l.urisToLocations[space] = uri
}

func (l *Decoder) handlePrefixMapping() {
	if l.attributes != nil {
		for _, attr := range l.attributes {
			if attr.Name.Space == xmlNS {
				l.startPrefixMapping(attr.Name.Local, attr.Value)
			} else if attr.Name.Space == "" && attr.Name.Local == xmlNS {
				l.startPrefixMapping("", attr.Value)
			}
		}
	}
}

func (l *Decoder) startPrefixMapping(prefix string, uri string) {
	l.namespaces.declarePrefix(prefix, uri)
	if _, exists := l.prefixesToURI[prefix]; exists {
		index := 1
		for _, exists = l.prefixesToURI[prefix+"_"+fmt.Sprintf("%d", index)]; exists; _, exists = l.prefixesToURI[prefix+"_"+fmt.Sprintf("%d", index)] {
			index++
		}
		prefix += "_" + fmt.Sprintf("%d", index)
	}
	l.prefixesToURI[prefix] = uri
	delete(l.spacesToFactories, uri)
}

func (l *Decoder) processElement(space string, local string) {
	if len(l.objects) == 0 {
		if hook, _ := l.interfaces.(TopObjectsDecoderHook); hook != nil && len(l.elements) == 1 && hook.IsTopObjectsElement(space, local) {
			return
		}
		eObject := l.createTopObject(space, local)
		if eObject != nil {
			if l.isDecodeObject && l.objectRoot == nil {
				l.objectRoot = eObject
			}
			if l.deferred != nil {
				l.deferred = append(l.deferred, eObject)
			} else {
				l.attachFn(eObject)
			}
		}
	} else {
		l.handleFeature(space, local)
	}
}

func (l *Decoder) validateObject(eObject ecore.EObject, space, typeName string) {
	if eObject == nil {
		l.error(l.newDiagnostic("Class {'" + space + "':'" + typeName + "'} not found"))
	}
}

func (l *Decoder) processObject(eObject ecore.EObject) {
	if eObject != nil {
		l.objects = append(l.objects, eObject)
		l.types = append(l.types, load_object_type)
		// Capture the element text of a class with simple content.
		if l.getSimpleFeature(eObject.EClass()) != nil {
			l.textBuilder = &strings.Builder{}
		}
	} else {
		// A placeholder, so endElement pops it and not the object holding the element.
		l.types = append(l.types, load_error_type)
		l.objects = append(l.objects, nil)
	}
}

// getSimpleFeature returns the class's kind="simple" attribute, or nil, cached per class.
func (l *Decoder) getSimpleFeature(eClass ecore.EClass) ecore.EStructuralFeature {
	if f, ok := l.simpleFeatures[eClass]; ok {
		return f
	}
	var found ecore.EStructuralFeature
	if l.extendedMetaData != nil {
		for it := eClass.GetEAllStructuralFeatures().Iterator(); it.HasNext(); {
			f := it.Next().(ecore.EStructuralFeature)
			if _, isAttr := f.(ecore.EAttribute); isAttr && l.extendedMetaData.GetFeatureKind(f) == "simple" {
				found = f
				break
			}
		}
	}
	l.simpleFeatures[eClass] = found
	return found
}

func (l *Decoder) createTopObject(space string, local string) ecore.EObject {
	eFactory := l.getFactoryForSpace(space)
	if eFactory != nil {
		ePackage := eFactory.GetEPackage()
		if l.extendedMetaData != nil && l.extendedMetaData.GetDocumentRoot(ePackage) != nil {
			eClass := l.extendedMetaData.GetDocumentRoot(ePackage)
			// add document root to object list & handle its features
			eObject := l.createObjectWithFactory(eFactory, eClass, false)
			l.processObject(eObject)
			l.handleFeature(space, local)
			// the document root is suppressed when its feature holds the root object: a root
			// element of simple type is a data value of the document root, which stays (audit F07)
			if l.isSuppressDocumentRoot && len(l.types) > 1 && l.types[1] == load_object_type && l.objects[1] != nil {
				// remove document root from object list
				l.objects = l.objects[1:]
				// remove type info from type list
				l.types = l.types[1:]

				// consider new child object as the future new root
				// remove it from document root
				if len(l.objects) > 0 {
					eObject = l.objects[0]
					// remove new object from its container ( document root )
					ecore.Remove(eObject)
				}
			}
			return eObject
		} else {
			eType := l.getType(ePackage, local)
			eObject := l.createObjectWithFactory(eFactory, eType, true)
			l.validateObject(eObject, space, local)
			l.processObject(eObject)
			return eObject
		}
	} else {
		prefix, _ := l.namespaces.getPrefix(space)
		l.handleUnknownPackage(prefix, space)
		// a placeholder, as for an unknown class: the children of the element are its content, not
		// roots, as EMF's XMLHandler skips the content of an element in error (audit F16)
		l.processObject(nil)
		return nil
	}
}

func (l *Decoder) createObjectWithFactory(eFactory ecore.EFactory, eType ecore.EClassifier, handleAttributes bool) ecore.EObject {
	if eFactory != nil {
		eClass, _ := eType.(ecore.EClass)
		if eClass != nil && !eClass.IsAbstract() {
			eObject := eFactory.Create(eClass)
			if eObject != nil && handleAttributes {
				l.interfaces.(DecoderHooks).HandleAttributes(eObject)
			}
			return eObject
		}
	}
	return nil
}

func (l *Decoder) createObjectFromFeatureType(eObject ecore.EObject, eFeature ecore.EStructuralFeature) ecore.EObject {
	var eResult ecore.EObject
	if eFeature != nil {
		if eType := eFeature.GetEType(); eType != nil {
			// the factory of the resource set when it is a factory of the package of eType
			// (an implementation of a shared package), the factory instance of the package otherwise
			ePackage := eType.GetEPackage()
			eFactory := l.getFactoryForSpace(ePackage.GetNsURI())
			if eFactory == nil || eFactory.GetEPackage() != ePackage {
				eFactory = ePackage.GetEFactoryInstance()
			}
			eResult = l.createObjectWithFactory(eFactory, eType, true)
			// a type the factory cannot create (an abstract class) is reported, as EMF's
			// createObjectFromFeatureType calls validateCreateObjectFromFactory (audit F09)
			if eResult == nil {
				typeName := eType.GetName()
				if l.extendedMetaData != nil {
					typeName = l.extendedMetaData.GetName(eType)
				}
				l.validateObject(eResult, ePackage.GetNsURI(), typeName)
			}
		}
	}
	eResult = l.keptObject(eResult)
	if eResult != nil {
		l.setFeatureValue(eObject, eFeature, eResult, -1)
	}
	l.processObject(eResult)
	return eResult
}

func (l *Decoder) createObjectFromTypeName(eObject ecore.EObject, qname string, eFeature ecore.EStructuralFeature) ecore.EObject {
	prefix := ""
	local := qname
	if index := strings.Index(qname, ":"); index > 0 {
		prefix = qname[:index]
		local = qname[index+1:]
	}
	space, _ := l.namespaces.getURI(prefix)
	eFactory := l.getFactoryForSpace(space)
	if eFactory == nil {
		l.handleUnknownPackage(prefix, space)
		// as EMF's XMLHandler.createObjectFromTypeName, which always ends with processObject: the
		// callers pop an entry, and a placeholder keeps the stack in step with the elements
		l.processObject(nil)
		return nil
	}

	eType := l.getType(eFactory.GetEPackage(), local)
	eResult := l.createObjectWithFactory(eFactory, eType, true)
	l.validateObject(eResult, space, local)
	eResult = l.keptObject(eResult)
	if eResult != nil {
		l.setFeatureValue(eObject, eFeature, eResult, -1)
	}
	l.processObject(eResult)
	return eResult
}

func (l *Decoder) handleFeature(space string, local string) {
	var eObject ecore.EObject
	if len(l.objects) > 0 {
		eObject = l.objects[len(l.objects)-1]
	}
	if eObject != nil {
		eFeature := l.getFeature(eObject, space, local)
		if eFeature != nil {
			if featureKind := l.getLoadFeatureKind(eFeature); featureKind == xlfkSingle || featureKind == xlfkMany {
				if l.isNull() {
					// as EMF's XMLHandler.handleFeature, which reads no text for an xsi:nil element:
					// the feature is set to nil, or nil is added to its list (audit F08)
					l.setFeatureValue(eObject, eFeature, nil, -1)
				} else {
					l.textBuilder = &strings.Builder{}
				}
				l.types = append(l.types, eFeature)
				l.objects = append(l.objects, nil)
			} else if l.isNull() {
				// An unsettable object feature set to nil, as the encoder writes it: no object is
				// created, and a placeholder keeps the stack of objects in step with the elements.
				if !eFeature.IsMany() {
					eObject.ESet(eFeature, nil)
				}
				l.types = append(l.types, load_error_type)
				l.objects = append(l.objects, nil)
			} else {
				xsiType := l.interfaces.(DecoderHooks).GetXSIType()
				if len(xsiType) > 0 {
					l.createObjectFromTypeName(eObject, xsiType, eFeature)
				} else {
					l.createObjectFromFeatureType(eObject, eFeature)
				}
			}
		} else {
			// A placeholder, so endElement pops it and not a real ancestor.
			l.types = append(l.types, load_error_type)
			l.objects = append(l.objects, nil)
			l.handleUnknownFeature(local)
		}
	} else {
		l.types = append(l.types, load_error_type)
		l.objects = append(l.objects, nil)
		l.handleUnknownFeature(local)
	}

}

// isNull returns whether the element has xsi:nil set to a true xsd:boolean ("true" or "1"), as EMF's
// XMLHandler.isNull.
func (l *Decoder) isNull() bool {
	switch strings.TrimSpace(l.GetAttributeValue(xsiURI, nilAttrib)) {
	case "true", "1":
		return true
	}
	return false
}

// appendLoaded adds a decoded value to a many-valued feature without the duplicate scan, which
// made loading a long list quadratic. A list without AddUnique falls back to Add.
func appendLoaded(eList ecore.EList, value any) {
	if unique, ok := eList.(interface{ AddUnique(any) }); ok {
		unique.AddUnique(value)
	} else {
		eList.Add(value)
	}
}

func (l *Decoder) setFeatureValue(eObject ecore.EObject,
	eFeature ecore.EStructuralFeature,
	value any,
	position int) {
	kind := l.getLoadFeatureKind(eFeature)
	switch kind {
	case xlfkSingle:
		eDataType := eFeature.GetEType().(ecore.EDataType)
		if value == nil {
			eObject.ESet(eFeature, nil)
		} else if eFactory := l.factoryFor(eFeature, eDataType); eFactory != nil {
			if data, ok := l.createFromString(eFeature, eFactory, eDataType, value.(string)); ok {
				eObject.ESet(eFeature, data)
			}
		}

	case xlfkMany:
		eDataType := eFeature.GetEType().(ecore.EDataType)
		eList := eObject.EGetResolve(eFeature, false).(ecore.EList)
		if position == -2 {
			// A list written as one XML attribute holds its values separated by white space, which
			// EMF's XMLHelperImpl splits the same way.
			if text, isText := value.(string); isText {
				if eFactory := l.factoryFor(eFeature, eDataType); eFactory != nil {
					for _, token := range strings.Fields(text) {
						if data, ok := l.createFromString(eFeature, eFactory, eDataType, token); ok {
							appendLoaded(eList, data)
						}
					}
				}
			}
		} else if value == nil {
			appendLoaded(eList, nil)
		} else if eFactory := l.factoryFor(eFeature, eDataType); eFactory != nil {
			if data, ok := l.createFromString(eFeature, eFactory, eDataType, value.(string)); ok {
				appendLoaded(eList, data)
			}
		}
	case xlfkManyAdd:
		fallthrough
	case xlfkManyMove:
		if eFeature == ecore.GetPackage().GetEClass_ESuperTypes() && value != nil {
			l.subClasses = append(l.subClasses, eObject)
		}
		eList := eObject.EGetResolve(eFeature, false).(ecore.EList)
		if position == -1 {
			appendLoaded(eList, value)
		} else if position == -2 {
			eList.Clear()
		} else if eObject == value {
			index := eList.IndexOf(value)
			if index == -1 {
				eList.Insert(position, value)
			} else {
				// EMF's move(position, index) : the value moves from index to position
				eList.Move(index, position)
			}
		} else if kind == xlfkManyAdd {
			// a forward reference, resolved after the references before it in its list: it takes
			// its position in the list, as EMF's XMLHelperImpl.setValue inserts it (addUnique at
			// position), instead of going to the end
			eList.Insert(min(position, eList.Size()), value)
		} else {
			// as EMF's XMLHelperImpl.setManyReference: the value is moved to its position when the
			// other side of the reference has put it in the list, and inserted there otherwise (a
			// document naming one side only, or every reference resolved at the end with
			// OPTION_DEFERRED_REFERENCE_RESOLUTION). A position out of the list is reported, as EMF
			// reports the exception of the list.
			index := eList.IndexOf(value)
			size := eList.Size()
			switch {
			case index == -1 && position <= size:
				eList.Insert(position, value)
			case index != -1 && position < size:
				eList.Move(index, position)
			default:
				l.error(l.newDiagnostic(fmt.Sprintf("Invalid position %d of a reference of feature '%s': the list has %d elements", position, eFeature.GetName(), size)))
			}
		}
	default:
		eObject.ESet(eFeature, value)
	}
}

// factoryFor is the factory that builds values of eDataType, or nil once a load diagnostic
// reports why: a data type contained by no package has no factory to reach.
func (l *Decoder) factoryFor(eFeature ecore.EStructuralFeature, eDataType ecore.EDataType) ecore.EFactory {
	ePackage := eDataType.GetEPackage()
	if ePackage == nil {
		l.decodeError("Data type " + eDataType.GetName() + " of feature " + eFeature.GetName() + " belongs to no package")
		return nil
	}
	eFactory := ePackage.GetEFactoryInstance()
	if eFactory == nil {
		l.decodeError("Package " + ePackage.GetNsURI() + " has no factory to build " + eDataType.GetName() + " for feature " + eFeature.GetName())
	}
	return eFactory
}

// createFromString creates the value of eDataType from str, read for eFeature: a factory panics on
// an invalid literal, which is reported as an IllegalValueDiagnostic and not set (ok is false), as
// EMF's loader reports an IllegalValueException.
func (l *Decoder) createFromString(eFeature ecore.EStructuralFeature, eFactory ecore.EFactory, eDataType ecore.EDataType, str string) (value any, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			l.error(&IllegalValueDiagnostic{
				EDiagnosticImpl: l.newDiagnostic(fmt.Sprintf("%v", r)),
				Feature:         eFeature,
				DataType:        eDataType,
				Value:           str,
			})
			value, ok = nil, false
		}
	}()
	return eFactory.CreateFromString(eDataType, str), true
}

func (l *Decoder) decodeError(message string) {
	l.error(l.newDiagnostic(message))
}

func (l *Decoder) getLoadFeatureKind(eFeature ecore.EStructuralFeature) xmlLoadFeatureKind {
	eClassifier := eFeature.GetEType()
	if eDataType, _ := eClassifier.(ecore.EDataType); eDataType != nil {
		if eFeature.IsMany() {
			return xlfkMany
		}
		return xlfkSingle
	} else if eFeature.IsMany() {
		eReference := eFeature.(ecore.EReference)
		eOpposite := eReference.GetEOpposite()
		if eOpposite == nil || eOpposite.IsTransient() || !eOpposite.IsMany() {
			return xlfkManyAdd
		}
		return xlfkManyMove
	}
	return xlfkOther
}

func (l *Decoder) HandleAttributes(eObject ecore.EObject) {
	if l.attributes != nil {
		for _, attr := range l.attributes {
			name := attr.Name.Local
			uri := attr.Name.Space
			value := attr.Value
			if name == l.idAttributeName {
				if idManager := l.resource.GetObjectIDManager(); idManager != nil {
					if err := idManager.SetID(eObject, value); err != nil {
						l.error(l.newDiagnostic(err.Error()))
					}
				}
			} else if name == href {
				l.handleProxy(eObject, value)
			} else if name != xmlNS && uri != xmlNS && l.isUserAttribute(attr.Name) {
				l.setAttributeValue(eObject, name, value)
			}
		}
	}
}

func (l *Decoder) isUserAttribute(name xml.Name) bool {
	return !slices.Contains(l.notFeatures, name)
}

func (l *Decoder) getFactoryForSpace(space string) ecore.EFactory {
	factory := l.spacesToFactories[space]
	if factory == nil {
		packageRegistry := ecore.GetPackageRegistry()
		if l.resource.GetResourceSet() != nil {
			packageRegistry = l.resource.GetResourceSet().GetPackageRegistry()
		}
		factory = packageRegistry.GetFactory(space)
		if factory == nil && l.getPackageFromLocation(space) != nil {
			factory = packageRegistry.GetFactory(space)
		}
		if factory != nil {
			l.spacesToFactories[space] = factory
		}
	}
	return factory
}

// getPackageFromLocation loads the package of the namespace space from its schema location, through
// the resource set with the options of the document, and registers it by its namespace in the package
// registry of the resource set (EMF XMLHandler.getPackageForURI). A resource of the resource set at
// the location is reused, loaded when it is not: a resource being loaded, as in a cycle of schema
// locations, gives the package already decoded. It returns nil without a location or a resource set,
// or when the location has no package, the reason recorded for the diagnostic of the unknown package.
func (l *Decoder) getPackageFromLocation(space string) ecore.EPackage {
	location := l.urisToLocations[space]
	resourceSet := l.resource.GetResourceSet()
	if location == nil || resourceSet == nil {
		return nil
	}
	resource := resourceSet.GetResource(location, false)
	if resource == nil {
		resource = resourceSet.CreateResource(location)
		if resource == nil {
			l.putLocationError(space, location, "no codec")
			return nil
		}
		resource.LoadWithOptions(l.options)
		if errors := resource.GetErrors(); !errors.Empty() {
			// a location that does not load is not kept in the resource set
			resourceSet.GetResources().Remove(resource)
			l.putLocationError(space, location, errors.Get(0).(ecore.EDiagnostic).GetMessage())
			return nil
		}
	} else if !resource.IsLoaded() {
		resource.LoadWithOptions(l.options)
	}
	for _, content := range resource.GetContents().ToArray() {
		if ePackage, _ := content.(ecore.EPackage); ePackage != nil {
			resourceSet.GetPackageRegistry().PutPackage(ePackage.GetNsURI(), ePackage)
			return ePackage
		}
	}
	l.putLocationError(space, location, "no package")
	return nil
}

func (l *Decoder) putLocationError(space string, location *ecore.URI, reason string) {
	if l.locationErrors == nil {
		l.locationErrors = map[string]string{}
	}
	l.locationErrors[space] = location.String() + ": " + reason
}

func (l *Decoder) setAttributeValue(eObject ecore.EObject, qname string, value string) {
	local := qname
	prefix := ""
	if index := strings.Index(qname, ":"); index > 0 {
		local = qname[index+1:]
		prefix = qname[:index]
	}
	space, _ := l.namespaces.getURI(prefix)
	eFeature := l.getFeature(eObject, space, local)
	if eFeature != nil {
		kind := l.getLoadFeatureKind(eFeature)
		if kind == xlfkSingle || kind == xlfkMany {
			l.setFeatureValue(eObject, eFeature, value, -2)
		} else {
			l.setValueFromId(eObject, eFeature.(ecore.EReference), value)
		}
	} else {
		l.handleUnknownFeature(local)
	}
}

func (l *Decoder) setValueFromId(eObject ecore.EObject, eReference ecore.EReference, ids string) {
	mustAdd := l.isResolveDeferred
	mustAddOrNotOppositeIsMany := false
	isFirstID := true
	position := 0
	// an invalid href has no position, and the value is not an empty list
	hasInvalid := false
	references := []xmlReference{}
	// an empty value has no id : an empty list
	tokens := strings.Fields(ids)
	qName := ""
	for _, token := range tokens {
		id := token
		if index := strings.Index(id, "#"); index != -1 {
			if index == 0 {
				id = id[1:]
			} else {
				if _, err := ecore.ParseURI(id); err != nil {
					// no proxy for an href that is not a uri (audit F18)
					l.invalidHref(id, err)
					hasInvalid = true
					qName = ""
					continue
				}
				oldAttributes := l.setAttributes(nil)
				var eProxy ecore.EObject
				if len(qName) == 0 {
					eProxy = l.createObjectFromFeatureType(eObject, eReference)
				} else {
					eProxy = l.createObjectFromTypeName(eObject, qName, eReference)
				}
				l.setAttributes(oldAttributes)
				if eProxy != nil {
					l.handleProxy(eProxy, id)
				}
				// pop what the creation of the proxy pushed, as EMF's XMLHandler.setValueFromId
				l.objects = l.objects[:len(l.objects)-1]
				l.types = l.types[:len(l.types)-1]
				qName = ""
				position++
				continue
			}
		} else if index := strings.Index(id, ":"); index != -1 {
			qName = id
			continue
		}

		if !l.isResolveDeferred {
			if isFirstID {
				eOpposite := eReference.GetEOpposite()
				if eOpposite != nil {
					mustAdd = eOpposite.IsTransient() || eReference.IsMany()
					mustAddOrNotOppositeIsMany = mustAdd || !eOpposite.IsMany()
				} else {
					mustAdd = true
					mustAddOrNotOppositeIsMany = true
				}
				isFirstID = false
			}

			if mustAddOrNotOppositeIsMany {
				resolved := l.getEObject(id)
				if resolved != nil {
					l.setFeatureValue(eObject, eReference, resolved, -1)
					qName = ""
					position++
					continue
				}
			}
		}

		if mustAdd {
			references = append(references, xmlReference{object: eObject, feature: eReference, id: id, pos: position})
		}

		qName = ""
		position++
	}

	if position == 0 && !hasInvalid {
		l.setFeatureValue(eObject, eReference, nil, -2)
	} else {
		l.references = append(l.references, references...)
	}
}

// invalidHref reports an href that is not a uri.
func (l *Decoder) invalidHref(href string, err error) {
	l.decodeError(fmt.Sprintf("Invalid href '%s': %v", href, err))
}

// keptObject returns eObject, created for an element, or nil when its href is not a uri: it is
// not a proxy, and is not kept.
func (l *Decoder) keptObject(eObject ecore.EObject) ecore.EObject {
	if eObject != nil && eObject == l.invalidProxy {
		l.invalidProxy = nil
		return nil
	}
	return eObject
}

// handleProxy sets the proxy uri of eProxy to the uri id, resolved against the uri of the resource.
// An id that is not a uri is reported, and eProxy recorded as invalidProxy.
func (l *Decoder) handleProxy(eProxy ecore.EObject, id string) {
	uri, err := ecore.ParseURI(id)
	if err != nil {
		// as EMF's URI.createURI throws on an invalid uri: reported, and the object created for
		// the href is not kept (audit F18)
		l.invalidHref(id, err)
		l.invalidProxy = eProxy
		return
	}
	// in a resource without uri, the uri is kept as it is, as EMF's XMLHandler resolves no uri when
	// the resource has none (audit F13)
	resourceURI := l.resource.GetURI()
	if resourceURI == nil {
		eProxy.(ecore.EObjectInternal).ESetProxyURI(uri)
		return
	}
	// resolve reference uri
	if !uri.IsAbsolute() {
		uri = resourceURI.Resolve(uri)
	}

	// set object proxy uri
	eProxy.(ecore.EObjectInternal).ESetProxyURI(uri)

	if resourceURI.Equals(uri.TrimFragment()) {
		l.sameDocumentProxies = append(l.sameDocumentProxies, eProxy)
	}
}

func (l *Decoder) handleReferences() {
	for _, eProxy := range l.sameDocumentProxies {
		for itRef := eProxy.EClass().GetEAllReferences().Iterator(); itRef.HasNext(); {
			eReference := itRef.Next().(ecore.EReference)
			eOpposite := eReference.GetEOpposite()
			if eOpposite != nil && eOpposite.IsChangeable() && eProxy.EIsSet(eReference) {
				resolvedObject := l.getEObject(eProxy.(ecore.EObjectInternal).EProxyURI().Fragment())
				if resolvedObject != nil {
					var proxyHolder ecore.EObject
					if eReference.IsMany() {
						value := eProxy.EGet(eReference)
						list := value.(ecore.EList)
						proxyHolder = list.Get(0).(ecore.EObject)
					} else {
						value := eProxy.EGet(eReference)
						proxyHolder = value.(ecore.EObject)
					}

					if eOpposite.IsMany() {
						value := proxyHolder.EGetResolve(eOpposite, false)
						holderContents := value.(ecore.EList)
						resolvedIndex := holderContents.IndexOf(resolvedObject)
						if resolvedIndex != -1 {
							proxyIndex := holderContents.IndexOf(eProxy)
							// the resolved object takes the place of the proxy, which is then removed
							holderContents.Move(resolvedIndex, proxyIndex)
							if proxyIndex > resolvedIndex {
								holderContents.RemoveAt(proxyIndex - 1)
							} else {
								holderContents.RemoveAt(proxyIndex + 1)
							}
							break
						}
					}

					replace := false
					if eReference.IsMany() {
						value := resolvedObject.EGet(eReference)
						list := value.(ecore.EList)
						replace = !list.Contains(proxyHolder)
					} else {
						value := resolvedObject.EGet(eReference)
						object, _ := value.(ecore.EObject)
						replace = object != proxyHolder
					}

					if replace {
						if eOpposite.IsMany() {
							value := proxyHolder.EGetResolve(eOpposite, false)
							list := value.(ecore.EList)
							ndx := list.IndexOf(eProxy)
							list.Set(ndx, resolvedObject)
						} else {
							proxyHolder.ESet(eOpposite, resolvedObject)
						}
					}
					break
				}
			}
		}
	}

	for _, reference := range l.references {
		eObject := l.getEObject(reference.id)
		if eObject != nil {
			l.setFeatureValue(reference.object, reference.feature, eObject, reference.pos)
		} else {
			l.error(l.newDiagnostic("Unresolved reference '" + reference.id + "'"))
		}
	}
}

func (l *Decoder) recordSchemaLocations(eObject ecore.EObject) {
	if l.extendedMetaData != nil && eObject != nil {
		eClass := eObject.EClass()
		if xmlnsPrefixMapFeature := l.extendedMetaData.GetXMLNSPrefixMapFeature(eClass); xmlnsPrefixMapFeature != nil {
			m := eObject.EGet(xmlnsPrefixMapFeature).(ecore.EMap)
			for prefix, nsURI := range l.prefixesToURI {
				m.Put(prefix, nsURI)
			}
		}
		// The schema of each namespace, as the document wrote it, which a save writes back, as EMF
		// does: the schema without namespace under "". A document that names none leaves the map
		// unbuilt.
		if xsiSchemaLocationFeature := l.extendedMetaData.GetXSISchemaLocationMapFeature(eClass); xsiSchemaLocationFeature != nil && (l.xsiSchemaLocation != "" || l.xsiNoNamespaceSchemaLocation != "") {
			m := eObject.EGet(xsiSchemaLocationFeature).(ecore.EMap)
			pairs := strings.Fields(l.xsiSchemaLocation)
			for i := 0; i+1 < len(pairs); i += 2 {
				m.Put(pairs[i], pairs[i+1])
			}
			if l.xsiNoNamespaceSchemaLocation != "" {
				m.Put("", l.xsiNoNamespaceSchemaLocation)
			}
		}
	}
}

func (l *Decoder) getFeature(eObject ecore.EObject, _, name string) ecore.EStructuralFeature {
	eClass := eObject.EClass()
	eFeature := eClass.GetEStructuralFeatureFromName(name)
	if eFeature == nil && l.extendedMetaData != nil {
		features := eClass.GetEAllStructuralFeatures()
		for it := features.Iterator(); it.HasNext(); {
			feature := it.Next().(ecore.EStructuralFeature)
			if name == l.extendedMetaData.GetName(feature) {
				return feature
			}
		}
	}
	return eFeature
}

func (l *Decoder) getType(ePackage ecore.EPackage, name string) ecore.EClassifier {
	if l.extendedMetaData != nil {
		return l.extendedMetaData.GetType(ePackage, name)
	}
	return ePackage.GetEClassifier(name)
}

func (l *Decoder) handleUnknownFeature(name string) {
	l.error(l.newDiagnostic("Feature " + name + " not found"))
}

func (l *Decoder) handleUnknownPackage(name, space string) {
	message := "Package {'" + name + "'='" + space + "'} not found"
	if reason := l.locationErrors[space]; reason != "" {
		message += " (schema location " + reason + ")"
	}
	l.error(l.newDiagnostic(message))
}

func (l *Decoder) error(diagnostic ecore.EDiagnostic) {
	l.errorFn(diagnostic)
}

// location is the uri of the resource in the diagnostics, empty for a resource without uri.
func (l *Decoder) location() string {
	if uri := l.resource.GetURI(); uri != nil {
		return uri.String()
	}
	return ""
}

// newDiagnostic is a diagnostic of the document at the position the decoder has read to: its line
// and its column, 1-based (audit F12).
func (l *Decoder) newDiagnostic(message string) *ecore.EDiagnosticImpl {
	line, column := l.decoder.InputPos()
	return ecore.NewEDiagnosticImpl(message, l.location(), line, column)
}

func (l *Decoder) text(data string) {
	if l.textBuilder != nil {
		l.textBuilder.WriteString(data)
	}
}

func (l *Decoder) comment(comment string) {
}

func (l *Decoder) processingInstruction(procInst xml.ProcInst) {
	if procInst.Target == "xml" {
		content := string(procInst.Inst)
		if ver := l.procInst("version", content); ver != "" {
			l.xmlVersion = ver
		}
		if encoding := l.procInst("encoding", content); encoding != "" {
			l.encoding = encoding
		}
	}
}

func (l *Decoder) procInst(param, s string) string {
	// TODO: this parsing is somewhat lame and not exact.
	// It works for all actual cases, though.
	param = param + "="
	idx := strings.Index(s, param)
	if idx == -1 {
		return ""
	}
	v := s[idx+len(param):]
	if v == "" {
		return ""
	}
	if v[0] != '\'' && v[0] != '"' {
		return ""
	}
	idx = strings.IndexRune(v[1:], rune(v[0]))
	if idx == -1 {
		return ""
	}
	return v[1 : idx+1]
}

// directive keeps the document type declaration of the document, read before its root.
func (l *Decoder) directive(directive string) {
	if len(l.objects) == 0 && l.documentType == "" && strings.HasPrefix(directive, "DOCTYPE") {
		l.documentType = "<!" + directive + ">"
	}
}

// SetObjectID gives id to eObject, an object of the document: the references of the document
// resolve it, and the object id manager of the resource, if any, registers it.
func (l *Decoder) SetObjectID(eObject ecore.EObject, id string) {
	if l.ids == nil {
		l.ids = map[string]ecore.EObject{}
	}
	l.ids[id] = eObject
	if idManager := l.resource.GetObjectIDManager(); idManager != nil {
		if err := idManager.SetID(eObject, id); err != nil {
			l.decodeError(err.Error())
		}
	}
}

// getEObject returns the object of the document with id or fragment: an id set by SetObjectID,
// else the object of the resource.
func (l *Decoder) getEObject(id string) ecore.EObject {
	if eObject := l.ids[id]; eObject != nil {
		return eObject
	}
	// the root DecodeObject decodes is in no resource: a fragment path is resolved in its tree, as
	// the resource would resolve it with that root as its first one (audit F11)
	if l.objectRoot != nil && strings.HasPrefix(id, "/") {
		if eObject := getObjectByPath(l.objectRoot, id); eObject != nil {
			return eObject
		}
	}
	return l.resource.GetEObject(id)
}

// getObjectByPath returns the object of the fragment path in the tree of root, the first root of the
// path ("//@books.0" or "/0/@books.0"), or nil.
func getObjectByPath(root ecore.EObject, path string) ecore.EObject {
	segments := strings.Split(path, "/")[1:]
	if segments[0] != "" && segments[0] != "0" {
		return nil
	}
	eObject := root
	for _, segment := range segments[1:] {
		internal, _ := eObject.(ecore.EObjectInternal)
		if internal == nil {
			return nil
		}
		if eObject = internal.EObjectForFragmentSegment(segment); eObject == nil {
			return nil
		}
	}
	return eObject
}

// SetInterfaces sets the object whose DecoderHooks the decoder calls: a decoder embedding
// Decoder sets itself to override them.
func (l *Decoder) SetInterfaces(interfaces any) {
	l.interfaces = interfaces
}

// AddNotFeatures adds attributes that are not features of the decoded objects.
func (l *Decoder) AddNotFeatures(names ...xml.Name) {
	l.notFeatures = append(l.notFeatures, names...)
}

// SetExtendedMetaData sets the extended metadata of the decoder, nil for none.
func (l *Decoder) SetExtendedMetaData(extendedMetaData *ExtendedMetaData) {
	l.extendedMetaData = extendedMetaData
}

// checkSuperTypes returns an error if the super types of a class among objects lead to a cycle: a
// class among its own super types, directly or not, is invalid. The super types are read without
// resolving their proxies, and each class is visited once.
func checkSuperTypes(objects []ecore.EObject) error {
	const (
		visiting = 1 // a super type of the class being visited
		visited  = 2
	)
	type frame struct {
		eClass     ecore.EClass
		superTypes []any
	}
	var states map[ecore.EClass]int
	var stack []frame
	push := func(eClass ecore.EClass) {
		states[eClass] = visiting
		superTypes := eClass.GetESuperTypes()
		if objectList, isObjectList := superTypes.(ecore.EObjectList); isObjectList {
			superTypes = objectList.GetUnResolvedList()
		}
		stack = append(stack, frame{eClass: eClass, superTypes: superTypes.ToArray()})
	}
	for _, object := range objects {
		eClass, isClass := object.(ecore.EClass)
		if !isClass {
			continue
		}
		if states == nil {
			states = map[ecore.EClass]int{}
		}
		if states[eClass] != 0 {
			continue
		}
		push(eClass)
		for len(stack) > 0 {
			top := &stack[len(stack)-1]
			if len(top.superTypes) == 0 {
				states[top.eClass] = visited
				stack = stack[:len(stack)-1]
				continue
			}
			superType, _ := top.superTypes[0].(ecore.EClass)
			top.superTypes = top.superTypes[1:]
			if superType == nil {
				continue
			}
			switch states[superType] {
			case visiting:
				return fmt.Errorf("invalid class '%s': a cycle of super types", superType.GetName())
			case 0:
				push(superType)
			}
		}
	}
	return nil
}
