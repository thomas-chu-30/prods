// Command prods-dev is an opt-in, loopback-only UI development gateway.
// It is not imported by or included in the production prods binary.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

const (
	devAddress = "127.0.0.1:8081"
	devOrigin = "http://" + devAddress
	devPrefix = "/__dev/"
	maxHTMLBytes = 16 << 20
)

const refreshPreamble = `import RefreshRuntime from "/__dev/@react-refresh";
RefreshRuntime.injectIntoGlobalHook(window);
window.$RefreshReg$ = () => {};
window.$RefreshSig$ = () => (type) => type;
window.__vite_plugin_react_preamble_installed__ = true;
`

func main() {
	backend := &url.URL{Scheme: "http", Host: "127.0.0.1:8080"}
	assets := &url.URL{Scheme: "http", Host: "127.0.0.1:5173"}
	server := &http.Server{
		Addr: devAddress, Handler: newHandler(backend, assets),
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
	}
	log.Printf("Development UI: %s (Go :8080, Vite :5173); never expose this gateway", devOrigin)
	log.Fatal(server.ListenAndServe())
}

func newHandler(backend, assets *url.URL) http.Handler {
	appProxy := httputil.NewSingleHostReverseProxy(backend)
	// Merely deleting Accept-Encoding lets the default Transport add gzip
	// again. Clone it so HTML is requested uncompressed without global changes.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableCompression = true
	appProxy.Transport = transport
	appDirector := appProxy.Director
	appProxy.Director = func(r *http.Request) {
		appDirector(r)
		// Keep Host and Origin unchanged so Go retains its session, CSRF,
		// authorization and publication checks. Fetch full, uncompressed HTML.
		r.Header.Del("Accept-Encoding")
		r.Header.Del("If-None-Match")
		r.Header.Del("If-Modified-Since")
	}
	appProxy.ModifyResponse = rewriteResponse
	assetProxy := httputil.NewSingleHostReverseProxy(assets)
	// ReverseProxy also forwards WebSocket upgrades. Keep Vite's base intact.
	assetProxy.ModifyResponse = func(response *http.Response) error {
		setNoStore(response.Header)
		return nil
	}
	for _, proxy := range []*httputil.ReverseProxy{appProxy, assetProxy} {
		proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
			// Installer URLs can carry claim tokens; never log request URLs.
			http.Error(w, "development upstream unavailable; check Go and Vite terminals", http.StatusBadGateway)
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setNoStore(w.Header())
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if err != nil || ip == nil || !ip.IsLoopback() || r.Host != devAddress {
			http.Error(w, "development gateway accepts only its literal loopback origin", http.StatusForbidden)
			return
		}
		if origin := r.Header.Get("Origin"); (origin != "" && origin != devOrigin) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "cross-origin development request rejected", http.StatusForbidden)
			return
		}
		for _, name := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto"} {
			r.Header.Del(name)
		}
		if r.URL.Path == devPrefix+"preamble.js" {
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			if r.Method != http.MethodHead {
				_, _ = io.WriteString(w, refreshPreamble)
			}
			return
		}
		if strings.HasPrefix(r.URL.Path, devPrefix) {
			assetProxy.ServeHTTP(w, r)
			return
		}
		appProxy.ServeHTTP(w, r)
	})
}

func setNoStore(header http.Header) {
	// Apply to upstream responses too: ReverseProxy copies their headers over
	// the handler's headers, including immutable cache policies from Go/Vite.
	header.Set("Cache-Control", "no-store")
	header.Del("Expires")
}

func rewriteResponse(response *http.Response) error {
	setNoStore(response.Header)
	mediaType, _, _ := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if mediaType != "text/html" || response.Request.Method == http.MethodHead || response.StatusCode == http.StatusPartialContent {
		return nil
	}
	if encoding := response.Header.Get("Content-Encoding"); encoding != "" && encoding != "identity" {
		return errors.New("development HTML must not be compressed")
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxHTMLBytes+1))
	_ = response.Body.Close()
	if err != nil {
		return err
	}
	if len(body) > maxHTMLBytes {
		return fmt.Errorf("development HTML exceeds %d bytes", maxHTMLBytes)
	}
	body, changed := rewriteHTML(body)
	response.Body = io.NopCloser(bytes.NewReader(body))
	response.ContentLength = int64(len(body))
	response.Header.Set("Content-Length", fmt.Sprint(len(body)))
	if !changed {
		return nil
	}
	for _, name := range []string{"ETag", "Last-Modified", "Accept-Ranges", "Content-Encoding"} {
		response.Header.Del(name)
	}
	// External same-origin scripts need no unsafe-inline/unsafe-eval exception.
	policy := response.Header.Get("Content-Security-Policy")
	if policy != "" {
		policy = strings.ReplaceAll(policy, "connect-src 'self'", "connect-src 'self' ws://"+devAddress)
		response.Header.Set("Content-Security-Policy", policy)
	}
	return nil
}

func moduleTag(path string) string {
	return `<script type="module" src="` + devPrefix + path + `"></script>`
}

func rewriteHTML(body []byte) ([]byte, bool) {
	original := string(body)
	page := original
	publicScript := strings.Contains(page, `<script type="module" src="/static/public/public-islands.js"></script>`)
	publicCSS := strings.Contains(page, `<link rel="stylesheet" href="/static/public/public.css">`)
	for _, asset := range []struct{ built, source string }{
		{"system/system.js", "src/system/main.tsx"},
		{"admin/admin.js", "src/admin/main.tsx"},
		{"public/public-islands.js", "src/public/main.tsx"},
	} {
		page = strings.ReplaceAll(page, `<script type="module" src="/static/`+asset.built+`"></script>`, moduleTag(asset.source))
	}
	// Vite CSS modules register HMR; public CSS is otherwise copied, not imported.
	for _, asset := range []struct{ built, source string }{
		{"system/system.css", "src/dev/system-style.ts"},
		{"admin/style.css", "src/admin/style.css"},
		{"public/public.css", "src/public/style.css"},
	} {
		page = strings.ReplaceAll(page, `<link rel="stylesheet" href="/static/`+asset.built+`">`, moduleTag(asset.source))
	}
	// Published Product HTML has an island script but no public.css link.
	if publicScript && !publicCSS {
		page = strings.Replace(page, "</head>", moduleTag("src/public/style.css")+"</head>", 1)
	}
	if page == original {
		return body, false
	}
	page = strings.Replace(page, "<head>", "<head>"+moduleTag("preamble.js")+moduleTag("@vite/client"), 1)
	return []byte(page), true
}
