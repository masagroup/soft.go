// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package binary

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/vmihailenco/msgpack/v5"
	"github.com/vmihailenco/msgpack/v5/msgpcode"
)

// the class and feature data are indexed by the ids of the encoder, which may not be the ones of
// the decoder model: a feature is found by its name
type binaryDecoderPackageData struct {
	ePackage   ecore.EPackage
	eFactory   ecore.EFactory
	eClassData map[int]*binaryDecoderClassData
}

type binaryDecoderClassData struct {
	eClass      ecore.EClass
	eFactory    ecore.EFactory
	featureData map[int]*binaryDecoderFeatureData
}

type binaryDecoderFeatureData struct {
	eFeature    ecore.EStructuralFeature
	eFactory    ecore.EFactory
	eDataType   ecore.EDataType
	eClass      ecore.EClass // the class of the objects of a reference, nil for any object
	validClass  ecore.EClass // the last class of an object found valid for eClass
	featureID   int
	featureKind binaryFeatureKind
}

// maxPreallocation is the number of elements a list is allocated for before they are read when the
// length of the input is unknown: a longer list grows while its elements are read.
const maxPreallocation = 1024

// maxBytesPreallocation is the number of bytes a byte array is allocated for before they are read
// when the length of the input is unknown: a longer array grows while it is read.
const maxBytesPreallocation = 64 << 10

// lenScanner is a reader that tells how many bytes it has left. The msgpack decoder reads directly
// from a reader that is also an io.ByteScanner (bytes.Reader, bytes.Buffer, strings.Reader) and
// wraps any other one in a bufio.Reader that reads ahead, so Len is the remaining input only for
// the former.
type lenScanner interface {
	io.Reader
	io.ByteScanner
	Len() int
}

type Decoder struct {
	resource     ecore.EResource
	r            io.Reader
	input        lenScanner // r when it tells its remaining length, else nil
	decoder      *msgpack.Decoder
	baseURI      *ecore.URI
	objects      []ecore.EObject
	uris         []*ecore.URI
	packageData  []*binaryDecoderPackageData
	enumLiterals []string
	depth        int
	maxDepth     int
	// whether a package missing from the registry may be loaded from the uri the input names
	loadPackages bool
	// whether the objects decoded may be in a containment cycle (see decodeReferencedObject)
	containmentToCheck bool
	// the ids of the objects decoded, set in the id manager of the resource once the decoding
	// succeeded
	ids []decodedID
}

// decodedID is an object decoded and its id.
type decodedID struct {
	object ecore.EObject
	id     any
}

func NewDecoder(resource ecore.EResource, r io.Reader, options map[string]any) *Decoder {
	d := &Decoder{
		resource:     resource,
		r:            r,
		decoder:      msgpack.NewDecoder(r),
		objects:      []ecore.EObject{},
		uris:         []*ecore.URI{},
		packageData:  []*binaryDecoderPackageData{},
		enumLiterals: []string{},
		maxDepth:     DefaultMaxDepth,
		loadPackages: options[OPTION_NO_PACKAGE_LOADING] != true,
	}
	d.input, _ = r.(lenScanner)
	if uri := resource.GetURI(); uri != nil {
		d.baseURI = uri
	}
	if maxDepth, isInt := options[OPTION_MAX_DEPTH].(int); isInt && maxDepth > 0 {
		d.maxDepth = maxDepth
	}
	return d
}

func (d *Decoder) DecodeResource() {
	var err error
	defer func() {
		// the last line of defence: the input is checked before it is set, a panic left is an error
		// of the resource (audit G05)
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid input: %v", r)
		}
		if err != nil {
			// add error to resource errors
			resourcePath := ""
			if d.resource.GetURI() != nil {
				resourcePath = d.resource.GetURI().String()
			}
			d.resource.GetErrors().Add(ecore.NewEDiagnosticImpl(err.Error(), resourcePath, 0, 0))
		}
	}()
	// signature
	if err = d.decodeSignature(); err != nil {
		return
	}
	// version
	if err = d.decodeVersion(); err != nil {
		return
	}
	// objects
	var size int
	if size, err = d.decodeSize(); err != nil {
		return
	}
	objects := make([]any, 0, d.preallocation(size))
	roots := make(map[ecore.EObject]struct{}, d.preallocation(size))
	for i := 0; i < size; i++ {
		var object ecore.EObject
		if object, err = d.decodeObject(); err != nil {
			return
		}
		// the encoder writes each root once, and no nil: a nil root was added to the contents, a
		// root given twice was added once (audit G08)
		if object == nil {
			err = fmt.Errorf("invalid root %d: a resource holds no nil", i)
			return
		}
		if _, isRoot := roots[object]; isRoot {
			err = fmt.Errorf("invalid root %d: an object of class '%s' is already a root", i, object.EClass().GetName())
			return
		}
		roots[object] = struct{}{}
		objects = append(objects, object)
	}
	if err = checkSuperTypes(d.objects); err != nil {
		return
	}
	if d.containmentToCheck {
		if err = checkContainment(d.objects); err != nil {
			return
		}
	}
	if err = d.setIDs(); err != nil {
		return
	}

	// add objects to resource
	d.resource.GetContents().AddAll(ecore.NewImmutableEList(objects))
}

func (d *Decoder) DecodeObject() (eObject ecore.EObject, err error) {
	defer func() {
		// the last line of defence: the input is checked before it is set (audit G05)
		if r := recover(); r != nil {
			eObject, err = nil, fmt.Errorf("invalid input: %v", r)
		}
	}()
	return d.decodeObjectWithChecks()
}

func (d *Decoder) decodeObjectWithChecks() (ecore.EObject, error) {
	if err := d.decodeSignature(); err != nil {
		return nil, err
	}
	if err := d.decodeVersion(); err != nil {
		return nil, err
	}
	decoded := len(d.objects)
	d.containmentToCheck = false
	d.ids = d.ids[:0]
	eObject, err := d.decodeObject()
	if err != nil {
		return nil, err
	}
	// a cycle is closed by the super types of a class decoded now: the ones decoded before have
	// their super types already
	if err := checkSuperTypes(d.objects[decoded:]); err != nil {
		return nil, err
	}
	// a containment cycle goes through an object decoded now: the containers of the others are
	// changed only by the objects decoded now
	if d.containmentToCheck {
		if err := checkContainment(d.objects[decoded:]); err != nil {
			return nil, err
		}
	}
	if err := d.setIDs(); err != nil {
		return nil, err
	}
	return eObject, nil
}

// setIDs sets the ids of the objects decoded in the id manager of the resource, once the decoding
// and its checks succeeded: a failed decoding left the ids of its objects in the id manager, which
// then gave objects that are nowhere (port of soft.ts audit C13).
func (d *Decoder) setIDs() error {
	defer func() { d.ids = d.ids[:0] }()
	if objectIDManager := d.resource.GetObjectIDManager(); objectIDManager != nil {
		for _, decoded := range d.ids {
			if err := objectIDManager.SetID(decoded.object, decoded.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkContainment returns an error if an object among objects is in a containment cycle, or
// leads to one: contained in itself or in one of its descendants. The input may set any object in
// a containment or a container feature, and the walks of a model (its contents, its resource) do
// not end on a cycle. The containers are read without resolving their proxies, and each object is
// visited once.
func checkContainment(objects []ecore.EObject) error {
	const (
		visiting = 1 // a container of the object being visited
		visited  = 2
	)
	states := map[ecore.EObject]int{}
	var path []ecore.EObject
	for _, eObject := range objects {
		path = path[:0]
		for current := eObject; current != nil && states[current] == 0; {
			states[current] = visiting
			path = append(path, current)
			internal, isInternal := current.(ecore.EObjectInternal)
			if !isInternal {
				break
			}
			current = internal.EInternalContainer()
			if current != nil && states[current] == visiting {
				return fmt.Errorf("invalid containment: an object of class '%s' is contained in itself or in one of its descendants", current.EClass().GetName())
			}
		}
		for _, visitedObject := range path {
			states[visitedObject] = visited
		}
	}
	return nil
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

func (d *Decoder) decodeInt() (int, error) {
	return d.decoder.DecodeInt()
}

// decodeSize decodes the number of elements of a list. The size is read from the input and is not
// trusted: a negative one is refused, and so is one larger than the remaining input when the reader
// tells its length, since every element takes at least one byte.
func (d *Decoder) decodeSize() (int, error) {
	size, err := d.decodeInt()
	if err != nil {
		return 0, err
	}
	if size < 0 {
		return 0, fmt.Errorf("invalid size %d", size)
	}
	if d.input != nil && size > d.input.Len() {
		return 0, fmt.Errorf("invalid size %d: only %d bytes left", size, d.input.Len())
	}
	return size, nil
}

// preallocation returns the capacity to allocate for a list of size elements before reading them:
// size when decodeSize has checked it against the remaining input, at most maxPreallocation
// otherwise, the list growing while its elements are read.
func (d *Decoder) preallocation(size int) int {
	if d.input != nil {
		return size
	}
	return min(size, maxPreallocation)
}

func (d *Decoder) decodeInt64() (int64, error) {
	return d.decoder.DecodeInt64()
}

func (d *Decoder) decodeInt32() (int32, error) {
	return d.decoder.DecodeInt32()

}

func (d *Decoder) decodeInt16() (int16, error) {
	return d.decoder.DecodeInt16()
}

func (d *Decoder) decodeByte() (byte, error) {
	return d.decoder.DecodeUint8()
}

func (d *Decoder) decodeBool() (bool, error) {
	return d.decoder.DecodeBool()
}

func (d *Decoder) decodeString() (string, error) {
	return d.decoder.DecodeString()
}

// decodeBytes decodes a byte array. Its length is read from the input and is not trusted, as in
// decodeSize: msgpack's DecodeBytes allocates the announced length before reading, so 5 bytes
// could make it allocate 4 GiB.
func (d *Decoder) decodeBytes() ([]byte, error) {
	n, err := d.decoder.DecodeBytesLen()
	if err != nil {
		return nil, err
	}
	if n == -1 {
		return nil, nil
	}
	return d.readBytes(n)
}

// readBytes reads n bytes. n is refused when it is larger than the remaining input and the reader
// tells its length; otherwise the bytes are read in steps of at most maxBytesPreallocation, the
// array growing while it is read, so that what is allocated is bounded by what is read.
func (d *Decoder) readBytes(n int) ([]byte, error) {
	if d.input != nil {
		if n > d.input.Len() {
			return nil, fmt.Errorf("invalid length %d: only %d bytes left", n, d.input.Len())
		}
		b := make([]byte, n)
		if err := d.decoder.ReadFull(b); err != nil {
			return nil, err
		}
		return b, nil
	}
	b := make([]byte, 0, min(n, maxBytesPreallocation))
	for len(b) < n {
		start := len(b)
		end := start + min(n-start, maxBytesPreallocation)
		b = slices.Grow(b, end-start)[:end]
		if err := d.decoder.ReadFull(b[start:end]); err != nil {
			return nil, err
		}
	}
	return b, nil
}

func (d *Decoder) decodeDate() (*time.Time, error) {
	t, err := d.decoder.DecodeTime()
	if err != nil {
		return nil, err
	}
	t = t.UTC()
	return &t, nil
}

func (d *Decoder) decodeFloat64() (float64, error) {
	return d.decoder.DecodeFloat64()
}

func (d *Decoder) decodeFloat32() (float32, error) {
	return d.decoder.DecodeFloat32()
}

// decodeInterface decodes an object id: a scalar (number, string, bytes) or an extension (uuid,
// ulid). An array or a map is refused before it is read: msgpack allocates them from their
// announced length and decodes their elements recursively, without bound.
func (d *Decoder) decodeInterface() (any, error) {
	c, err := d.decoder.PeekCode()
	if err != nil {
		return nil, err
	}
	if msgpcode.IsFixedArray(c) || msgpcode.IsFixedMap(c) ||
		c == msgpcode.Array16 || c == msgpcode.Array32 || c == msgpcode.Map16 || c == msgpcode.Map32 {
		return nil, fmt.Errorf("invalid object id: unexpected msgpack code %#x", c)
	}
	// bytes are read with the checks of decodeBytes, which msgpack's DecodeInterface does not do
	if c == msgpcode.Bin8 || c == msgpcode.Bin16 || c == msgpcode.Bin32 {
		return d.decodeBytes()
	}
	return d.decoder.DecodeInterface()
}

func (d *Decoder) decodeSignature() error {
	// the signature has a fixed length: any other one is refused before it is read
	n, err := d.decoder.DecodeBytesLen()
	if err != nil {
		return err
	}
	if n != len(binarySignature) {
		return errors.New("invalid signature for a binary emf serialization")
	}
	signature, err := d.readBytes(n)
	if err != nil {
		return err
	}
	if !bytes.Equal(signature, binarySignature) {
		return errors.New("invalid signature for a binary emf serialization")
	}
	return nil
}

func (d *Decoder) decodeVersion() error {
	version, err := d.decodeInt()
	if err != nil {
		return err
	}
	if version != binaryVersion {
		return errors.New("invalid version for binary emf serialization")
	}
	return nil
}

func (d *Decoder) decodeObject() (ecore.EObject, error) {
	id, err := d.decodeInt()
	if err != nil {
		return nil, err
	}
	switch {
	case id == -1:
		return nil, nil
	case id < -1 || id > len(d.objects):
		// the objects are numbered in the order they are encoded
		return nil, fmt.Errorf("invalid object id %d", id)
	default:
		if len(d.objects) == id {
			// a new object is decoded inside the one that refers to it first
			if d.depth >= d.maxDepth {
				return nil, fmt.Errorf("invalid object %d: nested deeper than %d objects", id, d.maxDepth)
			}
			d.depth++
			defer func() { d.depth-- }()

			eClassData, err := d.decodeClass()
			if err != nil {
				return nil, err
			}
			if eClass := eClassData.eClass; eClass.IsAbstract() || eClass.IsInterface() {
				return nil, fmt.Errorf("invalid object %d: its class '%s' is abstract", id, eClass.GetName())
			}
			eObject := eClassData.eFactory.Create(eClassData.eClass).(ecore.EObjectInternal)
			decodedInt, err := d.decodeInt()
			if err != nil {
				return nil, err
			}
			featureID := decodedInt - 1

			if featureID == -3 {
				// proxy object
				eProxyURI, err := d.decodeURI()
				if err != nil {
					return nil, err
				}
				eObject.ESetProxyURI(eProxyURI)
				d.objects = append(d.objects, eObject)
				decodedInt, err := d.decodeInt()
				if err != nil {
					return nil, err
				}
				featureID = decodedInt - 1
			} else {
				// standard object
				d.objects = append(d.objects, eObject)
			}

			if featureID == -2 {
				// object id attribute
				objectID, err := d.decodeInterface()
				if err != nil {
					return nil, err
				}
				if d.resource.GetObjectIDManager() != nil {
					d.ids = append(d.ids, decodedID{object: eObject, id: objectID})
				}
				decodedInt, err := d.decodeInt()
				if err != nil {
					return nil, err
				}
				featureID = decodedInt - 1
			}

			for featureID != -1 {
				if featureID < 0 {
					return nil, fmt.Errorf("invalid feature id %d", featureID)
				}
				eFeatureData := eClassData.featureData[featureID]
				if eFeatureData == nil {
					eFeatureData, err = d.newFeatureData(eClassData)
					if err != nil {
						return nil, err
					}
					eClassData.featureData[featureID] = eFeatureData
				}
				if err := d.decodeFeatureValue(eObject, eFeatureData); err != nil {
					return nil, err
				}

				decodedInt, err := d.decodeInt()
				if err != nil {
					return nil, err
				}
				featureID = decodedInt - 1
			}
			return eObject, nil

		} else {
			return d.objects[id], nil
		}
	}
}

// decodeReferencedObject decodes an object set in a reference of the given kind, and notes when it
// may close a containment cycle (see checkContainment): an object decoded before which is set in a
// containment feature, or any object set in a container feature. When an object is contained only
// as a new one, decoded inside its container, its container is decoded before it and no cycle is
// possible.
func (d *Decoder) decodeReferencedObject(featureData *binaryDecoderFeatureData) (ecore.EObject, error) {
	decoded := len(d.objects)
	eObject, err := d.decodeObject()
	if err != nil {
		return nil, err
	}
	if eObject != nil {
		// an object of another class panicked in the setter or in the list (audit G05). The objects of
		// a feature are mostly of one class: a class found valid is not checked again
		if eClass := featureData.eClass; eClass != nil {
			if objectClass := eObject.EClass(); objectClass != eClass && objectClass != featureData.validClass {
				if !isOfType(objectClass, eClass) {
					return nil, fmt.Errorf("invalid value of feature '%s': an object of class '%s' is not a '%s'", featureData.eFeature.GetName(), objectClass.GetName(), eClass.GetName())
				}
				featureData.validClass = objectClass
			}
		}
		switch featureData.featureKind {
		case bfkObjectContainer, bfkObjectContainerProxy:
			d.containmentToCheck = true
		case bfkObjectContainment, bfkObjectContainmentProxy, bfkObjectContainmentList, bfkObjectContainmentListProxy:
			if len(d.objects) == decoded {
				d.containmentToCheck = true
			}
		}
	}
	return eObject, nil
}

func (d *Decoder) decodeObjects(list ecore.EList, featureData *binaryDecoderFeatureData) error {
	size, err := d.decodeSize()
	if err != nil {
		return err
	}
	objects := make([]any, 0, d.preallocation(size))
	for i := 0; i < size; i++ {
		object, err := d.decodeReferencedObject(featureData)
		if err != nil {
			return err
		}
		if object == nil {
			// the encoder writes no nil in a list: a nil map entry panicked (audit G05)
			return fmt.Errorf("invalid value of feature '%s': a list holds no nil", featureData.eFeature.GetName())
		}
		objects = append(objects, object)
	}

	// If the list is empty, we need to add all the objects,
	// otherwise, the reference is bidirectional and the list is at least partially populated.
	existingSize := list.Size()
	if existingSize == 0 {
		list.AddAll(ecore.NewImmutableEList(objects))
	} else {
		indices := make([]int, existingSize)
		duplicateCount := 0
		existingObjects := make([]any, existingSize)
		copy(existingObjects, list.ToArray())
	LOOP:
		for i := 0; i < size; i++ {
			o := objects[i]
			count := duplicateCount
			for j := range existingSize {
				existing := existingObjects[j]
				if existing == o {
					if duplicateCount != count {
						list.Move(count, duplicateCount)
					}
					indices[duplicateCount] = i
					duplicateCount++
					existingObjects[j] = nil
					continue LOOP
				} else if existing != nil {
					count++
				}
			}
			objects[i-duplicateCount] = o
		}
		// the encoder writes the whole list: the values the opposites put in it are all in it. A
		// list given twice for an object, or with other values, is refused (audit G04)
		if duplicateCount != existingSize {
			return fmt.Errorf("invalid list: %d of its %d values are not in the input", existingSize-duplicateCount, existingSize)
		}

		// as EMF's BinaryResourceImpl.loadEObjects: the new values are inserted at 0, before the
		// values the opposite put in the list, which then move to their encoded positions. They were
		// appended, and the list lost its encoded order. A value given twice (hostile input) is added
		// once: the positions past the end of the list are left.
		newCount := size - duplicateCount
		list.InsertAll(0, ecore.NewImmutableEList(objects[:newCount]))
		for i := range duplicateCount {
			newPosition := indices[i]
			oldPosition := newCount + i
			if newPosition != oldPosition && newPosition < list.Size() && oldPosition < list.Size() {
				list.Move(oldPosition, newPosition)
			}
		}
	}
	return nil
}

func (d *Decoder) decodeFeatureValue(eObject ecore.EObjectInternal, featureData *binaryDecoderFeatureData) error {
	switch featureData.featureKind {
	case bfkObjectContainer:
		fallthrough
	case bfkObjectContainerProxy:
		fallthrough
	case bfkObject:
		fallthrough
	case bfkObjectProxy:
		fallthrough
	case bfkObjectContainment:
		fallthrough
	case bfkObjectContainmentProxy:
		decoded, err := d.decodeReferencedObject(featureData)
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkObjectList:
		fallthrough
	case bfkObjectListProxy:
		fallthrough
	case bfkObjectContainmentList:
		fallthrough
	case bfkObjectContainmentListProxy:
		l := eObject.EGetFromID(featureData.featureID, false).(ecore.EList)
		return d.decodeObjects(l, featureData)
	case bfkData:
		decoded, err := d.decodeString()
		if err != nil {
			return err
		}
		value, err := createFromString(featureData.eFactory, featureData.eDataType, decoded)
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, value)
	case bfkDataList:
		size, err := d.decodeSize()
		if err != nil {
			return err
		}
		values := make([]any, 0, d.preallocation(size))
		for range size {
			decoded, err := d.decodeString()
			if err != nil {
				return err
			}
			value, err := createFromString(featureData.eFactory, featureData.eDataType, decoded)
			if err != nil {
				return err
			}
			values = append(values, value)
		}
		l := eObject.EGetResolve(featureData.eFeature, false).(ecore.EList)
		l.AddAll(ecore.NewBasicEList(values))
	case bfkEnum:
		var valueStr string
		id, err := d.decodeInt()
		if err != nil {
			return err
		}
		if id < 0 || id > len(d.enumLiterals) {
			return fmt.Errorf("invalid enum literal id %d", id)
		}
		if len(d.enumLiterals) == id {
			decoded, err := d.decodeString()
			if err != nil {
				return err
			}
			valueStr = decoded
			d.enumLiterals = append(d.enumLiterals, valueStr)
		} else {
			valueStr = d.enumLiterals[id]
		}
		value, err := createFromString(featureData.eFactory, featureData.eDataType, valueStr)
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, value)
	case bfkDate:
		decoded, err := d.decodeDate()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkFloat64:
		decoded, err := d.decodeFloat64()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkFloat32:
		decoded, err := d.decodeFloat32()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkInt:
		decoded, err := d.decodeInt()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkInt64:
		decoded, err := d.decodeInt64()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkInt32:
		decoded, err := d.decodeInt32()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkInt16:
		decoded, err := d.decodeInt16()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkByte:
		decoded, err := d.decodeByte()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkBool:
		decoded, err := d.decodeBool()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkString:
		decoded, err := d.decodeString()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	case bfkByteArray:
		decoded, err := d.decodeBytes()
		if err != nil {
			return err
		}
		eObject.ESetFromID(featureData.featureID, decoded)
	}
	return nil
}

func (d *Decoder) decodeClass() (*binaryDecoderClassData, error) {
	ePackageData, err := d.decodePackage()
	if err != nil {
		return nil, err
	}
	id, err := d.decodeInt()
	if err != nil {
		return nil, err
	}
	eClassData := ePackageData.eClassData[id]
	if eClassData == nil {
		eClassData, err = d.newClassData(ePackageData)
		if err != nil {
			return nil, err
		}
		ePackageData.eClassData[id] = eClassData
	}
	return eClassData, nil
}

func (d *Decoder) decodePackage() (*binaryDecoderPackageData, error) {
	id, err := d.decodeInt()
	if err != nil {
		return nil, err
	}
	if id < 0 || id > len(d.packageData) {
		return nil, fmt.Errorf("invalid package id %d", id)
	}
	if len(d.packageData) == id {
		// decode package parameters
		nsURI, err := d.decodeString()
		if err != nil {
			return nil, err
		}
		uri, err := d.decodeURI()
		if err != nil {
			return nil, err
		}

		// retrieve package
		packageRegistry := ecore.GetPackageRegistry()
		resourceSet := d.resource.GetResourceSet()
		if resourceSet != nil {
			packageRegistry = resourceSet.GetPackageRegistry()
		}
		ePackage := packageRegistry.GetPackage(nsURI)
		if ePackage == nil && resourceSet != nil && uri != nil {
			ePackage, _ = resourceSet.GetEObject(uri, d.loadPackages).(ecore.EPackage)
		}
		if ePackage == nil {
			return nil, fmt.Errorf("unable to find package '%s'", nsURI)
		}
		// create new package data
		ePackageData := d.newPackageData(ePackage)
		ePackageData.eFactory = ecore.GetRegistryFactory(packageRegistry, ePackage)
		d.packageData = append(d.packageData, ePackageData)
		return ePackageData, nil

	} else {
		return d.packageData[id], nil
	}
}

func (d *Decoder) decodeURI() (*ecore.URI, error) {
	id, err := d.decodeInt()
	if err != nil {
		return nil, err
	}
	switch {
	case id == -1:
		return nil, nil
	case id < -1 || id > len(d.uris):
		return nil, fmt.Errorf("invalid uri id %d", id)
	default:
		var uri *ecore.URI
		if len(d.uris) == id {
			// build uri
			uriStr, err := d.decodeString()
			if err != nil {
				return nil, err
			}
			if uriStr == "" {
				uri = d.baseURI
			} else {
				parsed, err := ecore.ParseURI(uriStr)
				if err != nil {
					return nil, fmt.Errorf("invalid uri '%s': %w", uriStr, err)
				}
				uri = d.resolveURI(parsed)
			}
			// add it to the uri array
			d.uris = append(d.uris, uri)
		} else {
			uri = d.uris[id]
		}
		fragment, err := d.decodeString()
		if err != nil {
			return nil, err
		}
		return ecore.NewURIBuilder(uri).SetFragment(fragment).URI(), nil
	}
}

func (d *Decoder) resolveURI(uri *ecore.URI) *ecore.URI {
	if d.baseURI != nil {
		return d.baseURI.Resolve(uri)
	}
	return uri
}

func (p *binaryDecoderPackageData) getFactory() ecore.EFactory {
	if p.eFactory != nil {
		return p.eFactory
	}
	return p.ePackage.GetEFactoryInstance()
}

func (d *Decoder) newPackageData(ePackage ecore.EPackage) *binaryDecoderPackageData {
	return &binaryDecoderPackageData{
		ePackage:   ePackage,
		eClassData: map[int]*binaryDecoderClassData{},
	}
}

func (d *Decoder) newClassData(ePackageData *binaryDecoderPackageData) (*binaryDecoderClassData, error) {
	className, err := d.decodeString()
	if err != nil {
		return nil, err
	}
	ePackage := ePackageData.ePackage
	eClass, _ := ePackage.GetEClassifier(className).(ecore.EClass)
	if eClass == nil {
		return nil, fmt.Errorf("unable to find class '%v' in package '%v'", className, ePackage.GetNsURI())
	}
	return &binaryDecoderClassData{
		eClass:      eClass,
		eFactory:    ePackageData.getFactory(),
		featureData: map[int]*binaryDecoderFeatureData{},
	}, nil
}

func (d *Decoder) newFeatureData(eClassData *binaryDecoderClassData) (*binaryDecoderFeatureData, error) {
	eFeatureName, err := d.decodeString()
	if err != nil {
		return nil, err
	}
	eFeature := eClassData.eClass.GetEStructuralFeatureFromName(eFeatureName)
	if eFeature == nil {
		return nil, fmt.Errorf("unable to find feature '%v' in '%v' EClass", eFeatureName, eClassData.eClass.GetName())
	}
	// a feature the encoder does not write panicked in the setter: a derived list, a container
	// set without its containment (audit G05)
	if !isSavedFeature(eFeature) {
		return nil, fmt.Errorf("invalid feature '%v' of '%v' EClass: it is not saved", eFeatureName, eClassData.eClass.GetName())
	}
	eFeatureData := &binaryDecoderFeatureData{
		eFeature:    eFeature,
		featureID:   eClassData.eClass.GetFeatureID(eFeature),
		featureKind: getBinaryCodecFeatureKind(eFeature),
	}
	if eReference, _ := eFeature.(ecore.EReference); eReference != nil {
		if eClass := eReference.GetEReferenceType(); eClass != nil && eClass != ecore.GetPackage().GetEObject() {
			eFeatureData.eClass = eClass
		}
	}
	if eAttribute, _ := eFeature.(ecore.EAttribute); eAttribute != nil {
		eFeatureData.eDataType = eAttribute.GetEAttributeType()
		eFeatureData.eFactory = eFeatureData.eDataType.GetEPackage().GetEFactoryInstance()
	}
	return eFeatureData, nil
}

// isOfType returns whether an object of eClass can be set in a reference of eType. A package may
// be loaded twice, by the registry and through another package: a class of the same name and
// namespace is the same type.
func isOfType(eClass ecore.EClass, eType ecore.EClass) bool {
	if eType.IsSuperTypeOf(eClass) || isSameClass(eClass, eType) {
		return true
	}
	for superType := range eClass.GetEAllSuperTypes().All() {
		if isSameClass(superType.(ecore.EClass), eType) {
			return true
		}
	}
	return false
}

// isSameClass returns whether two classes have the same name in packages of the same namespace
func isSameClass(eClass ecore.EClass, other ecore.EClass) bool {
	if eClass.GetName() != other.GetName() {
		return false
	}
	ePackage, otherPackage := eClass.GetEPackage(), other.GetEPackage()
	return ePackage != nil && otherPackage != nil && ePackage.GetNsURI() == otherPackage.GetNsURI()
}

// isSavedFeature returns whether the encoder may write eFeature: it is not transient, or it is a
// namespace map of the extended meta data, which the encoder writes by default
func isSavedFeature(eFeature ecore.EStructuralFeature) bool {
	if eReference, _ := eFeature.(ecore.EReference); eReference != nil {
		if !eReference.IsTransient() && (!eReference.IsContainer() || eReference.IsResolveProxies()) {
			return true
		}
	} else if !eFeature.IsTransient() {
		return true
	}
	if eAnnotation := eFeature.GetEAnnotation(extendedMetaData); eAnnotation != nil {
		name := eAnnotation.GetDetails().GetValue("name")
		return name == "xmlns:prefix" || name == "xsi:schemaLocation"
	}
	return false
}

// createFromString creates the value of eDataType from str: a factory panics on an invalid literal,
// which is returned as an error.
func createFromString(eFactory ecore.EFactory, eDataType ecore.EDataType, str string) (value any, err error) {
	defer func() {
		if r := recover(); r != nil {
			value, err = nil, fmt.Errorf("%v", r)
		}
	}()
	return eFactory.CreateFromString(eDataType, str), nil
}
