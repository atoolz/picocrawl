//go:build e2e

// Package fetcher e2e tests exercise the CDP fetcher against a real headless
// Chrome instance. They are excluded from the normal `go test ./...` suite and
// run only with `go test -tags e2e ./internal/fetcher/...`.
package fetcher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
)

const cdpEndpoint = "http://localhost:9222"

// jsPage serves an HTML document whose visible content is injected by
// JavaScript. A plain HTTP fetch sees an empty <div id="app">; only a browser
// executing JS produces the "JS RENDERED" text.
const jsPage = `<html><body>` +
	`<div id="app"></div>` +
	`<script>document.getElementById('app').innerHTML=` +
	`'<h1>JS RENDERED</h1><p>dynamic content</p>'</script>` +
	`</body></html>`

// startChrome launches headless Chrome with remote debugging and waits for the
// DevTools endpoint to respond. It registers a cleanup that kills the process.
// If a chrome binary is not found it skips the test.
func startChrome(t *testing.T) {
	t.Helper()

	// If something is already listening on :9222, reuse it.
	if cdpReachable() {
		t.Log("reusing existing Chrome on :9222")
		return
	}

	bin := ""
	for _, c := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"} {
		if p, err := exec.LookPath(c); err == nil {
			bin = p
			break
		}
	}
	if bin == "" {
		t.Skip("no chrome/chromium binary found")
	}

	cmd := exec.Command(bin,
		"--headless=new",
		"--disable-gpu",
		"--no-sandbox",
		"--remote-debugging-port=9222",
		"--user-data-dir="+t.TempDir(),
	)
	// Own process group so cleanup can kill Chrome's renderer/zygote children
	// too; otherwise they keep writing the user-data-dir and race t.TempDir
	// removal.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start chrome: %v", err)
	}
	t.Cleanup(func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_, _ = cmd.Process.Wait()
		// Give the kernel a moment to reap children and release the
		// user-data-dir before t.TempDir's RemoveAll runs.
		time.Sleep(200 * time.Millisecond)
	})

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if cdpReachable() {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	t.Fatal("chrome did not expose :9222 within 15s")
}

func cdpReachable() bool {
	cli := &http.Client{Timeout: 1 * time.Second}
	resp, err := cli.Get(cdpEndpoint + "/json/version")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// TestCDPFetcher_E2E proves the CDP fetcher renders JavaScript: it fetches a
// page whose real content is injected by JS and asserts that content survives.
func TestCDPFetcher_E2E(t *testing.T) {
	startChrome(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(jsPage))
	}))
	defer srv.Close()

	f, err := NewCDP(CDPOptions{Endpoint: cdpEndpoint, Timeout: 25 * time.Second, AllowPrivateHosts: true})
	if err != nil {
		t.Fatalf("NewCDP: %v", err)
	}

	page, err := f.Fetch(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if page.Status != 200 {
		t.Fatalf("status = %d, want 200", page.Status)
	}
	body := string(page.Body)
	if !strings.Contains(body, "JS RENDERED") {
		t.Fatalf("rendered content missing; browser did not execute JS.\nbody = %s", body)
	}
	if !strings.Contains(body, "dynamic content") {
		t.Fatalf("partial render; body = %s", body)
	}
}

// TestCDPFetcher_EngineE2E exercises the same path as `crawl --browser`: the
// CDP fetcher is wired into engine.Deps and selected via Request.UseBrowser.
// It confirms JS-rendered content survives all the way into Result.Markdown.
func TestCDPFetcher_EngineE2E(t *testing.T) {
	startChrome(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(jsPage))
	}))
	defer srv.Close()

	cdp, err := NewCDP(CDPOptions{Endpoint: cdpEndpoint, Timeout: 25 * time.Second, AllowPrivateHosts: true})
	if err != nil {
		t.Fatalf("NewCDP: %v", err)
	}

	eng := engine.New(engine.Deps{
		HTTP:     NewHTTP(HTTPOptions{}),
		CDP:      cdp,
		Parser:   parser.New(),
		Markdown: markdown.New(),
	})

	res, err := eng.Run(context.Background(), engine.Request{
		URL:        srv.URL,
		UseBrowser: "chrome",
	})
	if err != nil {
		t.Fatalf("engine.Run: %v", err)
	}
	if !strings.Contains(res.Markdown, "JS RENDERED") {
		t.Fatalf("JS-rendered content lost before Result.Markdown.\nmarkdown = %s", res.Markdown)
	}
	if !strings.Contains(res.Markdown, "dynamic content") {
		t.Fatalf("partial markdown; got = %s", res.Markdown)
	}
}

// TestCDPFetcher_E2E_BlocksPrivate proves the CDP SSRF guard refuses a
// loopback target when AllowPrivateHosts is left false (the network-surface
// default). The guard screens the URL before any browser navigation.
func TestCDPFetcher_E2E_BlocksPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	f, err := NewCDP(CDPOptions{Endpoint: cdpEndpoint, Timeout: 25 * time.Second})
	if err != nil {
		t.Fatalf("NewCDP: %v", err)
	}
	_, err = f.Fetch(context.Background(), srv.URL, nil)
	if err == nil {
		t.Fatal("expected CDP SSRF guard to block loopback target")
	}
	if !strings.Contains(err.Error(), "blocked non-public address") {
		t.Fatalf("want blocked-address error, got: %v", err)
	}
}

// TestCDPFetcher_E2E_InterceptorRenders proves that with the SSRF guard active
// (AllowPrivateHosts false), the Fetch-domain request interceptor still lets a
// public page render. This guards against the interceptor breaking navigation
// by failing to continue legitimate requests.
func TestCDPFetcher_E2E_InterceptorRenders(t *testing.T) {
	startChrome(t)

	f, err := NewCDP(CDPOptions{Endpoint: cdpEndpoint, Timeout: 25 * time.Second})
	if err != nil {
		t.Fatalf("NewCDP: %v", err)
	}
	page, err := f.Fetch(context.Background(), "https://example.com", nil)
	if err != nil {
		t.Fatalf("Fetch through interceptor: %v", err)
	}
	if page.Status != 200 {
		t.Fatalf("status = %d, want 200", page.Status)
	}
	if !strings.Contains(string(page.Body), "Example Domain") {
		t.Fatalf("page did not render through interceptor; body = %s", page.Body)
	}
}
