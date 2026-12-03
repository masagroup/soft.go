// *****************************************************************************
// Copyright(c) 2021 MASA Group
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// *****************************************************************************

package ecore

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURI_Constructor(t *testing.T) {
	assert.Equal(t, NewURIBuilder(nil).SetScheme("http").URI(), NewURI("http:"))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("http").SetHost("host").URI(), NewURI("http://host"))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("http").SetHost("host").SetPort("10020").URI(), NewURI("http://host:10020"))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("http").SetHost("host").SetPort("10020").SetPath("/path/path2").URI(), NewURI("http://host:10020/path/path2"))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("http").SetHost("host").SetPort("10020").SetPath("/path/path2").SetQuery("key1=foo&key2=&key3&=bar&=bar=").URI(), NewURI("http://host:10020/path/path2?key1=foo&key2=&key3&=bar&=bar="))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("http").SetHost("host").SetPort("10020").SetPath("/path/path2").SetFragment("fragment").URI(), NewURI("http://host:10020/path/path2#fragment"))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("file").SetHost("file.txt").SetQuery("query").SetFragment("fragment").URI(), NewURI("file://file.txt?query#fragment"))
	assert.Equal(t, NewURIBuilder(nil).SetScheme("file").SetPath("/file.txt").SetQuery("query").SetFragment("fragment").URI(), NewURI("file:/file.txt?query#fragment"))
	assert.Equal(t, NewURIBuilder(nil).SetFragment("fragment").URI(), NewURI("#fragment"))
	assert.Equal(t, NewURIBuilder(nil).SetPath("path").URI(), NewURI("path"))
	assert.Equal(t, NewURIBuilder(nil).SetPath("./path").URI(), NewURI("./path"))
}

func TestURI_ParseURI(t *testing.T) {
	{
		uri, err := ParseURI("2http:///file.txt")
		assert.NotNil(t, err)
		assert.Nil(t, uri)
	}
	{
		uri, err := ParseURI("file:///path#fragment")
		assert.Nil(t, err)
		assert.NotNil(t, uri)
		assert.Equal(t, "file:///path#fragment", uri.String())
	}
}

func TestURI_IsAbsolute(t *testing.T) {
	assert.True(t, NewURI("http://toto").IsAbsolute())
	assert.False(t, NewURI("/toto").IsAbsolute())
}

func TestURI_IsOpaque(t *testing.T) {
	assert.True(t, NewURI("http://toto").IsOpaque())
	assert.False(t, NewURI("http://toto/").IsOpaque())
}

func TestURI_IsEmpty(t *testing.T) {
	{
		u := &URI{}
		assert.True(t, u.IsEmpty())
	}
	{
		u := &URI{scheme: "t"}
		assert.False(t, u.IsEmpty())
	}
}

func TestURI_Normalize(t *testing.T) {
	assert.Equal(t, NewURI("http://host:10020"), NewURI("http://host:10020").Normalize())
	assert.Equal(t, NewURI("http://host:10020/"), NewURI("http://host:10020/").Normalize())
	assert.Equal(t, NewURI("http://host:10020/path"), NewURI("http://host:10020/path").Normalize())
	assert.Equal(t, NewURI("http://host:10020/path"), NewURI("http://host:10020/./path").Normalize())
	assert.Equal(t, NewURI("http://host:10020/path2"), NewURI("http://host:10020/path/../path2").Normalize())
	assert.Equal(t, NewURI("http://host:10020/path/path2"), NewURI("http://host:10020/path/./path2").Normalize())
}

func TestURI_Resolve(t *testing.T) {
	assert.Equal(t, NewURI("http://host:10020/path2/"), NewURI("http://host:10020/path/").Resolve(NewURI("http://host:10020/path2/")))
	assert.Equal(t, NewURI("http://host:10020/path2"), NewURI("http://host:10020/path/").Resolve(NewURI("../path2")))
	assert.Equal(t, NewURI("http://host:10020/path2"), NewURI("http://host:10020/path/").Resolve(NewURI("/path2")))
	assert.Equal(t, NewURI("http://host:10020/path/path2"), NewURI("http://host:10020/path/").Resolve(NewURI("./path2")))
	assert.Equal(t, NewURI("path/path3"), NewURI("path/path2").Resolve(NewURI("path3")))
}

func TestURI_Relativize(t *testing.T) {
	assert.Equal(t, NewURI("path2"), NewURI("http://host:10020/path/").Relativize(NewURI("http://host:10020/path/path2")))
	assert.Equal(t, NewURI("path1"), NewURI("testdata/path2").Relativize(NewURI("testdata/path1")))
}

func TestURI_ReplacePrefix(t *testing.T) {
	assert.Nil(t, NewURI("http://").ReplacePrefix(NewURI("file://"), nil))
	assert.Nil(t, NewURI("http://host").ReplacePrefix(NewURI("http://host2/path"), nil))
	assert.Nil(t, NewURI("http://host").ReplacePrefix(NewURI("http://host2/path"), nil))
	assert.Nil(t, NewURI("test/toto").ReplacePrefix(NewURI("info"), nil))
	{
		uri := NewURI("test:///toto").ReplacePrefix(&URI{scheme: "test"}, &URI{scheme: "file"})
		require.NotNil(t, uri)
		assert.Equal(t, "file", uri.Scheme())
	}
	{
		uri := NewURI("").ReplacePrefix(NewURI(""), NewURI("file"))
		require.NotNil(t, uri)
		assert.Equal(t, "file", uri.Path())
	}
	{
		uri := NewURI("toto").ReplacePrefix(NewURI(""), NewURI("test/"))
		require.NotNil(t, uri)
		assert.Equal(t, "test/toto", uri.Path())
	}
	{
		uri := NewURI("test/toto").ReplacePrefix(NewURI("test/toto"), NewURI("test2"))
		require.NotNil(t, uri)
		assert.Equal(t, "test2", uri.Path())
	}
	{
		uri := NewURI("test/toto").ReplacePrefix(NewURI("test"), NewURI("test2"))
		require.NotNil(t, uri)
		assert.Equal(t, "test2/toto", uri.Path())
	}
}

func TestCreateFileURI(t *testing.T) {
	assert.Equal(t, &URI{}, CreateFileURI(""))
	if runtime.GOOS == "windows" {
		assert.Equal(t, NewURI("test/toto"), CreateFileURI("test\\toto"))
		assert.Equal(t, NewURI("file:D:/test/toto"), CreateFileURI("D:\\test\\toto"))
	} else {
		assert.Equal(t, NewURI("test/toto"), CreateFileURI("test/toto"))
		assert.Equal(t, NewURI("file:/test/toto"), CreateFileURI("/test/toto"))
	}
}

func TestCreateMemoryURI(t *testing.T) {
	assert.Nil(t, CreateMemoryURI(""))
	assert.Equal(t, NewURI("memory:path"), CreateMemoryURI("path"))
	assert.Equal(t, "memory:path", CreateMemoryURI("path").String())
}

func TestURI_Authority(t *testing.T) {
	assert.Equal(t, "", NewURI("http:///file.text").Authority())
	assert.Equal(t, "", NewURI("http:/file.text").Authority())
	assert.Equal(t, "host", NewURI("http://host/file.text").Authority())
	assert.Equal(t, "host:10", NewURI("http://host:10/file.text").Authority())
	assert.Equal(t, "userinfo@host:10", NewURI("http://userinfo@host:10/file.text").Authority())
}

func TestURI_Cache(t *testing.T) {
	uri1 := NewURI("http://cache")
	uri2 := NewURI("http://cache")
	assert.Same(t, uri1, uri2)
	assert.Same(t, uri1, NewURIBuilder(nil).SetScheme("http").SetHost("cache").URI())
}

func TestURI_CacheConcurrent(t *testing.T) {
	const n = 16
	uris := make([]*URI, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			if i%2 == 0 {
				uris[i] = NewURI("http://concurrent")
			} else {
				uris[i] = NewURIBuilder(nil).SetScheme("http").SetHost("concurrent").URI()
			}
		})
	}
	wg.Wait()
	for _, uri := range uris {
		assert.Same(t, uris[0], uri)
	}
}

func TestURI_CacheCollected(t *testing.T) {
	p := weak.Make(NewURI("http://collected"))
	require.Eventually(t, func() bool {
		runtime.GC()
		_, ok := uriCache.m.Load("http://collected")
		return p.Value() == nil && !ok
	}, time.Second, 10*time.Millisecond)

	// a new uri is created and cached
	uri := NewURI("http://collected")
	assert.Equal(t, "http://collected", uri.String())
	assert.Same(t, uri, NewURI("http://collected"))
}

// ReplacePrefix takes the scheme, the authority and the path prefix of the new prefix, as EMF's
// URI.Hierarchical.replacePrefix: the authority of the uri was kept, so a uri map to another
// authority gave another uri (audit D04).
func TestURI_ReplacePrefix_Authority(t *testing.T) {
	for _, tc := range []struct{ uri, oldPrefix, newPrefix, want string }{
		{"http://model/a/b.xml#//x", "http://model/", "file:///C:/models/", "file:///C:/models/a/b.xml#//x"},
		{"http://a.org/m/x.xml", "http://a.org/m/", "http://b.org/n/", "http://b.org/n/x.xml"},
		{"lib:/x.xml?q", "lib:/", "http://user:pw@b.org:80/lib/", "http://user:pw@b.org:80/lib/x.xml?q"},
		{"platform:/resource/p/m.xml", "platform:/resource/", "file:///C:/ws/", "file:///C:/ws/p/m.xml"},
		{"http://a.org/m/x.xml", "http://a.org/m/", "lib:/", "lib:/x.xml"},
	} {
		got := NewURI(tc.uri).ReplacePrefix(NewURI(tc.oldPrefix), NewURI(tc.newPrefix))
		if assert.NotNil(t, got, tc.uri) {
			assert.Equal(t, tc.want, got.String(), tc.uri)
			assert.True(t, NewURI(tc.want).Equals(got), tc.uri)
			assert.Equal(t, NewURI(tc.newPrefix).Host(), got.Host(), tc.uri)
		}
	}
}

// A parsed uri keeps its components escaped as written, as EMF's URI, and the uris derived from
// it are the uris of the same texts: the path and the fragment were decoded, and the derived uris
// were built from the decoded components, so that the uri without fragment of a proxy was not the
// uri of its resource (audit D09).
func TestURI_ComponentsKeepTheirEscapes(t *testing.T) {
	uri := NewURI("dir/a%20b.xml#//@x.0")
	assert.Equal(t, "dir/a%20b.xml", uri.Path())
	assert.Equal(t, "//@x.0", uri.Fragment())
	assert.True(t, NewURI("dir/a%20b.xml").Equals(uri.TrimFragment()))
	assert.Equal(t, "dir/a%20b.xml?q", NewURI("dir/a%20b.xml?q#f").TrimFragment().String())
	assert.Equal(t, "dir/a%20b.xml#f", NewURI("dir/a%20b.xml?q#f").TrimQuery().String())
	assert.Equal(t, "file:///C:/my%20dir/other.xml#/", NewURI("file:///C:/my%20dir/base.xml").Resolve(NewURI("other.xml#/")).String())
	assert.Equal(t, "//@a%2Fb", NewURI("a.xml#//@a%2Fb").Fragment(), "an escaped '/' of a fragment is not a separator")
	assert.Equal(t, "my%20dir/a.xml", NewURI("my%20dir/./a.xml").Normalize().String())
	user := NewURI("http://u%40x:p%3Aw@host:80/p%20q")
	assert.Equal(t, "u%40x", user.Username())
	assert.Equal(t, "p%3Aw", user.Password())
	assert.Equal(t, "host", user.Host())
	assert.Equal(t, "80", user.Port())
	assert.Equal(t, "/p%20q", user.Path())
	assert.Equal(t, "http://u%40x:p%3Aw@host:80/p%20q", NewURIBuilder(user).URI().String())
	assert.Equal(t, "b:c", NewURI("file:b:c").Path(), "opaque")

	// the resource of an escaped uri is found through the uri of a proxy to one of its objects
	rs := NewEResourceSetImpl()
	r := rs.CreateResource(NewURI("dir/a%20b.xml"))
	root := NewDynamicEObjectImpl()
	r.GetContents().Add(root)
	assert.Same(t, root, rs.GetEObject(NewURI("dir/a%20b.xml#/"), false))
	assert.Equal(t, 1, rs.GetResources().Size())
}

// The cache of uris gives the same components to a text whether it was parsed or built first: the
// parsed components were decoded, the built ones not, and the first one cached won (audit D10).
func TestURI_CacheParsedOrBuiltFirst(t *testing.T) {
	built := NewURIBuilder(nil).SetPath("zz/p%20q.xml").URI()
	parsed := NewURI("zz/p%20q.xml")
	assert.Same(t, built, parsed)
	assert.Equal(t, "zz/p%20q.xml", parsed.Path())

	parsed = NewURI("yy/p%20q.xml")
	built = NewURIBuilder(nil).SetPath("yy/p%20q.xml").URI()
	assert.Same(t, parsed, built)
	assert.Equal(t, "yy/p%20q.xml", built.Path())
}

// CreateFileURI escapes what the parser would read otherwise, and a file uri is opened as the file
// of its decoded path: a name holding '%', '#' or '?' gave a text which did not parse back, or to
// another uri (audit D09).
func TestCreateFileURI_Escapes(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"dir9/50%.xml", "dir9/50%25.xml"},
		{"dir/a#b?.xml", "dir/a%23b%3F.xml"},
		{"a:b/c:d.xml", "a%3Ab/c:d.xml"},
		{"dir/a\tb.xml", "dir/a%09b.xml"},
		{"my dir/a.xml", "my dir/a.xml"},
	} {
		uri := CreateFileURI(tc.path)
		require.NotNil(t, uri, tc.path)
		assert.Equal(t, tc.want, uri.String(), tc.path)
		parsed, err := ParseURI(tc.want)
		require.NoError(t, err, tc.path)
		assert.Equal(t, uri.Path(), parsed.Path(), tc.path)
		assert.Empty(t, parsed.Scheme(), tc.path)
		name, err := fileName(uri)
		require.NoError(t, err, tc.path)
		assert.Equal(t, tc.path, name, tc.path)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "a b%#.xml")
	require.NoError(t, os.WriteFile(path, []byte("content"), 0o600))
	handler := &FileURIHandler{}
	uri := CreateFileURI(path)
	require.True(t, handler.CanHandle(uri))
	rd, err := handler.CreateReader(NewURI(uri.String()))
	require.NoError(t, err)
	content, err := io.ReadAll(rd)
	require.NoError(t, err)
	require.NoError(t, rd.Close())
	assert.Equal(t, "content", string(content))
}

// an empty authority ("file:///path") is kept by the uris built from a uri
func TestURI_EmptyAuthority(t *testing.T) {
	base := NewURI("file:///a/library.xml")
	assert.Equal(t, "file:///a/other.xml#//@books.0", base.Resolve(NewURI("other.xml#//@books.0")).String())
	assert.Equal(t, "file:///a/library.xml#//@books.0", base.Resolve(NewURI("#//@books.0")).String())
	assert.Equal(t, "file:///b/other.xml", base.Resolve(NewURI("/b/other.xml")).String())
	assert.Equal(t, "file:///a/library.xml", NewURI("file:///a/library.xml#f").TrimFragment().String())
	assert.Equal(t, "file:///a/library.xml", NewURI("file:///a/library.xml?q").TrimQuery().String())
	assert.Equal(t, "file:///b/library.xml", NewURI("file:///a/../b/library.xml").Normalize().String())
	assert.Equal(t, "file:///a/library.xml#f", NewURIBuilder(base).SetFragment("f").URI().String())
	assert.Equal(t, "file:///c/library.xml", base.ReplacePrefix(NewURI("file:///a"), NewURI("file:///c")).String())
	assert.True(t, base.Resolve(NewURI("#f")).TrimFragment().Equals(base))

	// without authority, and an authority given by the reference
	noAuthority := NewURI("file:/a/library.xml")
	assert.Equal(t, "file:/a/other.xml", noAuthority.Resolve(NewURI("other.xml")).String())
	assert.Equal(t, "file:/a/library.xml", NewURI("file:/a/library.xml#f").TrimFragment().String())
	assert.Equal(t, "http://h/b", NewURI("http://g/a").Resolve(NewURI("//h/b")).String())
	assert.Equal(t, "a/b", NewURIFromComponents("", "", "", "", "", "a/b", "", "").String())
}

// Resolve against a base without path, an empty reference, a query-only reference, as EMF
// URI.resolve; parent segments above the root are kept, as EMF (preserveRootParents) (audit D11).
func TestURI_ResolveEdgeCases(t *testing.T) {
	for _, test := range []struct{ base, ref, expected string }{
		{"http://h", "a.xml", "http://h/a.xml"},
		{"http://h", "a.xml#f", "http://h/a.xml#f"},
		{"http://h", "?q", "http://h?q"},
		{"http://h/d/a.xml#f", "", "http://h/d/a.xml"},
		{"http://h/d/a.xml?q#f", "", "http://h/d/a.xml?q"},
		{"http://h/d/a.xml", "?q=1", "http://h/d/?q=1"},
		{"http://h/d/a.xml", "?q=1#f", "http://h/d/?q=1#f"},
		{"http://h/d/a.xml", "../../x.xml", "http://h/../x.xml"},
		{"http://h/d/a.xml", "#f", "http://h/d/a.xml#f"},
		{"http://h/d/a.xml", "b.xml", "http://h/d/b.xml"},
		{"file:///a/c.xml", "./x:y.xml", "file:///a/x:y.xml"},
	} {
		assert.Equal(t, test.expected, NewURI(test.base).Resolve(NewURI(test.ref)).String(), "%s resolve %s", test.base, test.ref)
	}
}

// Relativize gives a reference that resolves back to the uri (audit D11).
func TestURI_RelativizeEdgeCases(t *testing.T) {
	for _, test := range []struct{ base, uri, expected string }{
		// a first segment with a colon is not read as a scheme
		{"file:///a/c.xml", "file:///a/x:y.xml", "./x:y.xml"},
		{"file:///a/c.xml", "file:///a/b/x:y.xml", "b/x:y.xml"},
		// another query of the same document keeps its last segment, as EMF deresolve
		{"file:///a/c.xml", "file:///a/c.xml?v=2", "c.xml?v=2"},
		{"file:///a/c.xml?v=1", "file:///a/c.xml", "c.xml"},
		{"file:///a/c.xml?v=1", "file:///a/c.xml?v=1#f", "#f"},
		{"file:///a/c.xml", "file:///a/c.xml#f", "#f"},
		// the directory of the base
		{"file:///a/c.xml", "file:///a/", "."},
		{"file:///a/c.xml", "file:///a/d.xml#f", "d.xml#f"},
		// a directory without query, from a base with one: a lone fragment would keep the query
		{"http://h/a/?x", "http://h/a/#f", ".#f"},
		{"http://h?x", "http://h#f", "http://h#f"},
	} {
		base := NewURI(test.base)
		relative := base.Relativize(NewURI(test.uri))
		assert.Equal(t, test.expected, relative.String(), "%s relativize %s", test.base, test.uri)
		assert.Equal(t, test.uri, base.Resolve(NewURI(relative.String())).String(), "%s resolve %s", test.base, relative)
	}
}

// An IPv6 host keeps its brackets and is not split at its colons (audit D16).
func TestURI_IPv6Host(t *testing.T) {
	uri := NewURI("http://[::1]:8080/p")
	require.NotNil(t, uri)
	assert.Equal(t, "[::1]", uri.Host())
	assert.Equal(t, "8080", uri.Port())
	assert.Equal(t, "/p", uri.Path())
	assert.Equal(t, "[::1]:8080", uri.Authority())
	assert.Equal(t, "http://[::1]:8080/q", uri.Resolve(NewURI("q")).String())

	uri = NewURI("http://user@[fe80::1%25en0]/p")
	require.NotNil(t, uri)
	assert.Equal(t, "[fe80::1%25en0]", uri.Host())
	assert.Equal(t, "", uri.Port())
	assert.Equal(t, "user", uri.Username())

	built := NewURIFromComponents("http", "", "", "[::1]", "8080", "/p", "", "")
	assert.Equal(t, "http://[::1]:8080/p", built.String())
}

// A '%' that is not an escape is kept as written, as EMF's URI.createURI, which does not validate
// escapes: an id like "50%" in a fragment is a uri (audit F18). Other errors are kept.
func TestURI_ParseURILenientEscapes(t *testing.T) {
	for _, test := range []struct{ text, path, query, fragment string }{
		{"other.xml#50%", "other.xml", "", "50%"},
		{"dir/50%.xml", "dir/50%.xml", "", ""},
		{"file:///a/100%/b.xml?x=5%#a%2", "/a/100%/b.xml", "x=5%", "a%2"},
		{"other.xml#50%25", "other.xml", "", "50%25"},
	} {
		uri, err := ParseURI(test.text)
		require.NoError(t, err, test.text)
		assert.Equal(t, test.text, uri.String())
		assert.Equal(t, test.path, uri.Path(), test.text)
		assert.Equal(t, test.query, uri.Query(), test.text)
		assert.Equal(t, test.fragment, uri.Fragment(), test.text)
	}
	for _, text := range []string{"http://[bad/x.xml#a", "2http:///file.txt", "a\x7fb"} {
		_, err := ParseURI(text)
		assert.Error(t, err, text)
	}
}

// The uri of a UNC path has the server as host, the components of its text: it survives a reparse
// (audit D12).
func TestCreateFileURI_UNC(t *testing.T) {
	uri := CreateFileURI("//srv/share/my dir/f.xml")
	require.NotNil(t, uri)
	assert.Equal(t, "file://srv/share/my dir/f.xml", uri.String())
	assert.Equal(t, "srv", uri.Host())
	assert.Equal(t, "/share/my dir/f.xml", uri.Path())
	name, err := fileName(uri)
	require.NoError(t, err)
	assert.Equal(t, "//srv/share/my dir/f.xml", name)
	// the same components as the parsed text
	assert.Equal(t, "file://srv/share/other.xml", uri.Resolve(NewURI("../other.xml")).String())
}
