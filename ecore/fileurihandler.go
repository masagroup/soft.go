package ecore

import (
	"errors"
	"io"
	"net/url"
	"os"
	"runtime"
	"strings"
)

// URIHandler ...
type FileURIHandler struct {
}

func (fuh *FileURIHandler) CanHandle(uri *URI) bool {
	return uri.scheme == "file" || (len(uri.scheme) == 0 && len(uri.host) == 0 && len(uri.query) == 0)
}

// fileName returns the file of uri: on windows, "/C:/dir/file" is "C:/dir/file", and a path
// without drive keeps its leading '/'; the file of "file://server/share/file" is the UNC path
// "//server/share/file"
func fileName(uri *URI) (string, error) {
	name := uri.Path()
	if len(name) == 0 {
		return "", errors.New("the uri '" + uri.String() + "' has no file path")
	}
	if runtime.GOOS == "windows" && len(name) >= 3 && name[0] == '/' && name[2] == ':' {
		name = name[1:]
	}
	// a host other than localhost is the server of a UNC path, as EMF's toFileString
	if host := uri.Host(); host != "" && !strings.EqualFold(host, "localhost") {
		name = "//" + host + name
	}
	// the path of a uri is escaped, the name of the file is not (as EMF's toFileString)
	if strings.IndexByte(name, '%') >= 0 {
		decoded, err := url.PathUnescape(name)
		if err != nil {
			return "", errors.New("the uri '" + uri.String() + "' has an invalid file path: " + err.Error())
		}
		name = decoded
	}
	return name, nil
}

func (fuh *FileURIHandler) CreateReader(uri *URI) (io.ReadCloser, error) {
	name, err := fileName(uri)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	return f, nil
}

// CreateWriter returns a writer of the file of uri that replaces the file when it is closed: the
// file keeps its content until then, and for ever if the writer is aborted (a failed save)
func (fuh *FileURIHandler) CreateWriter(uri *URI) (io.WriteCloser, error) {
	name, err := fileName(uri)
	if err != nil {
		return nil, err
	}
	w, err := newAtomicFileWriter(name)
	if err != nil {
		return nil, err
	}
	return w, nil
}
