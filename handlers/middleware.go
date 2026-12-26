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
// outermost, visitors' pages get ETags; innermost, every page gets its
// security headers, before Pannier's edit bar reads the policy's nonce.
//
// In production the site runs in a container behind a TLS proxy on a private
// network. Trusting that proxy's X-Forwarded-* headers is what makes the
// site's own addresses https, its cookies Secure and the address in the
// activity log the visitor's rather than the proxy's.
func Middleware(m *laravel.Middleware, cfg *config.Config) {
	if cfg.App.Env == "production" {
		m.TrustedProxies = []string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1", "fc00::/7"}
	}
	m.Web.Prepend(checkedPages{})
	m.Web.Append(pageHeaders{})
	m.Global.Append(compress{})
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

// checkedPages gives a visitor's page an ETag from its body and
// Cache-Control: no-cache, so a browser or CDN asks again each time and
// gets a 304 while the page is unchanged, and the new page as soon as a
// deployment or an edit changes it. Someone signed in sends a cookie, and
// gets pages as they are, with the edit bar. Visitors have none: Pannier
// gives no cookie to a page that needs no session.
type checkedPages struct{}

func (checkedPages) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if r.Method != http.MethodGet && r.Method != http.MethodHead || private(r.URL.Path) || len(r.Cookies()) > 0 {
		return res
	}
	if res == nil {
		return res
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
