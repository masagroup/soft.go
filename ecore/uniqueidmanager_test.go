package ecore

import (
	"errors"
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIncrementalIDManagerRegister(t *testing.T) {
	m := NewIncrementalIDManager()
	mockObject := NewMockEObject(t)
	mockOther := NewMockEObject(t)
	m.Register(mockObject)

	assert.Equal(t, int64(0), m.GetID(mockObject))
	assert.Nil(t, m.GetID(mockOther))

	assert.Equal(t, mockObject, m.GetEObject(0))
	assert.Nil(t, m.GetEObject(""))
	assert.Nil(t, m.GetEObject(3))

	m.Register(mockOther)
	assert.Equal(t, int64(1), m.GetID(mockOther))
}

func TestIncrementalIDManagerUnRegister(t *testing.T) {
	m := NewIncrementalIDManager()

	// register object
	mockObject := NewMockEObject(t)
	m.Register(mockObject)
	id := m.GetID(mockObject)
	assert.Equal(t, int64(0), id)
	assert.Nil(t, m.GetDetachedID(mockObject))

	// unregister object
	m.UnRegister(mockObject)
	assert.Nil(t, m.GetID(mockObject))
	assert.Equal(t, id, m.GetDetachedID(mockObject))

	// register again and check it was detached
	m.Register(mockObject)
	assert.Equal(t, id, m.GetID(mockObject))
}

func TestIncrementalIDManagerSetID(t *testing.T) {
	m := NewIncrementalIDManager()
	mockObject := NewMockEObject(t)

	for _, test := range []struct {
		inputID     any
		expectedErr error
		expectedID  any
	}{
		{nil, nil, nil},
		{int(1), nil, int64(1)},
		{int8(1), nil, int64(1)},
		{int16(1), nil, int64(1)},
		{int32(1), nil, int64(1)},
		{int64(1), nil, int64(1)},
		{uint(1), nil, int64(1)},
		{uint8(1), nil, int64(1)},
		{uint16(1), nil, int64(1)},
		{uint32(1), nil, int64(1)},
		{uint64(1), nil, int64(1)},
		{"1", nil, int64(1)},
		{true, errors.New("id:'true' not supported by IncrementalIDManager"), int64(1)},
	} {
		assert.Equal(t, test.expectedErr, m.SetID(mockObject, test.inputID))
		assert.Equal(t, test.expectedID, m.GetID(mockObject))
	}

	mockOther := NewMockEObject(t)
	m.Register(mockOther)
	assert.Equal(t, int64(2), m.GetID(mockOther))
}

// An id out of the range of the incremental manager, negative or beyond MaxInt64, or a text that is
// not the canonical decimal of an id, is an error: it removed the id of the object, or gave several
// fragments to an object (audit D15). nil removes the id.
func TestIncrementalIDManagerSetIDOutOfRange(t *testing.T) {
	m := NewIncrementalIDManager()
	mockObject := NewMockEObject(t)
	require.NoError(t, m.SetID(mockObject, 100))
	for _, id := range []any{uint64(math.MaxUint64), uint(math.MaxInt64) + 1, -1, int64(-5), int8(-1), "-1", "+100", "0100", " 100"} {
		assert.Error(t, m.SetID(mockObject, id), "%v", id)
		assert.Equal(t, int64(100), m.GetID(mockObject), "%v", id)
	}
	assert.Equal(t, mockObject, m.GetEObject("100"))
	assert.Equal(t, mockObject, m.GetEObject(uint64(100)))
	for _, id := range []any{"+100", "0100", -1, uint64(math.MaxUint64)} {
		assert.Nil(t, m.GetEObject(id), "%v", id)
	}
	require.NoError(t, m.SetID(mockObject, "0"))
	assert.Equal(t, int64(0), m.GetID(mockObject))
	require.NoError(t, m.SetID(mockObject, nil))
	assert.Nil(t, m.GetID(mockObject))
}

// An object attached again does not take its detached id back from the object that has it now: it
// gets a new id (audit D15).
func TestIncrementalIDManagerRegisterDetachedIDTaken(t *testing.T) {
	m := NewIncrementalIDManager()
	b := NewMockEObject(t)
	d := NewMockEObject(t)
	require.NoError(t, m.SetID(b, 100))
	m.UnRegister(b)
	require.NoError(t, m.SetID(d, 100))
	m.Register(b)
	assert.Equal(t, int64(100), m.GetID(d))
	assert.Equal(t, d, m.GetEObject(100))
	assert.Equal(t, int64(101), m.GetID(b))
	assert.Equal(t, b, m.GetEObject(101))
	assert.Nil(t, m.GetDetachedID(b))
	m.UnRegister(b)
	assert.Equal(t, int64(101), m.GetDetachedID(b))
}

func TestIncrementalIDManagerClear(t *testing.T) {
	m := NewIncrementalIDManager()
	mockObject := NewMockEObject(t)

	err := m.SetID(mockObject, 2)
	assert.Nil(t, err)
	assert.Equal(t, int64(2), m.GetID(mockObject))

	m.Clear()
	assert.Equal(t, nil, m.GetID(mockObject))
}

func TestUUIDManagerRegister(t *testing.T) {
	m := NewUUIDManager()
	mockObject := NewMockEObject(t)
	mockOther := NewMockEObject(t)
	m.Register(mockObject)

	id := m.GetID(mockObject)
	uuid := id.(uuid.UUID)

	assert.NotNil(t, id)
	assert.Nil(t, m.GetID(mockOther))

	assert.Equal(t, mockObject, m.GetEObject(id))
	assert.Equal(t, mockObject, m.GetEObject(uuid))
	assert.Equal(t, mockObject, m.GetEObject(uuid[:]))
	assert.Nil(t, m.GetEObject(""))
	assert.Nil(t, m.GetEObject(3))

}

func TestUUIDManagerUnRegister(t *testing.T) {
	m := NewUUIDManager()

	// register object
	mockObject := NewMockEObject(t)
	m.Register(mockObject)

	id := m.GetID(mockObject)
	assert.NotNil(t, id)
	assert.Nil(t, m.GetDetachedID(mockObject))

	// unregister
	m.UnRegister(mockObject)
	assert.Nil(t, m.GetID(mockObject))
	assert.Equal(t, id, m.GetDetachedID(mockObject))

	// register again and check it was detached
	m.Register(mockObject)
	assert.Equal(t, id, m.GetID(mockObject))
}

func TestULIDManagerRegister(t *testing.T) {
	m := NewULIDManager()
	mockObject := NewMockEObject(t)
	mockOther := NewMockEObject(t)
	m.Register(mockObject)

	id := m.GetID(mockObject)
	ulid := id.(ulid.ULID)
	assert.NotNil(t, id)
	assert.Nil(t, m.GetID(mockOther))

	assert.Equal(t, mockObject, m.GetEObject(id))
	assert.Equal(t, mockObject, m.GetEObject(ulid))
	assert.Equal(t, mockObject, m.GetEObject(ulid[:]))
	assert.Nil(t, m.GetEObject(""))
	assert.Nil(t, m.GetEObject(3))
}

// detachedCount returns the number of detached ids of m, once the cleanups of the dead objects ran
func detachedCount(m *IncrementalIDManager) int {
	count := func() int {
		m.mutex.RLock()
		defer m.mutex.RUnlock()
		return len(m.detachedToID)
	}
	for deadline := time.Now().Add(5 * time.Second); count() > 0 && time.Now().Before(deadline); {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	return count()
}

// registerAndDrop registers then unregisters n new objects, which are dropped
func registerAndDrop(m *IncrementalIDManager, n int) {
	for range n {
		o := NewDynamicEObjectImpl()
		m.Register(o)
		m.UnRegister(o)
	}
}

// a new object never receives the id of a dead object detached before, and the detached ids of dead
// objects are removed: they were keyed by an address that a new object reuses, and kept for ever
// (audit D02)
func TestUniqueIDManager_DetachedIDsOfDeadObjects(t *testing.T) {
	m := NewIncrementalIDManager()
	registerAndDrop(m, 1000)
	require.Equal(t, 0, detachedCount(m))

	// the new objects are allocated where the dead ones were
	for range 1000 {
		o := NewDynamicEObjectImpl()
		m.Register(o)
		require.GreaterOrEqual(t, m.GetID(o), int64(1000), "an id of a dead object")
	}
}

// an object detached and attached again gets its id back, as many times as it is detached
func TestUniqueIDManager_DetachedIDOfLiveObject(t *testing.T) {
	m := NewIncrementalIDManager()
	o := NewDynamicEObjectImpl()
	m.Register(o)
	id := m.GetID(o)
	for range 3 {
		m.UnRegister(o)
		assert.Nil(t, m.GetID(o))
		assert.Equal(t, id, m.GetDetachedID(o))
		m.Register(o)
		assert.Equal(t, id, m.GetID(o))
		assert.Nil(t, m.GetDetachedID(o))
	}
	m.UnRegister(o)
	assert.Equal(t, id, m.GetDetachedID(o))
	runtime.KeepAlive(o)
}
