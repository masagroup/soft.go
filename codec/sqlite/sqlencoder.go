package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/masagroup/soft.go/ecore"
	"github.com/ugurcsen/gods-generic/maps/linkedhashmap"
	"go.uber.org/zap"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

type sqlEncoderFeatureData struct {
	schema      *sqlFeatureSchema
	featureID   int64
	dataType    ecore.EDataType
	factory     ecore.EFactory
	isTransient bool
}

type sqlEncoderClassData struct {
	id        int64
	schema    *sqlClassSchema
	hierarchy []ecore.EClass
	// features declared by the class
	features *linkedhashmap.Map[ecore.EStructuralFeature, *sqlEncoderFeatureData]
	// features inherited from the super types : the data of their declaring class,
	// with their feature id in this class
	inherited map[ecore.EStructuralFeature]*sqlEncoderFeatureData
}

// getFeatureData returns the data of a feature declared or inherited by the class
func (c *sqlEncoderClassData) getFeatureData(eFeature ecore.EStructuralFeature) (*sqlEncoderFeatureData, bool) {
	if featureData, isFeatureData := c.features.Get(eFeature); isFeatureData {
		return featureData, true
	}
	featureData, isFeatureData := c.inherited[eFeature]
	return featureData, isFeatureData
}

type EncoderIDManager interface {
	CodecIDManager
	// Returns package id , decoded as true if package is already encoded otherwise false
	GetPackageID(ecore.EPackage) (int64, bool)
	// Returns object id , decoded as true if package is already encoded otherwise false
	GetObjectID(ecore.EObject) (int64, bool)
	// Returns class id , decoded as true if package is already encoded otherwise false
	GetClassID(ecore.EClass) (int64, bool)
	// Returns enum literal id , decoded as true if package is already encoded otherwise false
	GetEnumLiteralID(ecore.EEnumLiteral) (int64, bool)
}

type sqlEncoderIDManagerImpl struct {
	packages     map[ecore.EPackage]int64
	classes      map[ecore.EClass]int64
	objects      map[ecore.EObject]int64
	enumLiterals map[ecore.EEnumLiteral]int64
}

func newSQLEncoderIDManager() EncoderIDManager {
	return &sqlEncoderIDManagerImpl{
		packages:     map[ecore.EPackage]int64{},
		classes:      map[ecore.EClass]int64{},
		objects:      map[ecore.EObject]int64{},
		enumLiterals: map[ecore.EEnumLiteral]int64{},
	}
}

func (r *sqlEncoderIDManagerImpl) SetPackageID(p ecore.EPackage, id int64) {
	r.packages[p] = id
}

func (r *sqlEncoderIDManagerImpl) GetPackageID(p ecore.EPackage) (id int64, b bool) {
	id, b = r.packages[p]
	return
}

func (r *sqlEncoderIDManagerImpl) SetObjectID(o ecore.EObject, id int64) {
	// store it in map
	r.objects[o] = id
	// set sql id if created object is an sql object
	if sqlObject, _ := o.(Object); sqlObject != nil {
		sqlObject.SetSQLID(id)
	}
}

func (r *sqlEncoderIDManagerImpl) GetObjectID(o ecore.EObject) (id int64, b bool) {
	if id, b = r.objects[o]; !b {
		if sqlObject, _ := o.(Object); sqlObject != nil {
			id = sqlObject.GetSQLID()
		}
	}
	return
}

func (r *sqlEncoderIDManagerImpl) SetClassID(c ecore.EClass, id int64) {
	r.classes[c] = id
}

func (r *sqlEncoderIDManagerImpl) GetClassID(c ecore.EClass) (id int64, b bool) {
	id, b = r.classes[c]
	return
}

func (r *sqlEncoderIDManagerImpl) SetEnumLiteralID(e ecore.EEnumLiteral, id int64) {
	r.enumLiterals[e] = id
}

func (r *sqlEncoderIDManagerImpl) GetEnumLiteralID(e ecore.EEnumLiteral) (id int64, b bool) {
	id, b = r.enumLiterals[e]
	return
}

type sqlEncoderObjectManager struct {
}

func newSqlEncoderObjectManager() *sqlEncoderObjectManager {
	return &sqlEncoderObjectManager{}
}

func (r *sqlEncoderObjectManager) registerObject(ecore.EObject, bool) {
}

type sqlEncoderLock struct {
	mutex    *sync.Mutex
	refCount atomic.Int64
}

type sqlEncoderLockManager struct {
	mutex sync.Mutex
	locks map[any]*sqlEncoderLock
	pool  sync.Pool
}

func newSqlEncoderLockManager() *sqlEncoderLockManager {
	return &sqlEncoderLockManager{
		locks: map[any]*sqlEncoderLock{},
		pool: sync.Pool{
			New: func() any {
				return &sync.Mutex{}
			},
		},
	}
}

func (l *sqlEncoderLockManager) aquireMutex(object any) *sync.Mutex {
	l.mutex.Lock()
	lock := l.locks[object]
	if lock == nil {
		mutex := l.pool.Get().(*sync.Mutex)
		lock = &sqlEncoderLock{mutex: mutex}
		l.locks[object] = lock
	}
	lock.refCount.Add(1)
	l.mutex.Unlock()
	return lock.mutex
}

func (l *sqlEncoderLockManager) releaseMutex(object any) *sync.Mutex {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if lock := l.locks[object]; lock != nil {
		if lock.refCount.Add(-1) == 0 {
			l.pool.Put(lock.mutex)
			delete(l.locks, object)
		}
		return lock.mutex
	}
	return nil
}

func (l *sqlEncoderLockManager) lock(object any) {
	if mutex := l.aquireMutex(object); mutex != nil {
		mutex.Lock()
	}
}

func (l *sqlEncoderLockManager) unlock(object any) {
	if mutex := l.releaseMutex(object); mutex != nil {
		mutex.Unlock()
	}
}

type sqlEncoder struct {
	*sqlBase
	isForced         bool
	isKeepDefaults   bool
	classDataMap     map[ecore.EClass]*sqlEncoderClassData
	sqlIDManager     EncoderIDManager
	sqlObjectManager sqlObjectManager
	sqlLockManager   *sqlEncoderLockManager
	encoderLogger    *zap.Logger
	deferred         *sqlDeferredReferences
	// lockWaitStart is the time, in Unix nanoseconds, since which the encoder waits for the lock of
	// an object, 0 while it does not: the operations of a store waiting for its writer give up
	// only when it waits for a lock that they may hold (audit I03)
	lockWaitStart atomic.Int64
	// encoded, when set, collects the objects the encoder registers, and those it registers with
	// their store once encoded: a store forgets them when its operation fails (audit I09)
	encoded *sqlEncodedObjects
	// isObjectIDRowID is true when the ids of the objects are their row ids in the objects table
	// (OPTION_OBJECT_ID is its key column): an object with an integer id is written with it
	isObjectIDRowID bool
}

// objectRowID returns the row id of eObject in the objects table when the ids of the objects are
// their row ids and its id is an integer, not negative; false for a new row id
func (e *sqlEncoder) objectRowID(eObject ecore.EObject) (int64, bool) {
	if !e.isObjectIDRowID {
		return 0, false
	}
	var rowID int64
	switch v := e.objectIDManager.GetID(eObject).(type) {
	case int64:
		rowID = v
	case int:
		rowID = int64(v)
	case int32:
		rowID = int64(v)
	case int16:
		rowID = int64(v)
	case uint32:
		rowID = int64(v)
	case uint16:
		rowID = int64(v)
	case uint64:
		if v > math.MaxInt64 {
			return 0, false
		}
		rowID = int64(v)
	default:
		return 0, false
	}
	return rowID, rowID >= 0
}

// encodedObjectID returns the row id of eObject if it is encoded
func (e *sqlEncoder) encodedObjectID(eObject ecore.EObject) (int64, bool) {
	sqlID, isSQLID := e.sqlIDManager.GetObjectID(eObject)
	// an Object has its row id, 0 when it has none
	return sqlID, isSQLID || sqlID != 0
}

// sqlEncodedObjects are the objects registered by an encoder, and those registered with their
// store once encoded, in their order.
type sqlEncodedObjects struct {
	registered []sqlEncodedObject
	stored     []ecore.EObject
}

// sqlEncodedObject is an object registered by an encoder with id, and the id it had before, 0 for
// none: the id of an Object, which it keeps.
type sqlEncodedObject struct {
	object     ecore.EObject
	id         int64
	previousID int64
}

// sqlDeferredTarget is the encoded value of a reference to an object of the encoded resource not
// encoded yet: its id is written once all the objects are encoded.
type sqlDeferredTarget struct {
	object   ecore.EObject
	isObject bool // a reference written as the id of a row of the objects table, not as a text
}

// placeholder returns the value of the cell until the id of the target is written
func (t sqlDeferredTarget) placeholder() any {
	if t.isObject {
		return nil
	}
	return ""
}

// sqlDeferredReference is the cell of a reference whose target was not encoded yet: the column of
// the row of objectID, at idx in a list table
type sqlDeferredReference struct {
	table    *sqlTable
	column   *sqlColumn
	objectID int64
	idx      float64
	isList   bool
	target   sqlDeferredTarget
}

// sqlDeferredReferences are the references to the objects of resource encoded after them
type sqlDeferredReferences struct {
	resource   ecore.EResource
	mutex      sync.Mutex
	references []sqlDeferredReference
}

// isDeferred returns true if a reference to eObject, not encoded yet, is written once it is
func (e *sqlEncoder) isDeferred(eObject ecore.EObject) bool {
	return e.deferred != nil && !eObject.EIsProxy() && eObject.EResource() == e.deferred.resource
}

func (e *sqlEncoder) deferReference(reference sqlDeferredReference) {
	e.deferred.mutex.Lock()
	e.deferred.references = append(e.deferred.references, reference)
	e.deferred.mutex.Unlock()
}

// encodeDeferredReferences writes the references to the objects encoded after them
func (e *sqlEncoder) encodeDeferredReferences() error {
	// encoding a target may defer references
	for i := 0; i < len(e.deferred.references); i++ {
		reference := e.deferred.references[i]
		var value any
		if sqlID, isEncoded := e.encodedObjectID(reference.target.object); isEncoded {
			if reference.target.isObject {
				value = sqlID
			} else {
				value = strconv.FormatInt(sqlID, 10)
			}
		} else if reference.target.isObject {
			// not encoded : not in the contents of the resource, written without container
			sqlID, err := e.encodeObject(reference.target.object, -1, -1)
			if err != nil {
				return err
			}
			value = sqlID
		} else {
			// not encoded : not in the contents of the resource
			value = e.relativizeURI(ecore.GetURI(reference.target.object)).String()
		}
		query := "UPDATE " + sqlEscapeIdentifier(reference.table.name) + " SET " + sqlEscapeIdentifier(reference.column.columnName) + "=? WHERE " + reference.table.keyName() + "=?"
		args := []any{value, reference.objectID}
		if reference.isList {
			query += " AND idx=?"
			args = append(args, reference.idx)
		}
		if err := e.executeQuery(query, &sqlitex.ExecOptions{Args: args}); err != nil {
			return err
		}
	}
	return nil
}

func (e *sqlEncoder) setLogger(logger *zap.Logger) {
	e.sqlBase.setLogger(logger)
	e.encoderLogger = logger.Named("encoder")
}

func (e *sqlEncoder) encodeVersion() error {
	if !e.isForced {
		var version int64
		if err := e.executeQueryTransient("PRAGMA user_version;", &sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				version = stmt.ColumnInt64(0)
				return nil
			},
		}); err != nil {
			return err
		}
		// already encoded
		if version == e.codecVersion {
			return nil
		}
	}
	// encode
	return e.executeQueryTransient(fmt.Sprintf(`PRAGMA user_version = %v;`, e.codecVersion), nil)
}

func (e *sqlEncoder) encodeSchema() error {
	// tables
	for _, table := range []*sqlTable{
		e.schema.propertiesTable,
		e.schema.packagesTable,
		e.schema.classesTable,
		e.schema.objectsTable,
		e.schema.contentsTable,
		e.schema.enumsTable,
	} {
		if err := e.executeQueryScript(table.createQuery(), nil); err != nil {
			return err
		}
	}
	return nil
}

func (e *sqlEncoder) encodeProperties() (err error) {
	previous := map[string]string{}
	if !e.isForced {
		previous, err = e.decodeProperties()
		if err != nil {
			return err
		}
	}
	properties := map[string]string{}
	if len(e.objectIDName) > 0 {
		properties["objectID"] = e.objectIDName
	}
	if e.isContainerID {
		properties["containerID"] = "true"
	}
	if e.isQualifiedTables {
		properties["qualifiedTables"] = "true"
	}

	query := e.schema.propertiesTable.insertOrReplaceQuery()
	// by key: the rows are in the same order at each encoding
	for _, k := range slices.Sorted(maps.Keys(properties)) {
		if v := properties[k]; previous[k] != v {
			if err := e.executeQuery(query, &sqlitex.ExecOptions{
				Args: []any{k, v},
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *sqlEncoder) encodeContent(eObject ecore.EObject) error {
	objectID, err := e.encodeObject(eObject, -1, -1)
	if err != nil {
		return err
	}
	return e.executeQuery(e.schema.contentsTable.insertQuery(), &sqlitex.ExecOptions{Args: []any{objectID}})
}

type ptrField struct{ ptr any }

func (f ptrField) String() string {
	return fmt.Sprintf("%p", f.ptr)
}

func (e *sqlEncoder) shouldEncodeFeature(eObject ecore.EObject, eFeature ecore.EStructuralFeature) bool {
	return eObject.EIsSet(eFeature) || (e.isKeepDefaults && len(eFeature.GetDefaultValueLiteral()) > 0)
}

func (e *sqlEncoder) encodeObject(eObject ecore.EObject, sqlContainerID int64, containerFeatureID int64) (id int64, err error) {
	logger := e.encoderLogger.With(zap.Stringer("object", ptrField{eObject}), zap.String("class", eObject.EClass().GetName()))
	logger.Debug("object encode")
	sqlObjectID, isSqlObjectID := e.sqlIDManager.GetObjectID(eObject)
	if !isSqlObjectID {
		e.sqlLockManager.lock(eObject)
		defer e.sqlLockManager.unlock(eObject)

		// object may be encoded in another goroutine
		sqlObjectID, isSqlObjectID = e.sqlIDManager.GetObjectID(eObject)
		if isSqlObjectID {
			logger.Debug("object encoded in another goroutine", zap.Int64("id", sqlObjectID))
			return sqlObjectID, nil
		}

		logger.Debug("object encoding")

		// encode object class
		eClass := eObject.EClass()
		classData, err := e.encodeClass(eClass)
		if err != nil {
			return -1, fmt.Errorf("getData('%s') error : %w", eClass.GetName(), err)
		}

		// args
		args := []any{}
		// object id
		previousID := sqlObjectID
		if sqlObjectID != 0 {
			args = append(args, sqlObjectID)
		} else if rowID, isRowID := e.objectRowID(eObject); isRowID {
			// its id, which may be 0
			args = append(args, rowID)
		} else {
			args = append(args, nil)
		}
		// class id
		args = append(args, classData.id)
		// container and container feature id
		if e.isContainerID {
			if sqlContainerID >= 0 {
				args = append(args, sqlContainerID, containerFeatureID)
			} else {
				args = append(args, nil, nil)
			}
		}
		// object id is serialized only if we have an id manager and
		// a corresponding column in objects table
		if e.isObjectID {
			// NULL for an object without id, not "<nil>"
			if objectID := e.objectIDManager.GetID(eObject); objectID != nil {
				args = append(args, fmt.Sprintf("%v", objectID))
			} else {
				args = append(args, nil)
			}
		}

		// query
		if err := e.executeQuery(
			e.schema.objectsTable.insertQuery(),
			&sqlitex.ExecOptions{
				Args: args,
				ResultFunc: func(stmt *sqlite.Stmt) error {
					// the id given, or the new one
					sqlObjectID = stmt.ColumnInt64(0)
					return nil
				},
			}); err != nil {
			return -1, err
		}

		// register object in registry
		e.sqlIDManager.SetObjectID(eObject, sqlObjectID)
		if e.encoded != nil {
			e.encoded.registered = append(e.encoded.registered, sqlEncodedObject{eObject, sqlObjectID, previousID})
		}

		// lock object to ensure its object features values are not modified
		// while encoding, until it is registered with its store. The lock is not reentrant:
		// the object is only read meanwhile, and registered as locked
		lockProvider, locked := eObject.(ecore.ELockProvider)
		if locked {
			e.lockWaitStart.Store(time.Now().UnixNano())
			lockProvider.Lock()
			e.lockWaitStart.Store(0)
			defer lockProvider.Unlock()
		}

		// for all object hierarchy classes
		for _, eHierarchyClass := range classData.hierarchy {
			hierarchyData, err := e.getEncoderClassData(eHierarchyClass)
			if err != nil {
				return -1, err
			}
			classTable := hierarchyData.schema.table

			// encode features columnValues in table columns
			columnValues := classTable.defaultValues()
			columnValues[classTable.key.index] = sqlObjectID
			for itFeature := hierarchyData.features.Iterator(); itFeature.Next(); {
				eFeature := itFeature.Key()
				// the data of the feature in the object class : its id is the one of the object class
				featureData, _ := classData.getFeatureData(eFeature)
				if !featureData.isTransient && e.shouldEncodeFeature(eObject, eFeature) {
					if featureColumn := featureData.schema.column; featureColumn != nil {
						featureValue := eObject.EGetResolve(eFeature, false)
						columnValue, err := e.encodeFeatureValue(sqlObjectID, featureData, featureValue)
						if err != nil {
							return -1, err
						}
						if target, isDeferred := columnValue.(sqlDeferredTarget); isDeferred {
							e.deferReference(sqlDeferredReference{table: classTable, column: featureColumn, objectID: sqlObjectID, target: target})
							columnValue = target.placeholder()
						}
						columnValues[featureColumn.index] = columnValue
					} else if featureTable := featureData.schema.table; featureTable != nil {
						// feature is encoded in a external table
						featureValue := eObject.EGetResolve(eFeature, false)
						featureList, _ := featureValue.(ecore.EList)
						if featureList == nil {
							return -1, errors.New("feature value is not a list")
						}
						// for each list element, insert its value
						index := 1.0
						for value := range featureList.All() {
							converted, err := e.encodeFeatureValue(sqlObjectID, featureData, value)
							if err != nil {
								return -1, err
							}
							if target, isDeferred := converted.(sqlDeferredTarget); isDeferred {
								valueColumn := featureTable.columns[len(featureTable.columns)-1]
								e.deferReference(sqlDeferredReference{table: featureTable, column: valueColumn, objectID: sqlObjectID, idx: index, isList: true, target: target})
								converted = target.placeholder()
							}
							if err := e.executeQuery(
								featureTable.insertQuery(),
								&sqlitex.ExecOptions{Args: []any{sqlObjectID, index, converted}},
							); err != nil {
								return -1, err
							}
							index++
						}
					}
				}
			}

			// insert new row in class column
			if err := e.executeQuery(
				classTable.insertQuery(),
				&sqlitex.ExecOptions{
					Args: columnValues,
				}); err != nil {
				return -1, err
			}
		}

		// register in sql object manager
		// (must be done at the end otherwise internal data of eObject may disappear if its a EStoreEObject)
		e.sqlObjectManager.registerObject(eObject, locked)
		if e.encoded != nil {
			e.encoded.stored = append(e.encoded.stored, eObject)
		}
	}
	logger.Debug("object encoded", zap.Int64("id", sqlObjectID))
	return sqlObjectID, nil
}

func (e *sqlEncoder) encodeFeatureValue(containerID int64, featureData *sqlEncoderFeatureData, value any) (encoded any, err error) {
	if value != nil {
		switch featureData.schema.featureKind {
		case sfkObject, sfkObjectList:
			eObject := value.(ecore.EObject)
			if eReference, _ := featureData.schema.feature.(ecore.EReference); eReference != nil && !eReference.IsContainment() {
				// a reference which does not resolve proxies: the object is not contained by the
				// referring one. One of the resource encoded later is written then, with its container
				if _, isEncoded := e.sqlIDManager.GetObjectID(eObject); !isEncoded && e.isDeferred(eObject) {
					return sqlDeferredTarget{object: eObject, isObject: true}, nil
				}
				return e.encodeObject(eObject, -1, -1)
			}
			return e.encodeObject(eObject, containerID, featureData.featureID)
		case sfkObjectReference, sfkObjectReferenceList:
			eObject := value.(ecore.EObject)
			sqlID, isEncoded := e.encodedObjectID(eObject)
			if isEncoded {
				return strconv.FormatInt(sqlID, 10), nil
			} else if e.isDeferred(eObject) {
				// encoded later in the resource : its id is written then
				return sqlDeferredTarget{object: eObject}, nil
			} else {
				return e.relativizeURI(ecore.GetURI(eObject)).String(), nil
			}
		case sfkEnum:
			eEnum := featureData.dataType.(ecore.EEnum)
			literal := featureData.factory.ConvertToString(eEnum, value)
			eEnumLiteral := eEnum.GetEEnumLiteralByLiteral(literal)
			if eEnumLiteral == nil {
				return nil, fmt.Errorf("unable to find enum literal in enmu '%s' with value '%v'", eEnum.GetName(), literal)
			}
			return e.encodeEnumLiteral(eEnumLiteral)
		case sfkBool, sfkByte, sfkInt, sfkInt16, sfkInt32, sfkInt64, sfkString, sfkByteArray:
			return value, nil
		case sfkFloat32, sfkFloat64:
			return encodeFloat(value), nil
		case sfkDate:
			return encodeDate(value)
		case sfkData, sfkDataList:
			return featureData.factory.ConvertToString(featureData.dataType, value), nil
		}
	}
	return nil, nil
}

// sqlNaN is the value of a NaN float in a REAL column: SQLite stores a NaN double as NULL, the
// value of an unset feature, and a text which is not a number stays text in a REAL column
const sqlNaN = "NaN"

// encodeFloat returns the value of a float feature in its column
func encodeFloat(value any) any {
	switch v := value.(type) {
	case float64:
		if math.IsNaN(v) {
			return sqlNaN
		}
	case float32:
		if math.IsNaN(float64(v)) {
			return sqlNaN
		}
	}
	return value
}

// encodeDate returns the value of a date feature in its column: RFC 3339 with the fraction of
// the second, NULL for a nil date
func encodeDate(value any) (any, error) {
	switch v := value.(type) {
	case *time.Time:
		if v == nil {
			return nil, nil
		}
		return v.Format(time.RFC3339Nano), nil
	case time.Time:
		return v.Format(time.RFC3339Nano), nil
	default:
		return nil, fmt.Errorf("%v is not a date value", value)
	}
}

func (e *sqlEncoder) encodeEnumLiteral(eEnumLiteral ecore.EEnumLiteral) (any, error) {
	// lock class data
	e.sqlLockManager.lock(eEnumLiteral)
	defer e.sqlLockManager.unlock(eEnumLiteral)

	if enumLiteralID, isEnumLiteralID := e.sqlIDManager.GetEnumLiteralID(eEnumLiteral); isEnumLiteralID {
		return enumLiteralID, nil
	} else {
		eEnum := eEnumLiteral.GetEEnum()
		ePackage := eEnum.GetEPackage()
		packageID, err := e.encodePackage(ePackage)
		if err != nil {
			return nil, err
		}

		// query args
		args := []any{}
		if enumLiteralID == 0 {
			args = append(args, nil)
		} else {
			args = append(args, enumLiteralID)
		}
		args = append(args, packageID, eEnum.GetName(), eEnumLiteral.GetLiteral())

		// insert enum
		if err := e.executeQuery(e.schema.enumsTable.insertQuery(),
			&sqlitex.ExecOptions{
				Args: args,
				ResultFunc: func(stmt *sqlite.Stmt) error {
					if enumLiteralID == 0 {
						enumLiteralID = stmt.ColumnInt64(0)
					}
					return nil
				},
			}); err != nil {
			return nil, err
		}

		// register enum literal
		e.sqlIDManager.SetEnumLiteralID(eEnumLiteral, enumLiteralID)

		return enumLiteralID, nil
	}
}

func (e *sqlEncoder) encodeClass(eClass ecore.EClass) (*sqlEncoderClassData, error) {
	logger := e.encoderLogger.With(zap.String("class", eClass.GetName()))
	logger.Debug("class encode")

	// retrieve class data
	classData, err := e.getEncoderClassData(eClass)
	if err != nil {
		return nil, err
	}

	// lock class data
	e.sqlLockManager.lock(classData)
	defer e.sqlLockManager.unlock(classData)

	// encode class
	if classData.id == -1 {
		logger.Debug("class register")

		// class is not encoded
		// check if class is registered in registry
		classID, isClassID := e.sqlIDManager.GetClassID(eClass)
		if isClassID {
			logger.Debug("class already registered", zap.Int64("id", classID))
			// already registered
			classData.id = classID
		} else {
			logger.Debug("class not registered", zap.Int64("id", classID))
			// not registered
			// got to insert in classes table and retirve its id

			// encode package
			ePackage := eClass.GetEPackage()
			packageID, err := e.encodePackage(ePackage)
			if err != nil {
				return nil, err
			}

			// args
			args := []any{}
			if classID == 0 {
				args = append(args, nil)
			} else {
				args = append(args, classID)
			}
			args = append(args, packageID, eClass.GetName())

			// insert new class
			if err := e.executeQuery(e.schema.classesTable.insertQuery(), &sqlitex.ExecOptions{
				Args: args,
				ResultFunc: func(stmt *sqlite.Stmt) error {
					if classID == 0 {
						classID = stmt.ColumnInt64(0)
					}
					return nil
				},
			}); err != nil {
				return nil, err
			}

			// set class data id
			classData.id = classID

			// register eClass with its id in registry
			e.sqlIDManager.SetClassID(eClass, classID)
		}
	}
	logger.Debug("class encoded", zap.Int64("id", classData.id))
	return classData, nil
}

func (e *sqlEncoder) getEncoderClassData(eClass ecore.EClass) (*sqlEncoderClassData, error) {
	logger := e.encoderLogger.With(zap.String("class", eClass.GetName()))

	// lock class
	e.sqlLockManager.lock(eClass)
	defer e.sqlLockManager.unlock(eClass)

	classData := e.classDataMap[eClass]
	if classData == nil {
		logger.Debug("class data create")

		// compute class data for super types
		for itClass := eClass.GetESuperTypes().Iterator(); itClass.HasNext(); {
			eClass := itClass.Next().(ecore.EClass)
			_, err := e.getEncoderClassData(eClass)
			if err != nil {
				return nil, err
			}
		}

		// create class schema
		classSchema := e.schema.getClassSchema(eClass)

		// compute class hierarchy
		classHierarchy := []ecore.EClass{eClass}
		for itClass := eClass.GetEAllSuperTypes().Iterator(); itClass.HasNext(); {
			classHierarchy = append(classHierarchy, itClass.Next().(ecore.EClass))
		}

		// create class tables
		if err := e.executeQueryScript(classSchema.table.createQuery(), nil); err != nil {
			return nil, err
		}

		logger.Debug("class data created", zap.String("table", classSchema.table.name))

		// computes features data
		classFeatures := linkedhashmap.New[ecore.EStructuralFeature, *sqlEncoderFeatureData]()
		for _, featureSchema := range classSchema.features {
			eFeature := featureSchema.feature

			// create feature table if any
			if table := featureSchema.table; table != nil {
				if err := e.executeQueryScript(table.createQuery(), nil); err != nil {
					return nil, err
				}
			}

			// create feature data
			featureData := &sqlEncoderFeatureData{
				schema:    featureSchema,
				featureID: int64(eClass.GetFeatureID(eFeature)),
			}
			if eReference, _ := eFeature.(ecore.EReference); eReference != nil {
				featureData.isTransient = eReference.IsTransient() || (eReference.IsContainer() && !eReference.IsResolveProxies())
			} else if eAttribute, _ := eFeature.(ecore.EAttribute); eAttribute != nil {
				eDataType := eAttribute.GetEAttributeType()
				featureData.isTransient = eAttribute.IsTransient()
				featureData.dataType = eDataType
				featureData.factory = eDataType.GetEPackage().GetEFactoryInstance()
			}
			classFeatures.Put(eFeature, featureData)
		}

		// computes inherited features data : the ids of the features of a super type
		// may differ in this class (multiple inheritance)
		inheritedFeatures := map[ecore.EStructuralFeature]*sqlEncoderFeatureData{}
		for _, superClass := range classHierarchy[1:] {
			superData, err := e.getEncoderClassData(superClass)
			if err != nil {
				return nil, err
			}
			for itFeature := superData.features.Iterator(); itFeature.Next(); {
				eFeature := itFeature.Key()
				featureData := *itFeature.Value()
				featureData.featureID = int64(eClass.GetFeatureID(eFeature))
				inheritedFeatures[eFeature] = &featureData
			}
		}

		// create & register class data
		classData = &sqlEncoderClassData{
			id:        -1,
			schema:    classSchema,
			features:  classFeatures,
			inherited: inheritedFeatures,
			hierarchy: classHierarchy,
		}
		e.classDataMap[eClass] = classData

	}
	return classData, nil
}

func (e *sqlEncoder) encodePackage(ePackage ecore.EPackage) (int64, error) {
	e.sqlLockManager.lock(ePackage)
	defer e.sqlLockManager.unlock(ePackage)

	packageID, isPackageID := e.sqlIDManager.GetPackageID(ePackage)
	if !isPackageID {
		// args
		args := []any{}
		if packageID == 0 {
			args = append(args, nil)
		} else {
			args = append(args, packageID)
		}
		args = append(args, ePackage.GetNsURI())

		// query
		if err := e.executeQuery(e.schema.packagesTable.insertQuery(), &sqlitex.ExecOptions{
			Args: args,
			ResultFunc: func(stmt *sqlite.Stmt) error {
				if packageID == 0 {
					packageID = stmt.ColumnInt64(0)
				}
				return nil
			},
		}); err != nil {
			return -1, err
		}

		// set package id
		e.sqlIDManager.SetPackageID(ePackage, packageID)
	}
	return packageID, nil
}

type Encoder struct {
	sqlEncoder
	resource ecore.EResource
	// closePool closes the connection pool once the resource is encoded, failed or not: a writer
	// encoder writes the database to its writer only when the encoding did not fail (audit H11)
	closePool func(connPool *sqlitex.Pool, failed bool) error
}

func NewWriterEncoder(w io.Writer, resource ecore.EResource, options map[string]any) *Encoder {
	inMemoryDatabase := false
	if options != nil {
		inMemoryDatabase, _ = options[OPTION_IN_MEMORY_DATABASE].(bool)
	}
	if inMemoryDatabase {
		return newSQLEncoder(
			func() (*sqlitex.Pool, error) {
				dbPath, err := sqlMemoryDB("encoder")
				if err != nil {
					return nil, err
				}
				return sqlitex.NewPool(dbPath, sqlitex.PoolOptions{Flags: sqlite.OpenReadWrite | sqlite.OpenCreate | sqlite.OpenURI})
			},
			func(connPool *sqlitex.Pool, failed bool) (err error) {
				// close pool
				defer func() {
					if err2 := connPool.Close(); err2 != nil && err == nil {
						err = err2
					}
				}()

				// a failed encoding writes nothing (audit H11)
				if failed {
					return nil
				}

				// open connection
				conn, err := connPool.Take(context.Background())
				if err != nil {
					return
				}
				defer connPool.Put(conn)

				// save bytes
				bytes, err := conn.Serialize("")
				if err != nil {
					return err
				}

				// set journal mode as WAL
				bytes[18] = 0x02
				bytes[19] = 0x02

				// write bytes to writer
				if _, err := w.Write(bytes); err != nil {
					return err
				}

				return nil
			},
			resource,
			options,
		)
	} else {
		// create a temp file for the database file
		fileName := "resource"
		if uri := resource.GetURI(); uri != nil {
			fileName = filepath.Base(uri.Path())
		}
		dbPath, err := sqlTmpDB(fileName)
		if err != nil {
			// reported by EncodeResource : a nil encoder would be a non nil EEncoder
			return newSQLEncoder(
				func() (*sqlitex.Pool, error) { return nil, err },
				func(*sqlitex.Pool, bool) error { return nil },
				resource,
				options,
			)
		}
		// the temp database is removed on every path: it stayed when the pool could not be
		// created, or the writer failed (audit H08)
		removeDB := func() {
			for _, suffix := range []string{"", "-wal", "-shm"} {
				_ = os.Remove(dbPath + suffix)
			}
		}
		return newSQLEncoder(
			func() (*sqlitex.Pool, error) {
				connPool, err := sqlitex.NewPool(
					dbPath,
					sqlitex.PoolOptions{
						Flags: sqlite.OpenReadWrite | sqlite.OpenCreate | sqlite.OpenWAL,
						PrepareConn: func(conn *sqlite.Conn) error {
							// connection is in synchronous mode
							return sqlitex.ExecuteTransient(conn, "PRAGMA synchronous=normal", nil)
						}},
				)
				if err != nil {
					removeDB()
				}
				return connPool, err
			},
			func(connPool *sqlitex.Pool, failed bool) error {
				defer removeDB()

				// close db
				if err := connPool.Close(); err != nil {
					return err
				}

				// a failed encoding writes nothing (audit H11)
				if failed {
					return nil
				}

				// open db file
				dbFile, err := os.Open(dbPath)
				if err != nil {
					return err
				}
				defer func() {
					_ = dbFile.Close()
				}()

				// copy db file content to writer
				if _, err := io.Copy(w, dbFile); err != nil {
					return err
				}

				// close db file
				return dbFile.Close()
			},
			resource,
			options,
		)
	}
}

func NewDBEncoder(connPool *sqlitex.Pool, resource ecore.EResource, options map[string]any) *Encoder {
	return newSQLEncoder(
		func() (*sqlitex.Pool, error) { return connPool, nil },
		func(*sqlitex.Pool, bool) error { return nil },
		resource,
		options)
}

func newSQLEncoder(connectionPoolProvider func() (*sqlitex.Pool, error), connectionPoolClose func(connPool *sqlitex.Pool, failed bool) error, resource ecore.EResource, options map[string]any) *Encoder {
	// options
	schemaOptions := []sqlSchemaOption{}
	objectIDName := ""
	isContainerID := false
	isObjectID := false
	isKeepDefaults := false
	codecVersion := sqlCodecVersion
	sqlIDManager := newSQLEncoderIDManager()
	objectIDManager := resource.GetObjectIDManager()
	logger := zap.NewNop()
	if options != nil {
		if id, isID := options[OPTION_OBJECT_ID].(string); isID && len(id) > 0 && objectIDManager != nil {
			schemaOptions = append(schemaOptions, withObjectIDName(id))
			objectIDName = id
			isObjectID = objectIDName != "objectID"
		}
		if b, isBool := options[OPTION_CONTAINER_ID].(bool); isBool {
			schemaOptions = append(schemaOptions, withContainerID(b))
			isContainerID = b
		}
		if b, isBool := options[OPTION_KEEP_DEFAULTS].(bool); isBool {
			isKeepDefaults = b
		}
		if v, isVersion := optionCodecVersion(options); isVersion {
			codecVersion = v
		}
		if m, isSQLIDManager := options[OPTION_SQL_ID_MANAGER].(EncoderIDManager); isSQLIDManager {
			sqlIDManager = m
		}
		logger = optionLogger(options)
	}

	// encoder structure
	e := &Encoder{
		sqlEncoder: sqlEncoder{
			sqlBase: &sqlBase{
				codecVersion:    codecVersion,
				uri:             resource.GetURI(),
				objectIDManager: objectIDManager,
				objectIDName:    objectIDName,
				isContainerID:   isContainerID,
				isObjectID:      isObjectID,
				// a written database has the tables of its classes named with their package
				isQualifiedTables: true,
				schema:            newSqlSchema(append(schemaOptions, withQualifiedTables(true))...),
				sqliteQueries:     map[string][]*query{},
				connPoolProvider:  connectionPoolProvider,
			},
			isForced:       true,
			isKeepDefaults: isKeepDefaults,
			// the ids of the objects are kept as their row ids, as the decoder reads them
			isObjectIDRowID:  objectIDName != "" && !isObjectID,
			classDataMap:     map[ecore.EClass]*sqlEncoderClassData{},
			sqlIDManager:     sqlIDManager,
			sqlObjectManager: newSqlEncoderObjectManager(),
			sqlLockManager:   newSqlEncoderLockManager(),
		},
		resource:  resource,
		closePool: connectionPoolClose,
	}
	e.setLogger(logger)
	return e
}

func (e *Encoder) EncodeResource() {
	e.startPools()
	defer e.releasePools()
	var err error
	if e.connPool, err = e.connPoolProvider(); err != nil {
		e.addError(err)
		return
	}
	// failed until the last step succeeds, a panic too: the database written so far holds part of
	// the model, and loads without error (audit H11)
	failed := true
	defer func() {
		if err := e.closePool(e.connPool, failed); err != nil {
			e.addError(err)
		}
	}()
	if err := e.encodeInTransaction(); err != nil {
		e.addError(err)
		return
	}
	failed = false
}

// encodeInTransaction encodes the resource on one connection of the pool, bound to the goroutine,
// in one transaction (audit H12): each query was scheduled on a pool connection, and committed
// alone. A failed encoding, a panic included, is rolled back: it writes nothing to the database of
// a NewDBEncoder either.
func (e *Encoder) encodeInTransaction() (err error) {
	conn, err := e.connPool.Take(context.Background())
	if err != nil {
		return err
	}
	defer e.connPool.Put(conn)
	unbind := e.bindConn(conn)
	defer unbind()
	endFn, err := sqlitex.ImmediateTransaction(conn)
	if err != nil {
		return err
	}
	// commits when err is nil, else rolls back; rolls back and panics again on a panic
	defer endFn(&err)
	return e.encodeAll()
}

// encodeAll encodes the version, the schema, the properties and the contents of the resource.
func (e *Encoder) encodeAll() error {
	if err := e.encodeVersion(); err != nil {
		return err
	}

	if err := e.encodeSchema(); err != nil {
		return err
	}

	if err := e.encodeProperties(); err != nil {
		return err
	}

	// encode all the contents into db, then the references to the objects encoded after them
	if contents := e.resource.GetContents(); !contents.Empty() {
		e.deferred = &sqlDeferredReferences{resource: e.resource}
		defer func() { e.deferred = nil }()
		for it := contents.Iterator(); it.HasNext(); {
			if err := e.encodeContent(it.Next().(ecore.EObject)); err != nil {
				return err
			}
		}
		if err := e.encodeDeferredReferences(); err != nil {
			return err
		}
	}
	return nil
}

func (e *Encoder) addError(err error) {
	location := ""
	if uri := e.resource.GetURI(); uri != nil {
		location = uri.String()
	}
	e.resource.GetErrors().Add(ecore.NewEDiagnosticImpl(err.Error(), location, 0, 0))
}

func (e *Encoder) EncodeObject(object ecore.EObject) error {
	return nil
}
