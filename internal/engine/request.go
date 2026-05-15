package engine

import "time"

type Request struct {
	URL        string
	UseBrowser string
	Cache      bool
	MaxDepth   int
	SameDomain bool
	Headers    map[string]string
}

type Result struct {
	URL       string
	Markdown  string
	Meta      PageMeta
	Status    int
	FetchedAt time.Time
	FromCache bool
}

type PageMeta struct {
	Title       string
	Description string
	OG          map[string]string
	Lang        string
	Links       []string
}
