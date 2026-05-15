package server_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/picocrawl/picocrawl/internal/server"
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
