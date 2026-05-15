package parser

import (
	"os"
	"strings"
	"testing"
)

func TestParse_Meta(t *testing.T) {
	html, err := os.ReadFile("../../testdata/blog-post.html")
	if err != nil {
		t.Fatal(err)
	}
	p := New()
	res, err := p.Parse(html, "https://example.com/post")
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta.Title != "Hello World" {
		t.Fatalf("title=%q", res.Meta.Title)
	}
	if res.Meta.OG["title"] != "Hello OG" {
		t.Fatalf("og:title=%q", res.Meta.OG["title"])
	}
	if res.Meta.Lang != "en" {
		t.Fatalf("lang=%q", res.Meta.Lang)
	}
	if len(res.Meta.Links) == 0 || !strings.HasPrefix(res.Meta.Links[0], "https://example.com/next") {
		t.Fatalf("links=%v", res.Meta.Links)
	}
}

func TestParse_DropsChrome(t *testing.T) {
	html, _ := os.ReadFile("../../testdata/blog-post.html")
	res, _ := New().Parse(html, "https://example.com")
	body := string(res.Cleaned)
	if strings.Contains(body, "nav junk") || strings.Contains(body, "footer") {
		t.Fatalf("expected chrome dropped, body=%s", body)
	}
}
