package sqlite

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/masagroup/soft.go/ecore"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"

	"go.uber.org/zap"
)

const (
	OPTION_KEEP_DEFAULTS         = "KEEP_DEFAULTS"         // keep default values
	OPTION_CODEC_VERSION         = "CODEC_VERSION"         // codec version ( int64 or int )
	OPTION_OBJECT_ID             = "OBJECT_ID"             // object id column name ( string )
	OPTION_CONTAINER_ID          = "CONTAINER_ID"          // container id ( boolean ) if true, encode object's container and container feature id
	OPTION_SQL_ID_MANAGER        = "SQL_ID_MANAGER"        // SQL id manager
	OPTION_IN_MEMORY_DATABASE    = "IN_MEMORY_DATABASE"    // uses a memory database
	OPTION_DECODER_WITH_FEATURES = "DECODER_WITH_FEATURES" // decoder with object features
	OPTION_DECODER_WITH_OBJECTS  = "DECODER_WITH_OBJECTS"  // decoder with objects ( boolean ): false decodes only the objects of the contents, unless the features are decoded, which need every object
	OPTION_DECODER_DB_PATH       = "DECODER_DB_PATH"
	OPTION_LOGGER                = "LOGGER"
	OPTION_OPERATION_TIMEOUT     = "OPERATION_TIMEOUT" // store : duration an operation waits for the writer waiting for the lock of an object, ten times that for a writer otherwise busy, before failing with ErrStoreOperationTimeout ( time.Duration )
	OPTION_MAX_ALLOC_SIZE        = "MAX_ALLOC_SIZE"
	OPTION_COMMIT_MAX_OPERATIONS = "COMMIT_MAX_OPERATIONS" // store : operations after which the writer commits when its queue is never empty ( int )
	OPTION_COMMIT_MAX_DURATION   = "COMMIT_MAX_DURATION"   // store : duration after which the writer commits when its queue is never empty ( time.Duration )
)

type Codec struct {
}

const sqlCodecVersion int64 = 1

func sqlTmpDB(prefix string) (string, error) {
	try := 0
	for {
		randBytes := make([]byte, 16)
		_, err := rand.Read(randBytes)
		if err != nil {
			return "", err
		}
		f := filepath.Join(os.TempDir(), prefix+"."+hex.EncodeToString(randBytes)+".sqlite")
		// an existing file has no error: another name is drawn
		if _, err = os.Stat(f); err == nil {
			if try++; try < 10000 {
				continue
			}
			return "", &fs.PathError{Op: "sqlTmpDB", Path: prefix, Err: fs.ErrExist}
		}
		return f, nil
	}
}

// sqlMemoryDB returns the uri of a new shared-cache memory database, named after prefix. A memory
// database is shared by its name in the whole process: a name of its own keeps two codecs, or two
// stores, from using one database (audit H07, I01).
func sqlMemoryDB(prefix string) (string, error) {
	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		return "", err
	}
	return "file:" + url.PathEscape(prefix+"."+hex.EncodeToString(randBytes)) + "?mode=memory&cache=shared", nil
}

// optionCodecVersion returns the codec version of options, an int64 or an int, and whether there is
// one: the encoders, decoders and stores read it the same way
func optionCodecVersion(options map[string]any) (int64, bool) {
	switch v := options[OPTION_CODEC_VERSION].(type) {
	case int64:
		return v, true
	case int:
		return int64(v), true
	}
	return 0, false
}

// optionLogger returns the logger of options, or a no-op logger when there is none or the value
// is not a logger
func optionLogger(options map[string]any) *zap.Logger {
	if l, _ := options[OPTION_LOGGER].(*zap.Logger); l != nil {
		return l
	}
	return zap.NewNop()
}

func (d *Codec) NewEncoder(resource ecore.EResource, w io.Writer, options map[string]any) ecore.EEncoder {
	return NewWriterEncoder(w, resource, options)
}
func (d *Codec) NewDecoder(resource ecore.EResource, r io.Reader, options map[string]any) ecore.EDecoder {
	return NewReaderDecoder(r, resource, options)
}

type sqlFeatureKind int

const (
	sfkTransient sqlFeatureKind = iota
	sfkFloat64
	sfkFloat32
	sfkInt
	sfkInt64
	sfkInt32
	sfkInt16
	sfkByte
	sfkBool
	sfkString
	sfkByteArray
	sfkEnum
	sfkDate
	sfkData
	sfkDataList
	sfkObject
	sfkObjectList
	sfkObjectReference
	sfkObjectReferenceList
)

func getSQLCodecFeatureKind(eFeature ecore.EStructuralFeature) sqlFeatureKind {
	if eFeature.IsTransient() {
		return sfkTransient
	} else if eReference, _ := eFeature.(ecore.EReference); eReference != nil {
		if eReference.IsContainment() {
			if eReference.IsMany() {
				return sfkObjectList
			} else {
				return sfkObject
			}
		}
		opposite := eReference.GetEOpposite()
		if opposite != nil && opposite.IsContainment() {
			return sfkTransient
		}
		if eReference.IsResolveProxies() {
			if eReference.IsMany() {
				return sfkObjectReferenceList
			} else {
				return sfkObjectReference
			}
		}
		if eReference.IsContainer() {
			return sfkTransient
		}
		if eReference.IsMany() {
			return sfkObjectList
		} else {
			return sfkObject
		}
	} else if eAttribute, _ := eFeature.(ecore.EAttribute); eAttribute != nil {
		if eAttribute.IsMany() {
			return sfkDataList
		} else {
			eDataType := eAttribute.GetEAttributeType()
			if eEnum, _ := eDataType.(ecore.EEnum); eEnum != nil {
				return sfkEnum
			}

			switch instanceTypeName(eDataType) {
			case "float64", "java.lang.Double", "double":
				return sfkFloat64
			case "float32", "java.lang.Float", "float":
				return sfkFloat32
			case "int", "java.lang.Integer":
				return sfkInt
			case "int64", "java.lang.Long", "java.math.BigInteger", "long":
				return sfkInt64
			case "int32":
				return sfkInt32
			case "int16", "java.lang.Short", "short":
				return sfkInt16
			case "byte":
				return sfkByte
			case "bool", "java.lang.Boolean", "boolean":
				return sfkBool
			case "string", "java.lang.String":
				return sfkString
			case "[]byte", "java.util.ByteArray":
				return sfkByteArray
			case "*time/time.Time", "java.util.Date":
				return sfkDate
			}

			return sfkData
		}
	}
	return -1
}

type CodecIDManager interface {
	SetPackageID(ecore.EPackage, int64)
	SetObjectID(ecore.EObject, int64)
	SetClassID(ecore.EClass, int64)
	SetEnumLiteralID(ecore.EEnumLiteral, int64)
}

// instanceTypeName returns the Go type of the values of eDataType: the instance type of its GenGo
// annotation if any, as ecore's factory creates them, else its instance type name.
func instanceTypeName(eDataType ecore.EDataType) string {
	if eAnnotation := eDataType.GetEAnnotation("http://net.masagroup/soft/2019/GenGo"); eAnnotation != nil {
		if name, _ := eAnnotation.GetDetails().GetValue("instanceTypeName").(string); name != "" {
			return name
		}
	}
	return eDataType.GetInstanceTypeName()
}
