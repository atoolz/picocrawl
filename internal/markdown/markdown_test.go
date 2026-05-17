package markdown

import (
	"os"
	"strings"
	"testing"

	"github.com/andreahlert/picocrawl/internal/parser"
)

func TestConvert_Golden(t *testing.T) {
	html, _ := os.ReadFile("../../testdata/blog-post.html")
	parsed, err := parser.New().Parse(html, "https://example.com/post")
	if err != nil {
		t.Fatal(err)
	}
	md, err := New().Convert(parsed.Cleaned)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile("../../testdata/blog-post.golden.md")
	if strings.TrimSpace(md) != strings.TrimSpace(string(want)) {
		t.Fatalf("\ngot:\n%s\n\nwant:\n%s", md, want)
	}
}
