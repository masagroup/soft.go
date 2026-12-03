package ecore

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

type EResourceInternal interface {
	EResource

	DoLoad(decoder EDecoder)
	DoSave(encoder EEncoder)
	DoUnload()

	IsAttachedDetachedRequired() bool
	DoAttached(o EObject)
	DoDetached(o EObject)

	BasicSetLoaded(bool, ENotificationChain) ENotificationChain
	BasicSetResourceSet(EResourceSet, ENotificationChain) ENotificationChain
}

type resourceNotification struct {
	AbstractNotification
	notifier  ENotifier
	featureID int
}

func (n *resourceNotification) GetNotifier() ENotifier {
	return n.notifier
}

func (n *resourceNotification) GetFeature() EStructuralFeature {
	return nil
}

func (n *resourceNotification) GetFeatureID() int {
	return n.featureID
}

func newResourceNotification(
	notifier ENotifier,
	featureID int,
	eventType EventType,
	oldValue any,
	newValue any,
	position int) *resourceNotification {
	n := new(resourceNotification)
	n.Initialize(n, eventType, oldValue, newValue, position)
	n.notifier = notifier
	n.featureID = featureID
	return n
}

type resourceContents struct {
	BasicENotifyingList
	resource *EResourceImpl
}

func newResourceContents(resource *EResourceImpl) *resourceContents {
	rc := new(resourceContents)
	rc.interfaces = rc
	rc.data = []any{}
	rc.isUnique = true
	rc.resource = resource
	return rc
}

func (rc *resourceContents) GetNotifier() ENotifier {
	return rc.resource.AsENotifier()
}

func (rc *resourceContents) GetFeatureID() int {
	return RESOURCE__CONTENTS
}

func (rc *resourceContents) InverseAdd(object any, notifications ENotificationChain) ENotificationChain {
	n := notifications
	if eObject, _ := object.(EObjectInternal); eObject != nil {
		rc.checkSameImplementation(eObject)
		eResource := rc.resource.AsEResource()
		n = eObject.ESetResource(eResource, n)
		eResource.Attached(eObject)
	}
	return n
}

func (rc *resourceContents) InverseRemove(object any, notifications ENotificationChain) ENotificationChain {
	n := notifications
	if eObject, _ := object.(EObjectInternal); eObject != nil {
		eResource := rc.resource.AsEResource()
		eResource.Detached(eObject)
		n = eObject.ESetResource(nil, n)
	}
	return n
}

func (rc *resourceContents) DidAdd(index int, elem any) {
	rc.BasicENotifyingList.DidAdd(index, elem)
	if index == rc.Size()-1 {
		rc.loaded()
	}
}

func (rc *resourceContents) DidRemove(index int, old any) {
	rc.BasicENotifyingList.DidRemove(index, old)
	if rc.Size() == 0 {
		rc.unloaded()
	}
}

func (rc *resourceContents) DidClear(oldObjects []any) {
	rc.BasicENotifyingList.DidClear(oldObjects)
	rc.unloaded()
}

func (rc *resourceContents) loaded() {
	if !rc.resource.IsLoaded() {
		n := rc.resource.BasicSetLoaded(true, nil)
		if n != nil {
			n.Dispatch()
		}
	}
}

func (rc *resourceContents) unloaded() {
	if rc.resource.IsLoaded() {
		n := rc.resource.BasicSetLoaded(false, nil)
		if n != nil {
			n.Dispatch()
		}
	}
}

type resourceDiagnostics struct {
	BasicENotifyingList
	resource  *EResourceImpl
	featureID int
}

// newResourceDiagnostics returns the list of the errors or warnings of resource. It is not unique, as the
// one of EMF: a decoder adds a diagnostic per unresolved reference, each compared with every one
// before it in a unique list.
func newResourceDiagnostics(resource *EResourceImpl, featureID int) *resourceDiagnostics {
	rd := new(resourceDiagnostics)
	rd.interfaces = rd
	rd.data = []any{}
	rd.resource = resource
	rd.featureID = featureID
	return rd
}

func (rd *resourceDiagnostics) GetNotifier() ENotifier {
	return rd.resource.AsENotifier()
}

func (rd *resourceDiagnostics) GetFeatureID() int {
	return rd.featureID
}

// EResource ...
type EResourceImpl struct {
	ENotifierImpl
	resourceSet     EResourceSet
	objectIDManager EObjectIDManager
	uri             *URI
	contents        EList
	errors          EList
	warnings        EList
	isLoaded        bool
	isLoading       bool
	listeners       EList

	// idIndex maps intrinsic ids to objects when no EObjectIDManager is set: filled by a scan,
	// kept on attach and detach, and rebuilt by the next scan when a lookup misses.
	idMutex sync.Mutex
	idIndex map[string]EObject
	// idless is set by a scan that met no object whose class declares an id attribute: until such
	// an object is attached, a rescan finds nothing whatever was renamed
	idless bool
	// unindexed is set when an object whose class declares an id attribute is attached without
	// id: its id, set later (a decoder attaching it before setting its attributes), is found by a
	// rescan only, which a miss while loading does then
	unindexed bool
}

// NewBasicEObject is BasicEObject constructor
func NewEResourceImpl() *EResourceImpl {
	r := new(EResourceImpl)
	r.SetInterfaces(r)
	r.Initialize()
	return r
}

func (r *EResourceImpl) AsEResource() EResource {
	return r.GetInterfaces().(EResource)
}

func (r *EResourceImpl) AsEResourceInternal() EResourceInternal {
	return r.GetInterfaces().(EResourceInternal)
}

func (r *EResourceImpl) GetResourceSet() EResourceSet {
	return r.resourceSet
}

func (r *EResourceImpl) GetURI() *URI {
	return r.uri
}

// resourceSetIndex is the resource set that indexes its resources by uri
type resourceSetIndex interface {
	resourceURIChanged(resource EResource, newURI *URI)
}

func (r *EResourceImpl) SetURI(uri *URI) {
	oldURI := r.uri
	r.uri = uri
	if resourceSet, _ := r.resourceSet.(resourceSetIndex); resourceSet != nil {
		resourceSet.resourceURIChanged(r.AsEResource(), uri)
	}
	if r.ENotificationRequired() {
		r.ENotify(newResourceNotification(r.AsENotifier(), RESOURCE__URI, SET, oldURI, uri, -1))
	}
}

func (r *EResourceImpl) GetContents() EList {
	if r.contents == nil {
		r.contents = newResourceContents(r)
	}
	return r.contents
}

// GetAllContents returns an iterator on the roots of the resource and their contents,
// recursively, depth first.
func (r *EResourceImpl) GetAllContents() EIterator {
	return newEAllContentsIterator(eAllContentsFrame{values: r.GetContents().Iterator()}, nil)
}

func (r *EResourceImpl) GetResourceListeners() EList {
	if r.listeners == nil {
		r.listeners = NewEmptyBasicEList()
	}
	return r.listeners
}

func (r *EResourceImpl) GetEObject(uriFragment string) EObject {
	id := uriFragment
	size := len(uriFragment)
	if size > 0 {
		if uriFragment[0] == '/' {
			path := strings.Split(uriFragment, "/")
			path = path[1:]
			return r.getObjectByPath(path)
		} else if uriFragment[size-1] == '?' {
			// "id?query?": the id ends at the '?' before the last one, as EMF's lastIndexOf('?', size-2)
			if index := strings.LastIndex(uriFragment[:size-1], "?"); index > 0 {
				id = uriFragment[:index]
			}
		}
	}
	return r.getObjectByID(id)
}

func (r *EResourceImpl) GetURIFragment(eObject EObject) string {
	id := GetEObjectID(eObject)
	if len(id) > 0 {
		return id
	} else {
		internalEObject := eObject.(EObjectInternal)
		if internalEObject.EInternalResource() == r.interfaces {
			if id = r.getIDForObject(eObject); len(id) > 0 {
				return id
			} else {
				return "/" + r.getURIFragmentRootSegment(eObject)
			}
		} else {
			fragmentPath := []string{}
			isContained := false
			for eContainer, _ := internalEObject.EInternalContainer().(EObjectInternal); eContainer != nil; eContainer, _ = internalEObject.EInternalContainer().(EObjectInternal) {
				if id = r.getIDForObject(eObject); len(id) == 0 {
					fragmentPath = append([]string{eContainer.EURIFragmentSegment(internalEObject.EContainingFeature(), internalEObject)}, fragmentPath...)
				}
				internalEObject = eContainer
				if eContainer.EInternalResource() == r.interfaces {
					isContained = true
					break
				}
			}
			if !isContained {
				return "/-1"
			}
			if len(id) == 0 {
				fragmentPath = append([]string{r.getURIFragmentRootSegment(internalEObject)}, fragmentPath...)
				fragmentPath = append([]string{""}, fragmentPath...)
				return strings.Join(fragmentPath, "/")
			} else {
				return id
			}
		}
	}
}

func (r *EResourceImpl) getURIFragmentRootSegment(eObject EObject) string {
	contents := r.GetContents()
	if contents.Size() > 1 {
		return strconv.Itoa(contents.IndexOf(eObject))
	} else {
		return ""
	}
}

func (r *EResourceImpl) getIDForObject(eObject EObject) string {
	if r.objectIDManager != nil {
		if id := r.objectIDManager.GetID(eObject); id != nil {
			return fmt.Sprintf("%v", id)
		}
	}
	return GetEObjectID(eObject)
}

func (r *EResourceImpl) getObjectByID(id string) EObject {
	if r.objectIDManager != nil {
		// a miss is looked up in the id attributes of the contents, as EMF's
		// XMLResourceImpl.getEObjectByID (audit D08)
		if eObject := r.objectIDManager.GetEObject(id); eObject != nil {
			return eObject
		}
	}
	r.idMutex.Lock()
	defer r.idMutex.Unlock()
	eObject := r.idIndex[id]
	if eObject != nil && GetEObjectID(eObject) == id {
		return eObject
	}
	// while loading, the attached objects are indexed as they come: a miss is an object not
	// decoded yet (a forward reference), a rescan of the partial contents would find nothing,
	// unless an object was attached before its id was set (audit D07); nor would a rescan of a
	// tree without id attribute
	if eObject == nil && r.idIndex != nil && ((r.isLoading && !r.unindexed) || r.idless) {
		return nil
	}
	// A miss or a stale entry: rescan, keeping the first object of the tree for each id. The
	// walk does not resolve proxies, so it cannot re-enter this lock.
	index := map[string]EObject{}
	idless := true
	for eObject := range allContents(r.AsEResource(), nil, false) {
		if idless && eObject.EClass().GetEIDAttribute() != nil {
			idless = false
		}
		if objectID := GetEObjectID(eObject); objectID != "" {
			if _, known := index[objectID]; !known {
				index[objectID] = eObject
			}
		}
	}
	r.idIndex = index
	r.idless = idless
	// the ids set since the attach of their objects are indexed
	r.unindexed = false
	return index[id]
}

func (r *EResourceImpl) getObjectByPath(uriFragmentPath []string) EObject {
	var eObject EObject
	if len(uriFragmentPath) == 0 {
		eObject = r.getObjectForRootSegment("")
	} else {
		eObject = r.getObjectForRootSegment(uriFragmentPath[0])
	}
	for i := 1; i < len(uriFragmentPath) && eObject != nil; i++ {
		eObject = eObject.(EObjectInternal).EObjectForFragmentSegment(uriFragmentPath[i])
	}
	return eObject
}

func (r *EResourceImpl) getObjectForRootSegment(rootSegment string) EObject {
	position := 0
	if len(rootSegment) > 0 {
		if rootSegment[0] == '?' {
			return r.getObjectByID(rootSegment[1:])
		} else if p, err := strconv.Atoi(rootSegment); err != nil {
			// not a root index: no object, not the first root
			return nil
		} else {
			position = p
		}
	}
	if position >= 0 && position < r.GetContents().Size() {
		return r.GetContents().Get(position).(EObject)
	}
	return nil
}

func (r *EResourceImpl) IsAttachedDetachedRequired() bool {
	return r.objectIDManager != nil || r.hasIDIndex() || (r.listeners != nil && !r.listeners.Empty())
}

// Attached attaches object and its proper contents to the resource, as EMF's attached: a content
// directly in another resource is not attached (audit A07).
func (r *EResourceImpl) Attached(object EObject) {
	if resourceInternal := r.AsEResourceInternal(); resourceInternal.IsAttachedDetachedRequired() {
		resourceInternal.DoAttached(object)
		for o := range properContents(object) {
			resourceInternal.DoAttached(o)
		}
	}
}

func (r *EResourceImpl) DoAttached(object EObject) {
	if r.objectIDManager != nil {
		r.objectIDManager.Register(object)
	}
	r.indexAttached(object)
	if r.listeners != nil {
		for itListener := r.listeners.Iterator(); itListener.HasNext(); {
			listener := itListener.Next().(EResourceListener)
			listener.Attached(object)
		}
	}
}

// Detached detaches object and its proper contents from the resource, as EMF's detached.
func (r *EResourceImpl) Detached(object EObject) {
	if resourceInternal := r.AsEResourceInternal(); resourceInternal.IsAttachedDetachedRequired() {
		resourceInternal.DoDetached(object)
		for o := range properContents(object) {
			resourceInternal.DoDetached(o)
		}
	}
}

func (r *EResourceImpl) DoDetached(object EObject) {
	if r.objectIDManager != nil {
		r.objectIDManager.UnRegister(object)
	}
	r.indexDetached(object)
	if r.listeners != nil {
		for itListener := r.listeners.Iterator(); itListener.HasNext(); {
			listener := itListener.Next().(EResourceListener)
			listener.Detached(object)
		}
	}
}

var defaultURIConverter EURIConverter = NewEURIConverterImpl()

func (r *EResourceImpl) getURIConverter() EURIConverter {
	if r.resourceSet != nil {
		return r.resourceSet.GetURIConverter()
	}
	return defaultURIConverter
}

// uriString is the uri of the resource in the diagnostics, empty for a resource without uri
func (r *EResourceImpl) uriString() string {
	if r.uri != nil {
		return r.uri.String()
	}
	return ""
}

func (r *EResourceImpl) GetCodecRegistry() ECodecRegistry {
	if r.resourceSet != nil {
		return r.resourceSet.GetCodecRegistry()
	}
	return GetCodecRegistry()
}

func (r *EResourceImpl) Load() {
	r.LoadWithOptions(nil)
}

func (r *EResourceImpl) LoadWithOptions(options map[string]any) {
	if !r.isLoaded {
		uriConverter := r.getURIConverter()
		if uriConverter != nil && r.uri != nil {
			rd, err := uriConverter.CreateReader(r.uri)
			if err != nil {
				r.loadFailed("Unable to create reader for '" + r.uri.String() + "' :" + err.Error())
			} else if rd != nil {
				r.LoadWithReader(rd, options)
				if err := rd.Close(); err != nil {
					r.GetErrors().Add(NewEDiagnosticImpl("Unable to close reader for '"+r.uri.String()+"' :"+err.Error(), r.uri.String(), 0, 0))
				}
			}
		}
	}
}

func (r *EResourceImpl) LoadWithReader(rd io.Reader, options map[string]any) {
	if !r.isLoaded {
		codecs := r.GetCodecRegistry()
		if codec := codecs.GetCodec(r.uri); codec == nil {
			r.loadFailed(codecNotFoundMessage(r.uri))
		} else if decoder := codec.NewDecoder(r.AsEResource(), rd, options); decoder == nil {
			r.loadFailed("Unable to create decoder for '" + r.uriString() + "'")
		} else {
			r.isLoading = true
			ri := r.AsEResourceInternal()
			n := ri.BasicSetLoaded(true, nil)
			if r.errors != nil {
				r.errors.Clear()
			}
			if r.warnings != nil {
				r.warnings.Clear()
			}
			r.doLoadRecovering(ri, decoder)
			if n != nil {
				n.Dispatch()
			}
			r.isLoading = false
		}
	}
}

// loadFailed makes the resource loaded, with message as its only error, as EMF's ResourceImpl.load
// does when the input stream cannot be created: the load is attempted once, it was attempted again
// at each lookup of the resource in its set, each proxy resolution (audit D05). A caller that wants
// to retry calls Unload then Load.
func (r *EResourceImpl) loadFailed(message string) {
	n := r.AsEResourceInternal().BasicSetLoaded(true, nil)
	if r.warnings != nil {
		r.warnings.Clear()
	}
	errors := r.GetErrors()
	errors.Clear()
	errors.Add(NewEDiagnosticImpl(message, r.uriString(), 0, 0))
	if n != nil {
		n.Dispatch()
	}
}

// doLoadRecovering loads the resource with decoder: a panic of the decoder, on an input it does not
// expect, is an error of the resource instead of a crash of the program loading it
func (r *EResourceImpl) doLoadRecovering(ri EResourceInternal, decoder EDecoder) {
	defer func() {
		if recovered := recover(); recovered != nil {
			r.GetErrors().Add(NewEDiagnosticImpl(fmt.Sprintf("Unable to load '%s': %v", r.uriString(), recovered), r.uriString(), 0, 0))
		}
	}()
	ri.DoLoad(decoder)
}

func (r *EResourceImpl) DoLoad(decoder EDecoder) {
	decoder.DecodeResource()
}

func (r *EResourceImpl) Unload() {
	if r.isLoaded {
		n := r.BasicSetLoaded(false, nil)
		r.GetInterfaces().(EResourceInternal).DoUnload()
		if n != nil {
			n.Dispatch()
		}
	}
}

// DoUnload unloads the resource as EMF's ResourceImpl.doUnload: its contents are cleared, which
// detaches them, then each former object of the resource is made a proxy of its URI, and loses its
// adapters (unloaded). The objects were dropped without being told, and kept answering the
// resource (audit D06).
func (r *EResourceImpl) DoUnload() {
	var objects []EObject
	var fragments []string
	if r.contents != nil && !r.contents.Empty() {
		// the URIs of the objects while they are in the resource
		resource := r.AsEResource()
		for it := r.GetAllContents(); it.HasNext(); {
			if object, _ := it.Next().(EObject); object != nil && object.EResource() == resource {
				objects = append(objects, object)
				fragments = append(fragments, r.GetURIFragment(object))
			}
		}
		r.contents.Clear()
	}
	for i, object := range objects {
		r.unloaded(object.(EObjectInternal), fragments[i])
	}
	r.errors = nil
	r.warnings = nil
	if r.objectIDManager != nil {
		r.objectIDManager.Clear()
	}
	r.idMutex.Lock()
	r.idIndex = nil
	r.idMutex.Unlock()
}

// unloaded makes object, of fragment in the resource before its unload, a proxy, and removes its
// adapters, as EMF's ResourceImpl.unloaded.
func (r *EResourceImpl) unloaded(object EObjectInternal, fragment string) {
	// the URI of an unresolved containment proxy is kept
	if !object.EIsProxy() {
		object.ESetProxyURI(NewURIBuilder(r.uri).SetFragment(fragment).URI())
	}
	object.EAdapters().Clear()
}

func (r *EResourceImpl) indexAttached(object EObject) {
	r.idMutex.Lock()
	defer r.idMutex.Unlock()
	if r.idIndex != nil {
		hasIDAttribute := object.EClass().GetEIDAttribute() != nil
		if hasIDAttribute {
			r.idless = false
		}
		if id := GetEObjectID(object); id != "" {
			if _, known := r.idIndex[id]; !known {
				r.idIndex[id] = object
			}
		} else if hasIDAttribute {
			r.unindexed = true
		}
	}
}

func (r *EResourceImpl) indexDetached(object EObject) {
	r.idMutex.Lock()
	defer r.idMutex.Unlock()
	if r.idIndex != nil {
		if id := GetEObjectID(object); id != "" && r.idIndex[id] == object {
			delete(r.idIndex, id)
		}
	}
}

func (r *EResourceImpl) hasIDIndex() bool {
	r.idMutex.Lock()
	defer r.idMutex.Unlock()
	return r.idIndex != nil
}

func (r *EResourceImpl) IsLoaded() bool {
	return r.isLoaded
}

func (r *EResourceImpl) IsLoading() bool {
	return r.isLoading
}

func (r *EResourceImpl) SetLoading(isLoading bool) {
	r.isLoading = isLoading
}

func (r *EResourceImpl) Save() {
	r.SaveWithOptions(nil)
}

// SaveWithOptions saves the resource to its uri. The codec is found before the writer is created,
// and a writer that can abort (the writer of a file) is aborted when the save fails: a failed save
// leaves the previous content of a file in place.
func (r *EResourceImpl) SaveWithOptions(options map[string]any) {
	uriConverter := r.getURIConverter()
	if uriConverter != nil && r.uri != nil {
		if r.GetCodecRegistry().GetCodec(r.uri) == nil {
			errors := r.GetErrors()
			errors.Clear()
			errors.Add(NewEDiagnosticImpl(codecNotFoundMessage(r.uri), r.uriString(), 0, 0))
			return
		}
		w, err := uriConverter.CreateWriter(r.uri)
		if err != nil {
			errors := r.GetErrors()
			errors.Clear()
			errors.Add(NewEDiagnosticImpl("Unable to create writer for '"+r.uri.String()+"' :"+err.Error(), r.uri.String(), 0, 0))
		} else if w != nil {
			aborter, _ := w.(writerAborter)
			saved := false
			defer func() {
				// a save that panics does not replace the content either, and its writer is closed
				// (audit D13)
				if !saved {
					if aborter != nil {
						_ = aborter.Abort()
					} else {
						_ = w.Close()
					}
				}
			}()
			r.SaveWithWriter(w, options)
			saved = true
			if aborter != nil && !r.GetErrors().Empty() {
				if err := aborter.Abort(); err != nil {
					r.GetErrors().Add(NewEDiagnosticImpl("Unable to abort writer for '"+r.uri.String()+"' :"+err.Error(), r.uri.String(), 0, 0))
				}
			} else if err := w.Close(); err != nil {
				r.GetErrors().Add(NewEDiagnosticImpl("Unable to close writer for '"+r.uri.String()+"' :"+err.Error(), r.uri.String(), 0, 0))
			}
		}
	}
}

func (r *EResourceImpl) SaveWithWriter(w io.Writer, options map[string]any) {
	codecs := r.GetCodecRegistry()
	if codec := codecs.GetCodec(r.uri); codec == nil {
		errors := r.GetErrors()
		errors.Clear()
		errors.Add(NewEDiagnosticImpl(codecNotFoundMessage(r.uri), r.uriString(), 0, 0))
	} else if encoder := codec.NewEncoder(r.AsEResource(), w, options); encoder == nil {
		errors := r.GetErrors()
		errors.Clear()
		errors.Add(NewEDiagnosticImpl("Unable to create encoder for '"+r.uriString()+"'", r.uriString(), 0, 0))
	} else {
		if r.errors != nil {
			r.errors.Clear()
		}
		if r.warnings != nil {
			r.warnings.Clear()
		}
		r.GetInterfaces().(EResourceInternal).DoSave(encoder)
	}
}

func (r *EResourceImpl) DoSave(encoder EEncoder) {
	encoder.EncodeResource()
}

func (r *EResourceImpl) GetErrors() EList {
	if r.errors == nil {
		r.errors = newResourceDiagnostics(r, RESOURCE__ERRORS)
	}
	return r.errors
}

func (r *EResourceImpl) GetWarnings() EList {
	if r.warnings == nil {
		r.warnings = newResourceDiagnostics(r, RESOURCE__WARNINGS)
	}
	return r.warnings
}

func (r *EResourceImpl) BasicSetLoaded(isLoaded bool, msgs ENotificationChain) ENotificationChain {
	notifications := msgs
	oldLoaded := r.isLoaded
	r.isLoaded = isLoaded
	if r.ENotificationRequired() {
		if notifications == nil {
			notifications = NewNotificationChain()
		}
		notifications.Add(newResourceNotification(r.GetInterfaces().(ENotifier), RESOURCE__IS_LOADED, SET, oldLoaded, r.isLoaded, -1))
	}
	return notifications
}

func (r *EResourceImpl) BasicSetResourceSet(resourceSet EResourceSet, msgs ENotificationChain) ENotificationChain {
	notifications := msgs
	oldAbstractResourceSet := r.resourceSet
	if oldAbstractResourceSet != nil {
		l := oldAbstractResourceSet.GetResources().(ENotifyingList)
		notifications = l.RemoveWithNotification(r.GetInterfaces().(ENotifier), notifications)
	}
	r.resourceSet = resourceSet
	if r.ENotificationRequired() {
		if notifications == nil {
			notifications = NewNotificationChain()
		}
		notifications.Add(newResourceNotification(r.GetInterfaces().(ENotifier), RESOURCE__RESOURCE_SET, SET, oldAbstractResourceSet, resourceSet, -1))
	}
	return notifications
}

func (r *EResourceImpl) SetObjectIDManager(objectIDManager EObjectIDManager) {
	r.objectIDManager = objectIDManager
}

func (r *EResourceImpl) GetObjectIDManager() EObjectIDManager {
	return r.objectIDManager
}
