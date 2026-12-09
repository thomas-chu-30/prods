package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestRewriteHTML(t *testing.T) {
	for _, tc := range []struct{ name, script, css, entry, style string }{
		{"system", "system/system.js", "system/system.css", "src/system/main.tsx", "src/dev/system-style.ts"},
		{"admin", "admin/admin.js", "admin/style.css", "src/admin/main.tsx", "src/admin/style.css"},
		{"public", "public/public-islands.js", "public/public.css", "src/public/main.tsx", "src/public/style.css"},
		{"product", "public/public-islands.js", "", "src/public/main.tsx", "src/public/style.css"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			css := ""
			if tc.css != "" {
				css = `<link rel="stylesheet" href="/static/` + tc.css + `">`
			}
			input := `<html><head>` + css + `</head><body><div id="server-content">SSR</div><script type="module" src="/static/` + tc.script + `"></script></body></html>`
			body, changed := rewriteHTML([]byte(input))
			page := string(body)
			if !changed || strings.Contains(page, "/static/") {
				t.Fatalf("assets not replaced: %s", page)
			}
			for _, source := range []string{tc.entry, tc.style, "preamble.js", "@vite/client"} {
				if strings.Count(page, moduleTag(source)) != 1 {
					t.Errorf("expected exactly one module %s: %s", source, page)
				}
			}
			if strings.Index(page, moduleTag("preamble.js")) > strings.Index(page, moduleTag(tc.style)) || strings.Index(page, moduleTag("preamble.js")) > strings.Index(page, moduleTag(tc.entry)) {
				t.Error("refresh preamble must precede application and CSS modules")
			}
			if !strings.Contains(page, `<div id="server-content">SSR</div>`) {
				t.Error("server markup changed")
			}
			again, changed := rewriteHTML(body)
			if changed || !bytes.Equal(again, body) {
				t.Error("rewrite is not idempotent")
			}
		})
	}
	for _, input := range []string{
		`<html><head></head><body>No UI</body></html>`,
		`<html><head></head><body>/static/public/public-islands.js is text</body></html>`,
		`<html><head><script src="/other.js"></script></head></html>`,
	} {
		output, changed := rewriteHTML([]byte(input))
		if changed || string(output) != input {
			t.Fatalf("unrelated HTML rewritten: %s", output)
		}
	}
}

func testResponse(method, mediaType, body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{"Content-Type": {mediaType}},
		Body: io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
		Request: httptest.NewRequest(method, devOrigin+"/", nil),
	}
}

func TestRewriteResponseCSPAndHeaders(t *testing.T) {
	input := `<html><head></head><body><script type="module" src="/static/admin/admin.js"></script></body></html>`
	response := testResponse("GET", "text/html; charset=utf-8", input)
	policy := "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'"
	response.Header.Set("Content-Security-Policy", policy)
	for _, name := range []string{"ETag", "Last-Modified", "Accept-Ranges", "Expires"} {
		response.Header.Set(name, "stale")
	}
	response.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	if err := rewriteResponse(response); err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	wantPolicy := strings.Replace(policy, "connect-src 'self'", "connect-src 'self' ws://"+devAddress, 1)
	if response.Header.Get("Content-Security-Policy") != wantPolicy {
		t.Fatalf("unexpected CSP: %s", response.Header.Get("Content-Security-Policy"))
	}
	if response.Header.Get("Cache-Control") != "no-store" || response.ContentLength != int64(len(body)) || response.Header.Get("Content-Length") != strconv.Itoa(len(body)) {
		t.Fatal("incorrect cache or length headers")
	}
	for _, name := range []string{"ETag", "Last-Modified", "Accept-Ranges", "Content-Encoding", "Expires"} {
		if response.Header.Get(name) != "" {
			t.Errorf("stale %s retained", name)
		}
	}
}

func TestRewriteResponsePassthroughAndLimits(t *testing.T) {
	for _, tc := range []struct{ name, method, content string; status int }{
		{"json", "GET", "application/json", 200},
		{"head", "HEAD", "text/html", 200},
		{"range", "GET", "text/html", 206},
		{"unrelated HTML", "GET", "text/html", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := testResponse(tc.method, tc.content, "unchanged")
			response.StatusCode = tc.status
			response.Header.Set("Content-Security-Policy", "default-src 'none'")
			if err := rewriteResponse(response); err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(response.Body)
			if string(body) != "unchanged" || response.StatusCode != tc.status || response.Header.Get("Content-Security-Policy") != "default-src 'none'" || response.Header.Get("Cache-Control") != "no-store" {
				t.Fatal("passthrough contract changed")
			}
		})
	}
	compressed := testResponse("GET", "text/html", "compressed")
	compressed.Header.Set("Content-Encoding", "gzip")
	if rewriteResponse(compressed) == nil {
		t.Error("compressed HTML must fail closed")
	}
	oversized := testResponse("GET", "text/html", strings.Repeat("x", maxHTMLBytes+1))
	if rewriteResponse(oversized) == nil {
		t.Error("oversized HTML must fail closed")
	}
}

func gatewayRequest(method, path string) *http.Request {
	r := httptest.NewRequest(method, devOrigin+path, nil)
	r.RemoteAddr = "127.0.0.1:12345"
	return r
}

func TestGatewaySecurity(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("rejected request reached upstream")
	}))
	defer upstream.Close()
	target, _ := url.Parse(upstream.URL)
	handler := newHandler(target, target)
	for _, tc := range []struct{ name, host, remote, origin, site string }{
		{"DNS rebinding", "evil.example:8081", "127.0.0.1:1", "", ""},
		{"localhost alias", "localhost:8081", "127.0.0.1:1", "", ""},
		{"remote peer", devAddress, "192.0.2.1:1", "", ""},
		{"malformed peer", devAddress, "invalid", "", ""},
		{"foreign origin", devAddress, "127.0.0.1:1", "https://evil.example", ""},
		{"null origin", devAddress, "127.0.0.1:1", "null", ""},
		{"cross-site", devAddress, "127.0.0.1:1", "", "cross-site"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, path := range []string{"/admin/api", "/__dev/@vite/client", "/__dev/preamble.js"} {
				r := gatewayRequest("POST", path)
				r.Host, r.RemoteAddr = tc.host, tc.remote
				r.Header.Set("Origin", tc.origin)
				r.Header.Set("Sec-Fetch-Site", tc.site)
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				if w.Code != http.StatusForbidden || w.Header().Get("Cache-Control") != "no-store" {
					t.Fatalf("%s: got %d", path, w.Code)
				}
			}
		})
	}
}

func TestGatewayProxyPassthrough(t *testing.T) {
	for _, path := range []string{"/admin/api/example?q=one", "/__dev/src/admin/main.tsx?q=two"} {
		t.Run(path, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				if r.Host != devAddress || r.Header.Get("Origin") != devOrigin || r.Method != "POST" || r.URL.RequestURI() != path || string(body) != "payload" || r.Header.Get("Cookie") != "session=secret" || r.Header.Get("X-CSRF-Token") != "csrf" {
					t.Error("request authority, credentials, method, URL or body changed")
				}
				for _, name := range []string{"Forwarded", "X-Forwarded-Host", "X-Forwarded-Proto"} {
					if r.Header.Get(name) != "" {
						t.Errorf("spoofed %s forwarded", name)
					}
				}
				if strings.Contains(r.Header.Get("X-Forwarded-For"), "203.0.113.99") {
					t.Error("spoofed client IP forwarded")
				}
				if !strings.HasPrefix(path, devPrefix) && (r.Header.Get("Accept-Encoding") != "" || r.Header.Get("If-None-Match") != "" || r.Header.Get("If-Modified-Since") != "") {
					t.Error("conditional/compression headers reached app")
				}
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				w.Header().Set("Expires", "future")
				w.Header().Set("Set-Cookie", "session=updated; HttpOnly; SameSite=Lax")
				w.Header().Set("Location", "/login")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, `{"error":"login required"}`)
			}))
			defer upstream.Close()
			target, _ := url.Parse(upstream.URL)
			// A wrong routing decision reaches a different, visibly failing server.
			wrong := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("wrong upstream selected")
				w.WriteHeader(500)
			}))
			defer wrong.Close()
			other, _ := url.Parse(wrong.URL)
			backend, assets := target, other
			if strings.HasPrefix(path, devPrefix) {
				backend, assets = other, target
			}
			r := gatewayRequest("POST", path)
			r.Body = io.NopCloser(strings.NewReader("payload"))
			r.ContentLength = int64(len("payload"))
			for name, value := range map[string]string{"Origin": devOrigin, "Cookie": "session=secret", "X-CSRF-Token": "csrf", "Forwarded": "for=203.0.113.99", "X-Forwarded-For": "203.0.113.99", "X-Forwarded-Host": "evil.example", "X-Forwarded-Proto": "https", "Accept-Encoding": "gzip", "If-None-Match": "old", "If-Modified-Since": "old"} {
				r.Header.Set(name, value)
			}
			w := httptest.NewRecorder()
			newHandler(backend, assets).ServeHTTP(w, r)
			if w.Code != http.StatusUnauthorized || w.Body.String() != `{"error":"login required"}` || w.Header().Get("Location") != "/login" || w.Header().Get("Set-Cookie") != "session=updated; HttpOnly; SameSite=Lax" || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Expires") != "" {
				t.Fatalf("upstream response changed or cache policy leaked: %d %v %s", w.Code, w.Header(), w.Body.String())
			}
		})
	}
}

func TestRefreshPreamble(t *testing.T) {
	target, _ := url.Parse("http://127.0.0.1:1")
	for _, tc := range []struct{ method string; status int }{{"GET", 200}, {"HEAD", 200}, {"POST", 405}} {
		w := httptest.NewRecorder()
		newHandler(target, target).ServeHTTP(w, gatewayRequest(tc.method, "/__dev/preamble.js"))
		if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %v", tc.method, w.Code, w.Header())
		}
		if tc.method == "GET" {
			if w.Body.String() != refreshPreamble || w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Body.String(), `from "/__dev/@react-refresh"`) {
				t.Fatal("incorrect external refresh preamble")
			}
		} else if w.Body.Len() != 0 {
			t.Error("HEAD/unsupported method returned a preamble body")
		}
	}
}
