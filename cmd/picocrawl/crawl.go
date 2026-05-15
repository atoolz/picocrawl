package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/picocrawl/picocrawl/internal/engine"
	"github.com/picocrawl/picocrawl/internal/fetcher"
	"github.com/picocrawl/picocrawl/internal/markdown"
	"github.com/picocrawl/picocrawl/internal/parser"
	"github.com/picocrawl/picocrawl/internal/storage"
)

func newCrawlCmd() *cobra.Command {
	var (
		cache     bool
		timeout   time.Duration
		userAgent string
	)
	cmd := &cobra.Command{
		Use:   "crawl <url>",
		Short: "Fetch a URL and print LLM-ready Markdown",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			dbPath := filepath.Join(home, ".picocrawl", "picocrawl.db")
			_ = os.MkdirAll(filepath.Dir(dbPath), 0o755)
			st, err := storage.Open(dbPath)
			if err != nil {
				return err
			}
			defer st.Close()
			e := engine.New(engine.Deps{
				HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{UserAgent: userAgent, Timeout: timeout}),
				Parser:   parser.New(),
				Markdown: markdown.New(),
				Storage:  st,
			})
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout+5*time.Second)
			defer cancel()
			res, err := e.Run(ctx, engine.Request{URL: args[0], Cache: cache})
			if err != nil {
				return err
			}
			fmt.Fprint(cmd.OutOrStdout(), res.Markdown)
			return nil
		},
	}
	cmd.Flags().BoolVar(&cache, "cache", true, "use SQLite cache")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "per-request timeout")
	cmd.Flags().StringVar(&userAgent, "user-agent", "picocrawl/0.x", "User-Agent header")
	return cmd
}
