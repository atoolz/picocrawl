package fetcher

import (
	"context"
	"os"
	"testing"
)

func TestCDPFetcher_Live(t *testing.T) {
	cdp := os.Getenv("CHROME_DEVTOOLS_URL")
	if cdp == "" {
		t.Skip("CHROME_DEVTOOLS_URL not set")
	}
	f, err := NewCDP(CDPOptions{Endpoint: cdp})
	if err != nil {
		t.Fatal(err)
	}
	page, err := f.Fetch(context.Background(), "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}
	if page.Status != 200 || len(page.Body) == 0 {
		t.Fatalf("page=%+v", page)
	}
}
