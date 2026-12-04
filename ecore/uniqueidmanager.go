package ecore

import (
	"fmt"
	"math"
	"reflect"
	"runtime"
	"strconv"
	"sync"
	"weak"

	"github.com/google/uuid"
	"github.com/oklog/ulid/v2"
)

// detachedID is the id of an object detached from its resource, kept to give it back when the
// object is attached again. It is keyed by the address of the object, which a dead object leaves
// to a new one: ref tells whether the object is still the same, and a cleanup removes the entry
// when the object dies (audit D02).
type detachedID[ID comparable] struct {
	ref      weak.Pointer[byte]
	id       ID
	attached bool // the object is attached again: the entry stays for its next detach
}

// detachedCleanup is the argument of the cleanup of a detached id: its key, and the object it was
// for, as the entry of the key may be another one by then
type detachedCleanup struct {
	key uintptr
	ref weak.Pointer[byte]
}

type UniqueIDManager[ID comparable] struct {
	detachedToID map[uintptr]*detachedID[ID]
	objectToID   map[EObject]ID
	idToObject   map[ID]EObject
	newID        func() ID
	isValidID    func(ID) bool
	getID        func(any) (ID, error)
	setID        func(ID)
	mutex        sync.RWMutex
}

func NewUniqueIDManager[ID comparable](newID func() ID, isValidID func(ID) bool, getID func(any) (ID, error), setID func(ID)) *UniqueIDManager[ID] {
	return &UniqueIDManager[ID]{
		detachedToID: map[uintptr]*detachedID[ID]{},
		objectToID:   map[EObject]ID{},
		idToObject:   map[ID]EObject{},
		newID:        newID,
		isValidID:    isValidID,
		getID:        getID,
		setID:        setID,
	}
}

func (m *UniqueIDManager[ID]) Clear() {
	m.mutex.Lock()
	m.detachedToID = map[uintptr]*detachedID[ID]{}
	m.objectToID = map[EObject]ID{}
	m.idToObject = map[ID]EObject{}
	m.mutex.Unlock()
}

func (m *UniqueIDManager[ID]) setObjectID(eObject EObject, newID ID) {
	if oldID, isOldID := m.objectToID[eObject]; isOldID {
		delete(m.idToObject, oldID)
	}

	if m.isValidID(newID) {
		// an id has one object : its previous one loses it
		if previous, isPrevious := m.idToObject[newID]; isPrevious && previous != eObject {
			delete(m.objectToID, previous)
		}
		m.setID(newID)
		m.objectToID[eObject] = newID
		m.idToObject[newID] = eObject
	} else {
		delete(m.objectToID, eObject)
	}
}

// getPointer returns the address of eObject, and the pointer to it
func (m *UniqueIDManager[ID]) getPointer(eObject EObject) (uintptr, *byte) {
	pointer := reflect.ValueOf(eObject).UnsafePointer()
	return uintptr(pointer), (*byte)(pointer)
}

// getDetached returns the detached id of eObject, nil if it has none: an entry of its address for
// a dead object is removed
func (m *UniqueIDManager[ID]) getDetached(eObject EObject) *detachedID[ID] {
	key, pointer := m.getPointer(eObject)
	detached := m.detachedToID[key]
	if detached != nil && detached.ref.Value() != pointer {
		delete(m.detachedToID, key)
		detached = nil
	}
	return detached
}

func (m *UniqueIDManager[ID]) Register(eObject EObject) {
	m.mutex.Lock()
	if _, isID := m.objectToID[eObject]; !isID {
		var newID ID
		if detached := m.getDetached(eObject); detached != nil && !detached.attached {
			detached.attached = true
			newID = detached.id
			if m.isTaken(newID, eObject) {
				// a detached id given to another object since stays with it (audit D15)
				newID = m.newID()
			}
		} else {
			newID = m.newID()
		}
		m.setObjectID(eObject, newID)
	}
	m.mutex.Unlock()
}

// isTaken tells whether id is the id of another object than eObject
func (m *UniqueIDManager[ID]) isTaken(id ID, eObject EObject) bool {
	other, isOther := m.idToObject[id]
	return isOther && other != eObject
}

func (m *UniqueIDManager[ID]) UnRegister(eObject EObject) {
	m.mutex.Lock()
	if id, isID := m.objectToID[eObject]; isID {
		delete(m.idToObject, id)
		delete(m.objectToID, eObject)
		if detached := m.getDetached(eObject); detached != nil {
			detached.id, detached.attached = id, false
		} else {
			key, pointer := m.getPointer(eObject)
			ref := weak.Make(pointer)
			m.detachedToID[key] = &detachedID[ID]{ref: ref, id: id}
			// one cleanup per object, whatever the number of its detaches
			runtime.AddCleanup(pointer, m.removeDetached, detachedCleanup{key: key, ref: ref})
		}
	}
	m.mutex.Unlock()
}

// removeDetached removes the detached id of a dead object
func (m *UniqueIDManager[ID]) removeDetached(cleanup detachedCleanup) {
	m.mutex.Lock()
	if detached := m.detachedToID[cleanup.key]; detached != nil && detached.ref == cleanup.ref {
		delete(m.detachedToID, cleanup.key)
	}
	m.mutex.Unlock()
}

func (m *UniqueIDManager[ID]) SetID(eObject EObject, id any) error {
	m.mutex.Lock()
	newID, err := m.getID(id)
	if err == nil {
		m.setObjectID(eObject, newID)
	}
	m.mutex.Unlock()
	return err
}

func (m *UniqueIDManager[ID]) GetID(eObject EObject) any {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	if id, isPresent := m.objectToID[eObject]; isPresent {
		return id
	}
	return nil
}

func (m *UniqueIDManager[ID]) GetEObject(id any) EObject {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	if v, err := m.getID(id); err == nil {
		return m.idToObject[v]
	}
	return nil
}

func (m *UniqueIDManager[ID]) GetDetachedID(eObject EObject) any {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	key, pointer := m.getPointer(eObject)
	if detached := m.detachedToID[key]; detached != nil && !detached.attached && detached.ref.Value() == pointer {
		return detached.id
	}
	return nil
}

type UUIDManager = UniqueIDManager[uuid.UUID]

func NewUUIDManager() *UUIDManager {
	return NewUniqueIDManager(
		func() uuid.UUID {
			return uuid.New()
		},
		func(u uuid.UUID) bool {
			return true
		},
		func(a any) (uuid.UUID, error) {
			switch v := a.(type) {
			case string:
				return uuid.Parse(v)
			case []byte:
				return uuid.FromBytes(v)
			case uuid.UUID:
				return v, nil
			default:
				return uuid.UUID{}, fmt.Errorf("id:'%v' not supported by UUIDManager", a)
			}
		},
		func(s uuid.UUID) {
		},
	)
}

type ULIDManager = UniqueIDManager[ulid.ULID]

func NewULIDManager() *ULIDManager {
	return NewULIDManagerWithGenerator(ulid.Make)
}

// NewULIDManagerWithGenerator returns a ULID manager creating the ids of the objects with newID.
func NewULIDManagerWithGenerator(newID func() ulid.ULID) *ULIDManager {
	return NewUniqueIDManager(
		newID,
		func(u ulid.ULID) bool {
			return true
		},
		func(a any) (ulid.ULID, error) {
			switch v := a.(type) {
			case string:
				return ulid.Parse(v)
			case []byte:
				u := ulid.ULID{}
				err := u.UnmarshalBinary(v)
				return u, err
			case ulid.ULID:
				return v, nil
			default:
				return ulid.ULID{}, fmt.Errorf("id:'%v' not supported by UUIDManager", a)
			}
		},
		func(s ulid.ULID) {
		},
	)
}

type IncrementalIDManager = UniqueIDManager[int64]

func NewIncrementalIDManager() *IncrementalIDManager {
	currentID := int64(0)
	return NewUniqueIDManager(
		func() int64 {
			id := currentID
			currentID++
			return id
		},
		func(i int64) bool {
			return i >= 0
		},
		func(id any) (int64, error) {
			// nil removes the id; another id out of range, negative or beyond MaxInt64, or a text
			// other than the decimal of an id, is an error: it removed the id, or gave an object
			// several fragments (audit D15)
			var v int64
			switch i := id.(type) {
			case nil:
				return -1, nil
			case string:
				parsed, err := strconv.ParseInt(i, 10, 64)
				if err != nil {
					return 0, err
				}
				if strconv.FormatInt(parsed, 10) != i {
					return 0, fmt.Errorf("id:'%v' is not the decimal of an id", id)
				}
				v = parsed
			case uint:
				if uint64(i) > math.MaxInt64 {
					return 0, fmt.Errorf("id:'%v' out of range", id)
				}
				v = int64(i)
			case uint64:
				if i > math.MaxInt64 {
					return 0, fmt.Errorf("id:'%v' out of range", id)
				}
				v = int64(i)
			case uint32:
				v = int64(i)
			case uint16:
				v = int64(i)
			case uint8:
				v = int64(i)
			case int:
				v = int64(i)
			case int64:
				v = i
			case int32:
				v = int64(i)
			case int16:
				v = int64(i)
			case int8:
				v = int64(i)
			default:
				return 0, fmt.Errorf("id:'%v' not supported by IncrementalIDManager", id)
			}
			if v < 0 {
				return 0, fmt.Errorf("id:'%v' out of range", id)
			}
			return v, nil
		},
		func(id int64) {
			currentID = max(id+1, currentID)
		},
	)
}
