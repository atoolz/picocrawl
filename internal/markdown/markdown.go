package markdown

import (
	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"
)

// Converter converts cleaned HTML (readability output) to Markdown.
type Converter struct{}

// New returns a new Converter.
func New() *Converter { return &Converter{} }

// Convert takes cleaned HTML bytes and returns a Markdown string.
func (c *Converter) Convert(cleaned []byte) (string, error) {
	md, err := htmltomd.ConvertString(string(cleaned))
	if err != nil {
		return "", err
	}
	return md, nil
}
