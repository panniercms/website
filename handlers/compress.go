package handlers

import (
	"bytes"
	"compress/gzip"
	"strings"
	"sync"

	"go.laravel.com/web"
)

// compress gzips the site's text answers (pages, styles, the script,
// JSON, XML) for browsers that take it: Laravel Go sends bodies as they
// are. A page of the guides goes from 127 KB to about 30. Files
// streamed from disk, such as the media library's, are left alone.
type compress struct{}

var gzips = sync.Pool{New: func() any { w, _ := gzip.NewWriterLevel(nil, gzip.DefaultCompression); return w }}

func (compress) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || len(res.Body) < 1024 || res.Header == nil || res.Header.Get("Content-Encoding") != "" ||
		!strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || !compressible(res.Header.Get("Content-Type")) {
		if res != nil && res.Header != nil && compressible(res.Header.Get("Content-Type")) {
			res.Header.Add("Vary", "Accept-Encoding")
		}
		return res
	}
	var buf bytes.Buffer
	w := gzips.Get().(*gzip.Writer)
	w.Reset(&buf)
	if _, err := w.Write(res.Body); err != nil || w.Close() != nil {
		gzips.Put(w)
		return res
	}
	gzips.Put(w)
	res.Body = buf.Bytes()
	res.Header.Set("Content-Encoding", "gzip")
	res.Header.Add("Vary", "Accept-Encoding")
	res.Header.Del("Content-Length")
	// The compressed body is another representation: its ETag says so,
	// and etagMatches reads it back.
	if etag := res.Header.Get("ETag"); strings.HasSuffix(etag, `"`) && !strings.HasPrefix(etag, "W/") {
		res.Header.Set("ETag", strings.TrimSuffix(etag, `"`)+`-gzip"`)
	}
	return res
}

func compressible(contentType string) bool {
	for _, t := range []string{"text/", "application/json", "application/xml", "image/svg+xml", "application/javascript"} {
		if strings.HasPrefix(contentType, t) {
			return true
		}
	}
	return false
}
