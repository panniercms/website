package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"

	"go.laravel.com/web"

	"panniercms.com/site/public"
)

var (
	versions sync.Map // file → content hash
	contents sync.Map // file → its bytes as served
)

// cssURL is a file a stylesheet names, such as url('../fonts/x.woff2').
var cssURL = regexp.MustCompile(`url\('\.\./([^')]+)'\)`)

// assetBytes returns a file of public/ as it is served: a stylesheet's
// fonts are named with their versions, as the layout preloads them, so
// the browser fetches each once and keeps it.
func assetBytes(name string) ([]byte, error) {
	if b, ok := contents.Load(name); ok {
		return b.([]byte), nil
	}
	data, err := fs.ReadFile(public.Files, name)
	if err != nil {
		return nil, err
	}
	if path.Ext(name) == ".css" {
		data = cssURL.ReplaceAllFunc(data, func(m []byte) []byte {
			file := string(cssURL.FindSubmatch(m)[1])
			return []byte("url('" + AssetURL(file) + "')")
		})
	}
	contents.Store(name, data)
	return data, nil
}

// version is a file of public/'s content hash, or "".
func version(name string) string {
	if v, ok := versions.Load(name); ok {
		return v.(string)
	}
	data, err := assetBytes(name)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	v := hex.EncodeToString(sum[:6])
	versions.Store(name, v)
	return v
}

// AssetURL is the address of a file of public/, with its version:
// /assets/css/site.css?v=1a2b3c4d5e6f.
func AssetURL(name string) string {
	name = strings.TrimPrefix(name, "/")
	if v := version(name); v != "" {
		return "/assets/" + name + "?v=" + v
	}
	return "/assets/" + name
}

// Asset serves a file of public/. With its current version in ?v=, the
// browser may keep it for a year: a deployment that changes the file
// changes its address. Without, or with an old version, it must ask
// again.
func Asset(r *web.Request) *web.Response {
	name := path.Clean("/" + r.PathValue("file"))[1:]
	data, err := assetBytes(name)
	if err != nil || name == "" {
		return web.Abort(http.StatusNotFound)
	}
	res := web.HTML("")
	res.Body = data
	res.Header.Set("Content-Type", assetType(name))
	if v := r.URL.Query().Get("v"); v != "" && v == version(name) {
		res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		res.Header.Set("Cache-Control", "no-cache")
	}
	if strings.HasSuffix(name, ".woff2") {
		res.Header.Set("Access-Control-Allow-Origin", "*")
	}
	SetHeaders(res.Header)
	return conditional(r, res, data)
}

func assetType(name string) string {
	switch path.Ext(name) {
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".woff2":
		return "font/woff2"
	case ".ico":
		return "image/x-icon"
	case ".svg":
		return "image/svg+xml"
	case ".txt":
		return "text/plain; charset=utf-8"
	case ".png":
		return "image/png"
	}
	return contentType(name)
}

// Favicon serves /favicon.ico, the icon as pictures of 16 to 192 pixels.
// Google shows it beside the site in its results: it reads no SVG there, and
// asks for an address that stays the same, so this one has no version.
func Favicon(r *web.Request) *web.Response {
	data, err := assetBytes("img/favicon.ico")
	if err != nil {
		return web.Fail(err)
	}
	res := web.HTML("")
	res.Body = data
	res.Header.Set("Content-Type", assetType("favicon.ico"))
	res.Header.Set("Cache-Control", "public, max-age=86400")
	SetHeaders(res.Header)
	return conditional(r, res, data)
}

// TouchIcon serves the icon to phones that ask for /apple-touch-icon.png
// without reading the page's link to it.
func TouchIcon(r *web.Request) *web.Response {
	return web.Redirect(AssetURL("img/apple-touch-icon.png")).WithStatus(http.StatusMovedPermanently)
}

// etagOf is a strong ETag of a body.
func etagOf(body []byte) string {
	sum := sha256.Sum256(body)
	return `"` + hex.EncodeToString(sum[:12]) + `"`
}
