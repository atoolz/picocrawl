package parser

import (
	"bytes"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/andreahlert/picocrawl/internal/engine"
)

// extractMeta parses HTML to extract title, lang, description, og:* properties,
// and absolute links resolved against base.
func extractMeta(html []byte, base *url.URL) (engine.PageMeta, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(html))
	if err != nil {
		return engine.PageMeta{}, err
	}

	m := engine.PageMeta{OG: map[string]string{}}

	m.Title = strings.TrimSpace(doc.Find("title").First().Text())
	m.Lang = strings.TrimSpace(doc.Find("html").AttrOr("lang", ""))

	doc.Find("meta").Each(func(_ int, s *goquery.Selection) {
		if name, ok := s.Attr("name"); ok && strings.EqualFold(name, "description") {
			m.Description = s.AttrOr("content", "")
		}
		if prop, ok := s.Attr("property"); ok && strings.HasPrefix(prop, "og:") {
			m.OG[strings.TrimPrefix(prop, "og:")] = s.AttrOr("content", "")
		}
	})

	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href := s.AttrOr("href", "")
		if href == "" || strings.HasPrefix(href, "#") {
			return
		}
		if abs, err := base.Parse(href); err == nil {
			m.Links = append(m.Links, abs.String())
		}
	})

	return m, nil
}
