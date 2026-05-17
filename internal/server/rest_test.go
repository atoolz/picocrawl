package server_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/andreahlert/picocrawl/internal/server"
)

func TestHealthz(t *testing.T) {
	r := server.NewREST(nil, server.RESTOptions{})
	ts := httptest.NewServer(r)
	defer ts.Close()
	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestAuth_RejectsMissingToken(t *testing.T) {
	r := server.NewREST(nil, server.RESTOptions{AuthToken: "secret"})
	ts := httptest.NewServer(r)
	defer ts.Close()
	resp, _ := http.Post(ts.URL+"/v1/crawl", "application/json", nil)
	if resp.StatusCode != 401 {
		t.Fatalf("status=%d", resp.StatusCode)
	}
}

func TestCrawl_OK(t *testing.T) {
	e := newTestEngine(t)
	r := server.NewREST(e, server.RESTOptions{})
	ts := httptest.NewServer(r)
	defer ts.Close()
	body := `{"url":"https://example.test"}`
	resp, err := http.Post(ts.URL+"/v1/crawl", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, b)
	}
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out["markdown"] == "" {
		t.Fatalf("no markdown: %+v", out)
	}
}
