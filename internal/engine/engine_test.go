package engine

import (
	"testing"
	"time"
)

func TestRequestDefaults(t *testing.T) {
	r := Request{URL: "https://example.com"}
	if r.URL == "" {
		t.Fatal("url required")
	}
}

func TestResultZero(t *testing.T) {
	res := Result{URL: "u", FetchedAt: time.Now()}
	if res.URL != "u" {
		t.Fatal("url not set")
	}
}
