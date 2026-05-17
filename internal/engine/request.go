package engine

import "time"

type Request struct {
	URL        string
	UseBrowser string
	Cache      bool
	MaxDepth   int
	SameDomain bool
	// MaxPages caps total pages fetched by a deep crawl. 0 uses the default.
	MaxPages int
	Headers  map[string]string
}

type Result struct {
	URL       string
	Markdown  string
	Meta      PageMeta
	Status    int
	FetchedAt time.Time
	FromCache bool
	Error     string `json:"error,omitempty"`
}

// RunURL is a URL queued in a tracked run together with its crawl depth.
type RunURL struct {
	URL   string
	Depth int
}

type PageMeta struct {
	Title       string
	Description string
	OG          map[string]string
	Lang        string
	Links       []string
}
