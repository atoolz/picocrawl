package parser

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/andreahlert/picocrawl/internal/engine"
	readability "github.com/go-shiori/go-readability"
)

// Parser extracts readable content and metadata from raw HTML.
type Parser struct{}

// New returns a new Parser.
func New() *Parser { return &Parser{} }

// Parse takes raw HTML bytes and the page's base URL, runs readability on the
// body, and extracts PageMeta (title, description, og:*, lang, absolute links).
func (p *Parser) Parse(html []byte, baseURL string) (engine.ParsedPage, error) {
	pageURL, err := url.Parse(baseURL)
	if err != nil {
		return engine.ParsedPage{}, err
	}

	article, err := readability.FromReader(bytes.NewReader(html), pageURL)
	if err != nil {
		return engine.ParsedPage{}, err
	}

	meta, err := extractMeta(html, pageURL)
	if err != nil {
		return engine.ParsedPage{}, err
	}

	if meta.Title == "" {
		meta.Title = strings.TrimSpace(article.Title)
	}

	cleaned := []byte(article.Content)
	if len(cleaned) == 0 {
		// fallback: full body text via goquery
		doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
		if err == nil {
			cleaned = []byte(doc.Find("body").Text())
		}
	}

	return engine.ParsedPage{Cleaned: cleaned, Meta: meta}, nil
}
