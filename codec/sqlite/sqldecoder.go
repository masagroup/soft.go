package sqlite

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/chebyrash/promise"
	"github.com/masagroup/soft.go/ecore"
	"go.uber.org/zap"
	"zombiezen.com/go/sqlite"
	"zombiezen.com/go/sqlite/sqlitex"
)

func decodeAny(stmt *sqlite.Stmt, i int) any {
	switch stmt.ColumnType(i) {
	case sqlite.TypeNull:
		return nil
	case sqlite.TypeInteger:
		return stmt.ColumnInt64(i)
	case sqlite.TypeText:
		return stmt.ColumnText(i)
	case sqlite.TypeFloat:
		return stmt.ColumnFloat(i)
	case sqlite.TypeBlob:
		bytes := make([]byte, stmt.ColumnLen(i))
		stmt.ColumnBytes(i, bytes)
		return bytes
	default:
		panic("sqlite type not supported")
	}
}

type sqlObjectManager interface {
	// registerObject registers an object decoded or encoded. locked is true when the caller holds
	// the lock of the object (ELockProvider).
	registerObject(object ecore.EObject, locked bool)
}

type DecoderIDManager interface {
	CodecIDManager
	// Returns package with a specific id
	// Returns (package with request id otherwise nil, decoded as true if package is decoded otherwise false)
	GetPackageFromID(int64) (ecore.EPackage, bool)
	// Returns object with a specific id
	// Returns (object with request id otherwise nil, decoded as true if object is decoded otherwise false)
	GetObjectFromID(int64) (ecore.EObject, bool)
	// Returns class with a specific id
	// Returns (class with request id otherwise nil, decoded as true if class is decoded otherwise false)
	GetClassFromID(int64) (ecore.EClass, bool)
	// Returns enum literal with a specific id
	// Returns (enum literal with request id otherwise nil, decoded as true if enum literal is decoded otherwise false)
	GetEnumLiteralFromID(int64) (ecore.EEnumLiteral, bool)
}

type sqlDecoderClassData struct {
	eClass   ecore.EClass
	eFactory ecore.EFactory
}

type sqlDecoderIDManagerImpl struct {
	packages     map[int64]ecore.EPackage
	objects      map[int64]ecore.EObject
	classes      map[int64]ecore.EClass
	enumLiterals map[int64]ecore.EEnumLiteral
}

func newSQLDecoderIDManager() DecoderIDManager {
	return &sqlDecoderIDManagerImpl{
		packages:     map[int64]ecore.EPackage{},
		objects:      map[int64]ecore.EObject{},
		classes:      map[int64]ecore.EClass{},
		enumLiterals: map[int64]ecore.EEnumLiteral{},
	}
}

func (r *sqlDecoderIDManagerImpl) SetPackageID(p ecore.EPackage, id int64) {
	r.packages[id] = p
}

func (r *sqlDecoderIDManagerImpl) GetPackageFromID(id int64) (p ecore.EPackage, b bool) {
	p, b = r.packages[id]
	return
}

func (r *sqlDecoderIDManagerImpl) SetObjectID(o ecore.EObject, id int64) {
	r.objects[id] = o

	// set sql id if created object is an sql object
	if sqlObject, _ := o.(Object); sqlObject != nil {
		sqlObject.SetSQLID(id)
	}
}

func (r *sqlDecoderIDManagerImpl) GetObjectFromID(id int64) (o ecore.EObject, b bool) {
	o, b = r.objects[id]
	return
}

func (r *sqlDecoderIDManagerImpl) SetClassID(c ecore.EClass, id int64) {
	r.classes[id] = c
}

func (r *sqlDecoderIDManagerImpl) GetClassFromID(id int64) (c ecore.EClass, b bool) {
	c, b = r.classes[id]
	return
}

func (r *sqlDecoderIDManagerImpl) SetEnumLiteralID(e ecore.EEnumLiteral, id int64) {
	r.enumLiterals[id] = e
}

func (r *sqlDecoderIDManagerImpl) GetEnumLiteralFromID(id int64) (e ecore.EEnumLiteral, b bool) {
	e, b = r.enumLiterals[id]
	return
}

type sqlDecoderObjectManager struct {
}

func newSqlDecoderObjectManager() *sqlDecoderObjectManager {
	return &sqlDecoderObjectManager{}
}

func (r *sqlDecoderObjectManager) registerObject(ecore.EObject, bool) {
}

type sqlDecoder struct {
	*sqlBase
	// classDataMap is guarded by classDataMutex: the decoder of a store is used by its concurrent
	// readers (audit I04)
	classDataMap     map[ecore.EClass]*sqlDecoderClassData
	classDataMutex   sync.Mutex
	packageRegistry  ecore.EPackageRegistry
	sqlIDManager     DecoderIDManager
	sqlObjectManager sqlObjectManager
	// objectLocks serializes the decoding of an object id : two goroutines decoding
	// the same id would create two objects
	objectLocks *sqlEncoderLockManager
}

func (d *sqlDecoder) resolveURI(uri *ecore.URI) *ecore.URI {
	if d.uri != nil {
		return d.uri.Resolve(uri)
	}
	return uri
}

func (d *sqlDecoder) decodeVersion() error {
	var version int64
	if err := d.executeQueryTransient("PRAGMA user_version;", &sqlitex.ExecOptions{
		ResultFunc: func(stmt *sqlite.Stmt) error {
			version = stmt.ColumnInt64(0)
			return nil
		},
	}); err != nil {
		return err
	}

	if version > 0 && version != d.codecVersion {
		return fmt.Errorf("codec version %v is not supported", version)
	}
	return nil
}

func (d *sqlDecoder) decodeSchema(schemaOptions []sqlSchemaOption) error {
	// properties
	properties, err := d.decodeProperties()
	if err != nil {
		return err
	}

	// object id column name
	if propertyObjectID := properties["objectID"]; d.objectIDManager != nil && len(propertyObjectID) > 0 {
		d.objectIDName = propertyObjectID
		d.isObjectID = d.objectIDName != "objectID" && d.objectIDManager != nil
	}

	// container id
	if propertyContainerID, isPropertyContainerID := properties["containerID"]; isPropertyContainerID {
		d.isContainerID, err = strconv.ParseBool(propertyContainerID)
		if err != nil {
			return err
		}
	}

	// qualified tables : a database written without the property has the tables named by class
	if properties["qualifiedTables"] == "true" {
		d.isQualifiedTables = true
	}

	// create schema
	if d.isQualifiedTables {
		schemaOptions = append(schemaOptions, withQualifiedTables(true))
	}
	if d.isObjectID {
		schemaOptions = append(schemaOptions, withObjectIDName(d.objectIDName))
	}
	if d.isContainerID {
		schemaOptions = append(schemaOptions, withContainerID(d.isContainerID))
	}

	d.schema = newSqlSchema(schemaOptions...)
	return nil
}

func (d *sqlDecoder) decodePackage(id int64) (ecore.EPackage, error) {
	ePackage, isPackage := d.sqlIDManager.GetPackageFromID(id)
	if !isPackage {
		table := d.schema.packagesTable
		var packageID int64
		var packageURI string
		if err := d.executeQuery(
			table.selectQuery(nil, table.keyName()+"=?", ""),
			&sqlitex.ExecOptions{
				Args: []any{id},
				ResultFunc: func(stmt *sqlite.Stmt) error {
					packageID = stmt.ColumnInt64(0)
					packageURI = stmt.ColumnText(1)
					return nil
				},
			}); err != nil {
			return nil, err
		}

		// retrieve package
		if d.packageRegistry == nil {
			return nil, fmt.Errorf("package registry not defined in sql decoder")
		}
		ePackage = d.packageRegistry.GetPackage(packageURI)
		if ePackage == nil {
			return nil, fmt.Errorf("unable to find package '%s'", packageURI)
		}

		// register package id
		d.sqlIDManager.SetPackageID(ePackage, packageID)
	}
	return ePackage, nil
}

func (d *sqlDecoder) decodeClass(id int64) (*sqlDecoderClassData, error) {
	eClass, isClass := d.sqlIDManager.GetClassFromID(id)
	if !isClass {
		table := d.schema.classesTable
		var className string
		var packageID int64
		if err := d.executeQuery(
			table.selectQuery(nil, table.keyName()+"=?", ""),
			&sqlitex.ExecOptions{
				Args: []any{id},
				ResultFunc: func(stmt *sqlite.Stmt) error {
					packageID = stmt.ColumnInt64(1)
					className = stmt.ColumnText(2)
					return nil
				},
			}); err != nil {
			return nil, err
		}

		// retrieve package
		ePackage, err := d.decodePackage(packageID)
		if err != nil {
			return nil, err
		}
		// retrieve class
		eClass, _ = ePackage.GetEClassifier(className).(ecore.EClass)
		if eClass == nil {
			return nil, fmt.Errorf("unable to find class '%s' in package '%s'", className, ePackage.GetNsURI())
		}
		// set class id
		d.sqlIDManager.SetClassID(eClass, id)
	}
	return d.getDecoderClassData(eClass), nil

}

// create returns a new object of the class, or an error if the class can't have instances
func (c *sqlDecoderClassData) create() (ecore.EObject, error) {
	if c.eClass.IsAbstract() || c.eClass.IsInterface() {
		return nil, fmt.Errorf("unable to create an object of class '%s': the class is abstract", c.eClass.GetName())
	}
	return c.eFactory.Create(c.eClass), nil
}

func (d *sqlDecoder) getDecoderClassData(eClass ecore.EClass) *sqlDecoderClassData {
	d.classDataMutex.Lock()
	defer d.classDataMutex.Unlock()
	classData, isClassData := d.classDataMap[eClass]
	if !isClassData {
		classData = &sqlDecoderClassData{
			eClass:   eClass,
			eFactory: ecore.GetRegistryFactory(d.packageRegistry, eClass.GetEPackage()),
		}
		d.classDataMap[eClass] = classData
	}
	return classData
}

func (d *sqlDecoder) decodeObject(id int64) (ecore.EObject, error) {
	eObject, isObject := d.sqlIDManager.GetObjectFromID(id)
	if !isObject {
		d.objectLocks.lock(id)
		defer d.objectLocks.unlock(id)
		// decoded meanwhile by another goroutine
		if eObject, isObject = d.sqlIDManager.GetObjectFromID(id); isObject {
			return eObject, nil
		}
		table := d.schema.objectsTable
		var classID int64
		var objectID string
		columns := []string{"classID"}
		if d.isObjectID {
			columns = append(columns, d.objectIDName)
		}
		if err := d.executeQuery(
			table.selectQuery(columns, table.keyName()+"=?", ""),
			&sqlitex.ExecOptions{
				Args: []any{id},
				ResultFunc: func(stmt *sqlite.Stmt) error {
					isObject = true
					classID = stmt.ColumnInt64(0)
					if d.isObjectID {
						objectID = stmt.ColumnText(1)
					}
					return nil
				},
			}); err != nil {
			return nil, err
		}

		if !isObject {
			return nil, fmt.Errorf("object with id '%v' doesn't exists", id)
		}

		// retrieve class data
		classData, err := d.decodeClass(classID)
		if err != nil {
			return nil, err
		}

		// create object
		if eObject, err = classData.create(); err != nil {
			return nil, err
		}

		// register its id
		if d.objectIDManager != nil {
			if d.isObjectID {
				// object id is column id, NULL for an object saved without id
				if len(objectID) > 0 {
					if err := d.objectIDManager.SetID(eObject, objectID); err != nil {
						return nil, err
					}
				}
			} else if d.objectIDName == table.key.columnName {
				// object id is sql id
				if err := d.objectIDManager.SetID(eObject, id); err != nil {
					return nil, err
				}
			}

		}

		// register in sql id manager
		d.sqlIDManager.SetObjectID(eObject, id)

		// register in sql object maneger
		d.sqlObjectManager.registerObject(eObject, false)
	}
	return eObject, nil
}

func (d *sqlDecoder) decodeEnumLiteral(id int64) (ecore.EEnumLiteral, error) {
	eEnumLiteral, isEnumLiteral := d.sqlIDManager.GetEnumLiteralFromID(id)
	if !isEnumLiteral {
		table := d.schema.enumsTable
		var enumID int64
		var packageID int64
		var enumName string
		var literalValue string
		if err := d.executeQuery(
			table.selectQuery(nil, table.keyName()+"=?", ""),
			&sqlitex.ExecOptions{
				Args: []any{id},
				ResultFunc: func(stmt *sqlite.Stmt) error {
					isEnumLiteral = true
					enumID = stmt.ColumnInt64(0)
					packageID = stmt.ColumnInt64(1)
					enumName = stmt.ColumnText(2)
					literalValue = stmt.ColumnText(3)
					return nil
				},
			}); err != nil {
			return nil, err
		}

		if !isEnumLiteral {
			return nil, fmt.Errorf("enum literal with id '%v' doesn't exists", id)
		}

		// package
		ePackage, err := d.decodePackage(packageID)
		if err != nil {
			return nil, err
		}

		// enum
		eEnum, _ := ePackage.GetEClassifier(enumName).(ecore.EEnum)
		if eEnum == nil {
			return nil, fmt.Errorf("unable to find enum '%s' in package '%s'", enumName, ePackage.GetName())
		}

		eEnumLiteral = enumLiteralByStoredLiteral(eEnum, literalValue)
		if eEnumLiteral == nil {
			return nil, fmt.Errorf("unable to find enum literal '%s' in enum '%s'", literalValue, eEnum.GetName())
		}

		// register enum value
		d.sqlIDManager.SetEnumLiteralID(eEnumLiteral, enumID)
	}
	return eEnumLiteral, nil
}

// enumLiteralByStoredLiteral returns the literal of eEnum stored as literal in
// the enums table: by its literal, or by its name for a literal set to "",
// which was stored as its name when GetLiteral gave the name for "".
func enumLiteralByStoredLiteral(eEnum ecore.EEnum, literal string) ecore.EEnumLiteral {
	if eEnumLiteral := eEnum.GetEEnumLiteralByLiteral(literal); eEnumLiteral != nil {
		return eEnumLiteral
	}
	if eEnumLiteral := eEnum.GetEEnumLiteralByName(literal); eEnumLiteral != nil && eEnumLiteral.GetLiteral() == "" {
		return eEnumLiteral
	}
	return nil
}

// storedEnumLiterals returns the values an enum literal can be stored as in
// the enums table: its literal, and its name for a literal set to "" (see
// enumLiteralByStoredLiteral).
func storedEnumLiterals(eEnumLiteral ecore.EEnumLiteral) []any {
	if literal := eEnumLiteral.GetLiteral(); literal != "" {
		return []any{literal}
	}
	return []any{"", eEnumLiteral.GetName()}
}

func (d *sqlDecoder) decodeFeatureValue(featureData *sqlFeatureSchema, value any) (any, error) {
	switch featureData.featureKind {
	case sfkObject, sfkObjectList:
		switch v := value.(type) {
		case nil:
			return nil, nil
		case int64:
			return d.decodeObject(v)
		default:
			return nil, fmt.Errorf("%v is not supported as a object id", v)
		}
	case sfkObjectReference, sfkObjectReferenceList:
		switch v := value.(type) {
		case nil:
			return nil, nil
		case string:
			// no reference
			if len(v) == 0 {
				return nil, nil
			} else {
				sqlID, err := strconv.ParseInt(v, 10, 64)
				if err == nil {
					// string is an int => object is in the resource
					// decode it
					return d.decodeObject(sqlID)
				} else {
					// string is an uri
					proxyURI, err := ecore.ParseURI(v)
					if err != nil {
						return nil, fmt.Errorf("invalid uri '%s' of a reference: %w", v, err)
					}
					resolvedURI := d.resolveURI(proxyURI)
					// create proxy : the database has no class for it, it is the type of the reference
					eFeature := featureData.feature
					eClass, _ := eFeature.GetEType().(ecore.EClass)
					if eClass == nil || eClass.IsAbstract() || eClass.IsInterface() {
						return nil, fmt.Errorf("unable to create the proxy '%s' of reference '%s': its type is not a concrete class", v, eFeature.GetName())
					}
					eFactory := ecore.GetRegistryFactory(d.packageRegistry, eClass.GetEPackage())
					eObject := eFactory.Create(eClass)
					eObjectInternal := eObject.(ecore.EObjectInternal)
					eObjectInternal.ESetProxyURI(resolvedURI)
					return eObject, nil
				}
			}
		default:
			return nil, fmt.Errorf("%v is not supported as a object reference uri", v)
		}
	case sfkBool:
		switch v := value.(type) {
		case nil:
			return false, nil
		case int64:
			return v == 1, nil
		default:
			return nil, fmt.Errorf("%v is not a bool value", v)
		}
	case sfkByte:
		switch v := value.(type) {
		case nil:
			return byte(0), nil
		case int64:
			return byte(v), nil
		default:
			return nil, fmt.Errorf("%v is not a byte value", v)
		}
	case sfkInt:
		switch v := value.(type) {
		case nil:
			return 0, nil
		case int64:
			return int(v), nil
		default:
			return nil, fmt.Errorf("%v is not a int value", v)
		}
	case sfkInt64:
		switch v := value.(type) {
		case nil:
			return int64(0), nil
		case int64:
			return v, nil
		default:
			return nil, fmt.Errorf("%v is not a int64 value", v)
		}
	case sfkInt32:
		switch v := value.(type) {
		case nil:
			return int32(0), nil
		case int64:
			return int32(v), nil
		default:
			return nil, fmt.Errorf("%v is not a int32 value", v)
		}
	case sfkInt16:
		switch v := value.(type) {
		case nil:
			return int16(0), nil
		case int64:
			return int16(v), nil
		default:
			return nil, fmt.Errorf("%v is not a int16 value", v)
		}
	case sfkEnum:
		switch v := value.(type) {
		case nil:
			return featureData.feature.GetDefaultValue(), nil
		case int64:
			enumLiteral, err := d.decodeEnumLiteral(v)
			if err != nil {
				return nil, err
			}
			instance := enumLiteral.GetInstance()
			if instance == nil {
				return d.decodeFeatureData(featureData, enumLiteral.GetLiteral())
			}
			return instance, nil
		default:
			return nil, fmt.Errorf("%v is not a enum value", value)
		}
	case sfkString:
		switch v := value.(type) {
		case nil:
			return "", nil
		case string:
			return v, nil
		default:
			return "", fmt.Errorf("%v is not a string value", v)
		}
	case sfkByteArray:
		switch v := value.(type) {
		case nil:
			return nil, nil
		case []byte:
			return v, nil
		default:
			return "", fmt.Errorf("%v is not a byte array value", v)
		}
	case sfkDate:
		switch v := value.(type) {
		case nil:
			return nil, nil
		case time.Time:
			return &v, nil
		case string:
			t, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				return nil, err
			}
			return &t, nil
		default:
			return nil, fmt.Errorf("%v is not a time value", v)
		}
	case sfkFloat64:
		switch v := value.(type) {
		case nil:
			return float64(0), nil
		case float64:
			return v, nil
		case string:
			if v == sqlNaN {
				return math.NaN(), nil
			}
			return nil, fmt.Errorf("%v is not a float64 value", value)
		default:
			return nil, fmt.Errorf("%v is not a float64 value", value)
		}
	case sfkFloat32:
		switch v := value.(type) {
		case nil:
			return float32(0), nil
		case float64:
			return float32(v), nil
		case string:
			if v == sqlNaN {
				return float32(math.NaN()), nil
			}
			return nil, fmt.Errorf("%v is not a float32 value", value)
		default:
			return nil, fmt.Errorf("%v is not a float64 value", value)
		}
	case sfkData, sfkDataList:
		switch v := value.(type) {
		case nil:
			return nil, nil
		case []byte:
			return d.decodeFeatureData(featureData, string(v))
		case string:
			return d.decodeFeatureData(featureData, v)
		default:
			return nil, fmt.Errorf("%v is not a data value", value)
		}
	}

	return nil, nil
}

// decodeFeatureData creates the value of a data feature from v: a factory panics on an invalid
// literal, which is returned as an error.
func (d *sqlDecoder) decodeFeatureData(featureSchema *sqlFeatureSchema, v string) (value any, err error) {
	defer func() {
		if r := recover(); r != nil {
			value, err = nil, fmt.Errorf("%v", r)
		}
	}()
	eFeature := featureSchema.feature
	eDataType := eFeature.GetEType().(ecore.EDataType)
	eFactory := eDataType.GetEPackage().GetEFactoryInstance()
	return eFactory.CreateFromString(eDataType, v), nil
}

type Decoder struct {
	sqlDecoder
	resource     ecore.EResource
	withFeatures bool
	withObjects  bool
	classes      []ecore.EClass // the classes of the classes table, by class id
}

const SQLITE_MAX_ALLOCATION_SIZE = 2147483391

// sqliteHeaderSize is the size of the header of a sqlite database file
const sqliteHeaderSize = 100

func newMemoryConnectionPool(dbName string, tmpPath string, r io.Reader) (*sqlitex.Pool, error) {
	dbPath, err := sqlMemoryDB(dbName)
	if err != nil {
		return nil, err
	}

	// create a memory connection
	var connSrc *sqlite.Conn

	// initialize db with reader bytes
	if r != nil {
		bytes, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}

		// a database starts with a header of 100 bytes
		if len(bytes) < sqliteHeaderSize {
			return nil, fmt.Errorf("invalid database: %d bytes, less than the %d bytes of its header", len(bytes), sqliteHeaderSize)
		}

		// set journal mode as rolling back ( WAL is not supported )
		bytes[18] = 0x01
		bytes[19] = 0x01

		// sqlite.Conn.Deserialize method has a max allocation size
		// so we must use an intermediate file
		tmpFile, err := os.Create(tmpPath)
		if err != nil {
			return nil, err
		}

		// write bytes inside it
		_, err = tmpFile.Write(bytes)
		if err != nil {
			tmpFile.Close()
			return nil, err
		}

		// close tmp file
		if err = tmpFile.Close(); err != nil {
			return nil, err
		}

		// open connection to tmp file
		connSrc, err = sqlite.OpenConn(tmpPath)
		if err != nil {
			return nil, err
		}
		defer func() {
			// collection source connection
			_ = connSrc.Close()
			// remove tmp file
			_ = os.Remove(tmpPath)
		}()
	}

	// create connection pool
	connPool, err := sqlitex.NewPool(dbPath, sqlitex.PoolOptions{Flags: sqlite.OpenCreate | sqlite.OpenReadWrite | sqlite.OpenURI})
	if err != nil {
		return nil, err
	}

	// the pool is closed on the errors after it is created
	succeeded := false
	defer func() {
		if !succeeded {
			_ = connPool.Close()
		}
	}()

	// create connection pool
	connDst, err := connPool.Take(context.Background())
	if err != nil {
		return nil, err
	}
	defer connPool.Put(connDst)

	if connSrc != nil {
		// backup src db to dst db
		backup, err := sqlite.NewBackup(connDst, "main", connSrc, "main")
		if err != nil {
			return nil, err
		}
		if more, err := backup.Step(-1); err != nil {
			return nil, err
		} else if more {
			return nil, errors.New("full backup step with remaining pages")
		}
		if err := backup.Close(); err != nil {
			return nil, err
		}

	}

	succeeded = true
	return connPool, nil
}

func newFileConnectionPool(tmpPath string, r io.Reader) (p *sqlitex.Pool, err error) {
	dbFile, err := os.Create(tmpPath)
	if err != nil {
		return nil, err
	}
	_, err = io.Copy(dbFile, r)
	if err != nil {
		dbFile.Close()
		return nil, err
	}
	dbFile.Close()

	return sqlitex.NewPool(tmpPath, sqlitex.PoolOptions{})
}

func NewReaderDecoder(r io.Reader, resource ecore.EResource, options map[string]any) *Decoder {
	var err error
	var dbPath string
	var remove bool
	return newSQLDecoder(
		func() (*sqlitex.Pool, error) {
			// db name
			dbName := "resource"
			if uri := resource.GetURI(); uri != nil {
				dbName = filepath.Base(uri.Path())
			}
			inMemoryDatabase := false
			if options != nil {
				inMemoryDatabase, _ = options[OPTION_IN_MEMORY_DATABASE].(bool)
				dbPath, _ = options[OPTION_DECODER_DB_PATH].(string)
			}
			// tmp db path
			if dbPath == "" {
				if dbPath, err = sqlTmpDB(dbName); err != nil {
					return nil, err
				}
				remove = true
			}
			var connPool *sqlitex.Pool
			if inMemoryDatabase {
				connPool, err = newMemoryConnectionPool(dbName, dbPath, r)
			} else {
				connPool, err = newFileConnectionPool(dbPath, r)
			}
			// the close function, which removes the temp database, is not called on an error
			if err != nil && remove {
				_ = os.Remove(dbPath)
			}
			return connPool, err
		},
		func(connPool *sqlitex.Pool) error {
			// close connection pool
			if err := connPool.Close(); err != nil {
				return err
			}
			// remove tmp dbPath
			if remove {
				_ = os.Remove(dbPath)
			}
			return nil
		},
		resource,
		options)
}

func NewDBDecoder(connPool *sqlitex.Pool, resource ecore.EResource, options map[string]any) *Decoder {
	return newSQLDecoder(
		func() (*sqlitex.Pool, error) {
			return connPool, nil
		},
		func(pool *sqlitex.Pool) error {
			return nil
		},
		resource,
		options,
	)
}

type zapLogger struct {
	*zap.Logger
}

func (l *zapLogger) Printf(format string, args ...any) {
	l.Info(fmt.Sprintf(format, args...))
}

func newSQLDecoder(connectionPoolProvider func() (*sqlitex.Pool, error), connectionPoolClose func(conn *sqlitex.Pool) error, resource ecore.EResource, options map[string]any) *Decoder {
	codecVersion := sqlCodecVersion
	sqlIDManager := newSQLDecoderIDManager()
	logger := zap.NewNop()
	withFeatures := true
	withObjects := true
	if options != nil {
		if v, isVersion := options[OPTION_CODEC_VERSION].(int64); isVersion {
			codecVersion = v
		} else if v, isVersion := options[OPTION_CODEC_VERSION].(int); isVersion {
			codecVersion = int64(v)
		}
		if m, isSQLIDManager := options[OPTION_SQL_ID_MANAGER].(DecoderIDManager); isSQLIDManager {
			sqlIDManager = m
		}
		if l, isLogger := options[OPTION_LOGGER]; isLogger {
			logger = l.(*zap.Logger)
		}
		if b, isWithFeatures := options[OPTION_DECODER_WITH_FEATURES].(bool); isWithFeatures {
			withFeatures = b
		}
		if b, isWithObjects := options[OPTION_DECODER_WITH_OBJECTS].(bool); isWithObjects {
			withObjects = b
		}
	}

	// package registry
	packageRegistry := ecore.GetPackageRegistry()
	resourceSet := resource.GetResourceSet()
	if resourceSet != nil {
		packageRegistry = resourceSet.GetPackageRegistry()
	}

	// decoder
	d := &Decoder{
		sqlDecoder: sqlDecoder{
			sqlBase: &sqlBase{
				codecVersion:     codecVersion,
				uri:              resource.GetURI(),
				objectIDManager:  resource.GetObjectIDManager(),
				sqliteQueries:    map[string][]*query{},
				connPoolProvider: connectionPoolProvider,
				connPoolClose:    connectionPoolClose,
			},
			packageRegistry:  packageRegistry,
			sqlIDManager:     sqlIDManager,
			sqlObjectManager: newSqlDecoderObjectManager(),
			classDataMap:     map[ecore.EClass]*sqlDecoderClassData{},
			objectLocks:      newSqlEncoderLockManager(),
		},
		resource:     resource,
		withFeatures: withFeatures,
		withObjects:  withObjects,
	}
	d.setLogger(logger)
	return d
}

func (d *Decoder) DecodeResource() {
	d.startPools()
	defer d.releasePools()
	var err error
	if d.connPool, err = d.connPoolProvider(); err != nil {
		d.addError(err)
		return
	}
	defer func() {
		if err := d.connPoolClose(d.connPool); err != nil {
			d.addError(err)
		}
	}()

	if err := d.decodeVersion(); err != nil {
		d.addError(err)
		return
	}

	if err := d.decodeSchema(nil); err != nil {
		d.addError(err)
		return
	}

	if err := d.decodePackages(); err != nil {
		d.addError(err)
		return
	}

	if err := d.decodeEnums(); err != nil {
		d.addError(err)
		return
	}

	if err := d.decodeClasses(); err != nil {
		d.addError(err)
		return
	}

	// the features of the objects need them: with the features, the objects are decoded too.
	// Without, only the objects reached from the contents are decoded
	if d.withObjects || d.withFeatures {
		if err := d.decodeObjects(); err != nil {
			d.addError(err)
			return
		}
	}

	if d.withFeatures {
		if err := d.decodeFeatures(); err != nil {
			d.addError(err)
			return
		}
	}

	if err := d.decodeContents(); err != nil {
		d.addError(err)
		return
	}
}

func (d *Decoder) DecodeObject() (ecore.EObject, error) {
	panic("SQL decoder doesn't support object decoding")
}

func (d *Decoder) decodeContents() error {
	return d.executeQueryTransient(
		d.schema.contentsTable.selectQuery(nil, "", ""),
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				objectID := stmt.ColumnInt64(0)
				object, err := d.decodeObject(objectID)
				if err != nil {
					return err
				}
				d.resource.GetContents().Add(object)
				return nil
			},
		})
}

func (d *Decoder) decodePackages() error {
	return d.executeQueryTransient(
		d.schema.packagesTable.selectQuery(nil, "", ""),
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				packageID := stmt.ColumnInt64(0)
				packageURI := stmt.ColumnText(1)
				ePackage := d.packageRegistry.GetPackage(packageURI)
				if ePackage == nil {
					return fmt.Errorf("unable to find package '%s'", packageURI)
				}
				d.sqlIDManager.SetPackageID(ePackage, packageID)
				return nil
			},
		})
}

func (d *Decoder) decodeEnums() error {
	return d.executeQueryTransient(
		d.schema.enumsTable.selectQuery(nil, "", ""),
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				enumID := stmt.ColumnInt64(0)
				packageID := stmt.ColumnInt64(1)
				enumName := stmt.ColumnText(2)
				literalValue := stmt.ColumnText(3)

				ePackage, _ := d.sqlIDManager.GetPackageFromID(packageID)
				if ePackage == nil {
					return fmt.Errorf("unable to find package with id '%d'", packageID)
				}

				eEnum, _ := ePackage.GetEClassifier(enumName).(ecore.EEnum)
				if eEnum == nil {
					return fmt.Errorf("unable to find enum '%s' in package '%s'", enumName, ePackage.GetNsURI())
				}

				eEnumLiteral := enumLiteralByStoredLiteral(eEnum, literalValue)
				if eEnumLiteral == nil {
					return fmt.Errorf("unable to find enum literal '%s' in enum '%s'", literalValue, eEnum.GetName())
				}

				// create map enum
				d.sqlIDManager.SetEnumLiteralID(eEnumLiteral, enumID)
				return nil
			},
		})
}

func (d *Decoder) decodeClasses() error {
	return d.executeQueryTransient(
		d.schema.classesTable.selectQuery(nil, "", d.schema.classesTable.keyName()+" ASC"),
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				classID := stmt.ColumnInt64(0)
				packageID := stmt.ColumnInt64(1)
				className := stmt.ColumnText(2)
				ePackage, _ := d.sqlIDManager.GetPackageFromID(packageID)
				if ePackage == nil {
					return fmt.Errorf("unable to find package with id '%d'", packageID)
				}
				eClass, _ := ePackage.GetEClassifier(className).(ecore.EClass)
				if eClass == nil {
					return fmt.Errorf("unable to find class '%s' in package '%s'", className, ePackage.GetNsURI())
				}

				d.sqlIDManager.SetClassID(eClass, classID)

				d.classDataMap[eClass] = &sqlDecoderClassData{
					eClass:   eClass,
					eFactory: ecore.GetRegistryFactory(d.packageRegistry, ePackage),
				}
				d.classes = append(d.classes, eClass)
				return nil
			},
		})
}

func (d *Decoder) decodeObjects() error {
	// the columns are selected by name : the container columns, when there are, come before the
	// object id column
	table := d.schema.objectsTable
	columns := []string{table.key.columnName, "classID"}
	if d.isObjectID {
		columns = append(columns, d.objectIDName)
	}
	return d.executeQueryTransient(
		table.selectQuery(columns, "", ""),
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				sqlObjectID := stmt.ColumnInt64(0)
				classID := stmt.ColumnInt64(1)
				eClass, _ := d.sqlIDManager.GetClassFromID(classID)
				if eClass == nil {
					return fmt.Errorf("unable to find class with id '%v'", classID)
				}

				// class data
				classData := d.classDataMap[eClass]
				if classData == nil {
					return fmt.Errorf("unable to find class data with id '%v'", classID)
				}

				// create & register object
				eObject, err := classData.create()
				if err != nil {
					return err
				}
				d.sqlIDManager.SetObjectID(eObject, sqlObjectID)

				// set its id
				if d.objectIDManager != nil {
					if d.isObjectID {
						switch stmt.ColumnType(2) {
						case sqlite.TypeNull:
						case sqlite.TypeText:
							objectID := stmt.ColumnText(2)
							if err := d.objectIDManager.SetID(eObject, objectID); err != nil {
								return err
							}
						}
					} else if d.objectIDName == d.schema.objectsTable.key.columnName {
						// object id is sql id
						if err := d.objectIDManager.SetID(eObject, sqlObjectID); err != nil {
							return err
						}
					}
				}
				return nil
			},
		})
}

// decodeFeatures decodes the features of the objects : the tables are read and the values
// decoded in parallel, one task per class, and the objects are set serially once every
// task is done, since setting a feature modifies other objects (containers, opposites).
// The classes are set in the order of their ids, so that a decode does the same each time.
func (d *Decoder) decodeFeatures() error {
	// the classes to decode : each leaf class and its super types, once
	decoded := map[ecore.EClass]struct{}{}
	classes := []ecore.EClass{}
	for _, eClass := range d.classes {
		itSuper := eClass.GetEAllSuperTypes().Iterator()
		for eClass != nil {
			if _, isDecoded := decoded[eClass]; !isDecoded {
				decoded[eClass] = struct{}{}
				classes = append(classes, eClass)
			}
			// next super class
			if itSuper.HasNext() {
				eClass = itSuper.Next().(ecore.EClass)
			} else {
				eClass = nil
			}
		}
	}
	// one task per class, writing its setters in its own slot
	setters := make([][]featureSetter, len(classes))
	decoding := make([]*promise.Promise[any], 0, len(classes))
	for task, eClass := range classes {
		decoding = append(decoding, promise.NewWithPool(func(resolve func(any), reject func(error)) {
			classSetters, err := d.decodeClassFeatures(eClass)
			if err != nil {
				reject(err)
			} else {
				setters[task] = classSetters
				resolve(nil)
			}
		}, d.promisePool))
	}
	if len(decoding) > 0 {
		_, err := promise.AllWithPool(context.Background(), d.promisePool, decoding...).Await(context.Background())
		if err != nil {
			return err
		}
	}
	// a containment cycle is refused before setting anything : the walks up the containers of
	// its objects would never end
	if err := checkContainment(setters); err != nil {
		return err
	}
	// set the features
	for _, classSetters := range setters {
		for _, setter := range classSetters {
			setter.set()
		}
	}
	return nil
}

// featureSetter sets a feature of a decoded object
type featureSetter struct {
	set       func()
	container ecore.EObject   // the object whose containment feature is set
	contents  []ecore.EObject // the objects it contains then
}

// newFeatureSetter returns the setter of the value of a feature of an object
func newFeatureSetter(eObject ecore.EObject, feature ecore.EStructuralFeature, set func(), values ...any) featureSetter {
	setter := featureSetter{set: set}
	if eReference, _ := feature.(ecore.EReference); eReference != nil && eReference.IsContainment() {
		setter.container = eObject
		for _, value := range values {
			if eObject, _ := value.(ecore.EObject); eObject != nil {
				setter.contents = append(setter.contents, eObject)
			}
		}
	}
	return setter
}

// checkContainment returns an error if the containment features set by setters, in their order,
// lead to an object contained in itself or in one of its descendants. The decoded objects have
// no container before : the container of an object is the last one setting it in its contents.
func checkContainment(setters [][]featureSetter) error {
	containers := map[ecore.EObject]ecore.EObject{}
	for _, classSetters := range setters {
		for _, setter := range classSetters {
			for _, eObject := range setter.contents {
				containers[eObject] = setter.container
			}
		}
	}
	const (
		visiting = 1 // a container of the object being visited
		visited  = 2
	)
	states := make(map[ecore.EObject]int, len(containers))
	var path []ecore.EObject
	for eObject := range containers {
		path = path[:0]
		for current := eObject; current != nil && states[current] == 0; current = containers[current] {
			states[current] = visiting
			path = append(path, current)
			if container := containers[current]; container != nil && states[container] == visiting {
				return fmt.Errorf("invalid containment: an object of class '%s' is contained in itself or in one of its descendants", container.EClass().GetName())
			}
		}
		for _, visitedObject := range path {
			states[visitedObject] = visited
		}
	}
	return nil
}

// decodeClassFeatures decodes the features of a class : it returns the functions setting them
func (d *Decoder) decodeClassFeatures(eClass ecore.EClass) (setters []featureSetter, err error) {
	classSchema := d.schema.getClassSchema(eClass)
	columnFeatures := []*sqlFeatureSchema{}
	for _, featureData := range classSchema.features {
		if featureData.column != nil {
			columnFeatures = append(columnFeatures, featureData)
		} else if featureData.table != nil {
			if setters, err = d.decodeTableFeature(featureData.table, featureData, setters); err != nil {
				return nil, err
			}
		}
	}
	return d.decodeColumnFeatures(classSchema.table, columnFeatures, setters)
}

func (d *Decoder) decodeColumnFeatures(table *sqlTable, columnFeatures []*sqlFeatureSchema, setters []featureSetter) ([]featureSetter, error) {
	if len(columnFeatures) == 0 {
		return setters, nil
	}
	// the columns are selected by name, as the class may have changed since the database was
	// written: a feature added to the class has no column, and is left unset
	existing, err := d.tableColumns(table.name)
	if err != nil {
		return nil, err
	}
	columns := []string{table.key.columnName}
	presentFeatures := make([]*sqlFeatureSchema, 0, len(columnFeatures))
	for _, columnData := range columnFeatures {
		if _, isColumn := existing[columnData.column.columnName]; isColumn {
			columns = append(columns, columnData.column.columnName)
			presentFeatures = append(presentFeatures, columnData)
		}
	}
	if len(presentFeatures) == 0 {
		return setters, nil
	}
	columnFeatures = presentFeatures
	if err := d.executeQuery(
		table.selectQuery(columns, "", ""),
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				objectID := stmt.ColumnInt64(0)
				eObject, _ := d.sqlIDManager.GetObjectFromID(objectID)
				if eObject == nil {
					return fmt.Errorf("unable to find object with id '%v'", objectID)
				}

				// for each column
				for i, columnData := range columnFeatures {
					// the encoder writes NULL for a feature that is not set : it keeps its default
					// value, where decodeFeatureValue would give the zero of its type
					if stmt.ColumnType(i+1) == sqlite.TypeNull {
						continue
					}
					value := decodeAny(stmt, i+1)
					columnValue, err := d.decodeFeatureValue(columnData, value)
					if err != nil {
						return err
					}
					// column value is nil, if column is not set
					// so use default value
					if columnValue != nil {
						feature := columnData.feature
						setters = append(setters, newFeatureSetter(eObject, feature, func() { eObject.ESet(feature, columnValue) }, columnValue))
					}
				}
				return nil
			},
		}); err != nil {
		return nil, err
	}
	return setters, nil
}

func (d *Decoder) decodeTableFeature(table *sqlTable, tableFeature *sqlFeatureSchema, setters []featureSetter) ([]featureSetter, error) {
	// a many feature added to the class since the database was written has no table: left empty
	if exists, err := d.hasTable(table.name); err != nil {
		return nil, err
	} else if !exists {
		return setters, nil
	}
	column := table.columns[len(table.columns)-1].columnName
	query := table.selectQuery([]string{table.key.columnName, column}, "", table.keyName()+" ASC, idx ASC")
	feature := tableFeature.feature
	values := []any{}
	var id int64 = -1
	if err := d.executeQuery(
		query,
		&sqlitex.ExecOptions{
			ResultFunc: func(stmt *sqlite.Stmt) error {
				// object id
				objectID := stmt.ColumnInt64(0)
				value := decodeAny(stmt, 1)
				decoded, err := d.decodeFeatureValue(tableFeature, value)
				if err != nil {
					return err
				}

				if id == -1 {
					id = objectID
				} else if id != objectID {
					setter, err := d.decodeFeatureList(id, feature, values)
					if err != nil {
						return err
					}
					setters = append(setters, setter)
					values = nil
				}
				id = objectID
				values = append(values, decoded)
				return nil
			},
		}); err != nil {
		return nil, err
	}
	if id != -1 {
		setter, err := d.decodeFeatureList(id, feature, values)
		if err != nil {
			return nil, err
		}
		setters = append(setters, setter)
	}
	return setters, nil
}

// decodeFeatureList returns the function adding values to the list feature of an object
func (d *Decoder) decodeFeatureList(objectID int64, feature ecore.EStructuralFeature, values []any) (featureSetter, error) {
	eObject, _ := d.sqlIDManager.GetObjectFromID(objectID)
	if eObject == nil {
		return featureSetter{}, fmt.Errorf("unable to find object with id '%v'", objectID)
	}
	return newFeatureSetter(eObject, feature, func() {
		if len(values) > 0 {
			eList := eObject.EGetResolve(feature, false).(ecore.EList)
			existing := eList.Size()
			eList.AddAll(ecore.NewImmutableEList(values))
			if existing > 0 {
				// the inverse of an opposite set before put some values in the list, in the order
				// it was set in, and AddAll added none of them again : the stored order wins
				orderList(eList, values)
			}
		}
	}, values...), nil
}

// orderList moves the values of list to the positions they have in values : the values come
// first, in their order, then the other values of the list
func orderList(list ecore.EList, values []any) {
	for i, value := range values {
		if i < list.Size() && list.Get(i) == value {
			continue
		}
		if position := list.IndexOf(value); position > i {
			list.Move(position, i)
		}
	}
}

func (d *Decoder) addError(err error) {
	location := ""
	if uri := d.resource.GetURI(); uri != nil {
		location = uri.String()
	}
	d.resource.GetErrors().Add(ecore.NewEDiagnosticImpl(err.Error(), location, 0, 0))
}
