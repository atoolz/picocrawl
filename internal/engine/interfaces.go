package engine

import "context"

type Fetcher interface {
	Fetch(ctx context.Context, url string, headers map[string]string) (FetchedPage, error)
}

type FetchedPage struct {
	URL         string
	Status      int
	ContentType string
	Body        []byte
}

type Parser interface {
	Parse(html []byte, baseURL string) (ParsedPage, error)
}

type ParsedPage struct {
	Cleaned []byte
	Meta    PageMeta
}

type MarkdownConverter interface {
	Convert(cleaned []byte) (string, error)
}

type Storage interface {
	GetPage(ctx context.Context, url string) (*Result, error)
	SavePage(ctx context.Context, r *Result, html []byte) error
	AddRunURLs(ctx context.Context, runID string, urls []string, depth int) error
	UpdateRunURL(ctx context.Context, runID, url, status, errMsg string) error
	PendingRunURLs(ctx context.Context, runID string) ([]RunURL, error)
	CreateRun(ctx context.Context, configJSON string) (string, error)
	FinishRun(ctx context.Context, runID, status string) error
	ListRuns(ctx context.Context) ([]RunInfo, error)
	GetRun(ctx context.Context, runID string) (*RunInfo, error)
	RunConfigJSON(ctx context.Context, runID string) (string, error)
	RunURLsByStatus(ctx context.Context, runID, status string) ([]string, error)
}
