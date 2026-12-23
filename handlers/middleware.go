package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"
)

// Middleware adds the site's two middlewares to Laravel Go's web group:
// outermost, visitors get no cookies and pages get ETags; innermost, every
// page gets its security headers, before Pannier's edit bar reads the
// policy's nonce.
//
// In production the site runs in a container behind a TLS proxy on a private
// network. Trusting that proxy's X-Forwarded-* headers is what makes the
// site's own addresses https, its cookies Secure and the address in the
// activity log the visitor's rather than the proxy's.
func Middleware(m *laravel.Middleware, cfg *config.Config) {
	if cfg.App.Env == "production" {
		m.Proxies = []string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1", "fc00::/7"}
	}
	m.Web.Prepend(visitorPages{})
	m.Web.Append(pageHeaders{})
	m.Global.Append(mediaCache{})
	m.Global.Append(compress{})
}

// mediaCache lets browsers keep the media library's files for a day.
// Pannier serves them with Last-Modified only; a file is stored under a
// new name when it is uploaded, so its address does not change content.
// Variants keep Pannier's own year-long header.
type mediaCache struct{}

func (mediaCache) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || !strings.HasPrefix(r.URL.Path, "/storage/media/") || res.Status > 299 {
		return res
	}
	if res.Header == nil {
		res.Header = http.Header{}
	}
	if res.Header.Get("Cache-Control") == "" {
		res.Header.Set("Cache-Control", "public, max-age=86400")
	}
	return res
}

// private reports whether a path is the admin's or Pannier's own, which
// keep their sessions, cookies and headers.
func private(path string) bool {
	for _, p := range []string{"/admin", "/pannier/", "/forms/", "/api/", "/broadcasting/"} {
		if path == strings.TrimSuffix(p, "/") || strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// visitorPages keeps visitors free of cookies. Laravel Go's web group
// starts a session and sets the session and XSRF-TOKEN cookies on every
// response; the site's pages need neither for someone who is not signed
// in. So a GET of a page from a browser that sent no cookie at all gets
// none back: the session it was given is never kept. Someone signed in to
// the admin sends their session cookie, and keeps everything as it was
// (the edit bar, preview).
//
// A visitor's page also gets an ETag from its body and
// Cache-Control: no-cache, so a browser or CDN asks again each time and
// gets a 304 while the page is unchanged, and the new page as soon as a
// deployment or an edit changes it.
type visitorPages struct{}

func (visitorPages) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if r.Method != http.MethodGet && r.Method != http.MethodHead || private(r.URL.Path) || len(r.Cookies()) > 0 {
		return res
	}
	if res == nil {
		return res
	}
	// Drop every cookie the response would set: an empty cookie is not
	// written (Response.Cookies may be changed in place).
	for i := range res.Cookies() {
		res.Cookies()[i] = &http.Cookie{}
	}
	if res.Header == nil {
		res.Header = http.Header{}
	}
	status := res.Status
	if status == 0 {
		status = http.StatusOK
	}
	if status != http.StatusOK || !strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") || len(res.Body) == 0 {
		if res.Header.Get("Cache-Control") == "" && strings.HasPrefix(res.Header.Get("Content-Type"), "text/html") {
			res.Header.Set("Cache-Control", "no-cache")
		}
		return res
	}
	if res.Header.Get("Cache-Control") == "" {
		res.Header.Set("Cache-Control", "no-cache")
	}
	sum := sha256.Sum256(res.Body)
	etag := `"` + hex.EncodeToString(sum[:12]) + `"`
	res.Header.Set("ETag", etag)
	if match := r.Header.Get("If-None-Match"); match != "" && etagMatches(match, etag) {
		res.Status = http.StatusNotModified
		res.Body = nil
		res.Header.Del("Content-Type")
	}
	return res
}

func etagMatches(header, etag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t), "W/"))
		t = strings.Replace(t, `-gzip"`, `"`, 1)
		if t == etag || t == "*" {
			return true
		}
	}
	return false
}

// Policy is the site's Content-Security-Policy: its own files only, no
// inline script or style. The nonce is for what Pannier adds to the page
// of a signed-in editor (the edit bar, the preview helper), which carries
// it; the site's own pages use none.
const Policy = "default-src 'self'; script-src 'self' 'nonce-%s'; style-src 'self' 'nonce-%s'; img-src 'self' data:; font-src 'self'; " +
	"connect-src 'self'; frame-src 'self'; frame-ancestors 'self'; form-action 'self'; base-uri 'none'; object-src 'none'"

// pageHeaders sets the security headers of the site's pages. The admin
// and Pannier's routes keep their own.
type pageHeaders struct{}

func (pageHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || private(r.URL.Path) {
		return res
	}
	if res.Header == nil {
		res.Header = http.Header{}
	}
	SetHeaders(res.Header)
	return res
}

// SetHeaders sets the headers every page and file of the site has.
func SetHeaders(h http.Header) {
	if h.Get("Content-Security-Policy") == "" {
		nonce := make([]byte, 16)
		_, _ = rand.Read(nonce)
		n := base64.RawURLEncoding.EncodeToString(nonce)
		h.Set("Content-Security-Policy", strings.ReplaceAll(Policy, "%s", n))
	}
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), interest-cohort=()")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
}
