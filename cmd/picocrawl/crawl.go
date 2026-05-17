package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
		cache       bool
		timeout     time.Duration
		userAgent   string
		fromFile    string
		outDir      string
		concurrency int
		browserName  string
		depth        int
		sameDomain   bool
		maxPages     int
		allowPrivate bool
	)
	cmd := &cobra.Command{
		Use:   "crawl [url]",
		Short: "Fetch a URL and print LLM-ready Markdown",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			dbPath := filepath.Join(home, ".picocrawl", "picocrawl.db")
			_ = os.MkdirAll(filepath.Dir(dbPath), 0o755)
			st, err := storage.Open(dbPath)
			if err != nil {
				return err
			}
			defer st.Close()
			cfg := loadConfigOrEmpty()
			hopts := httpOptions(cfg, allowPrivate)
			if cmd.Flags().Changed("user-agent") {
				hopts.UserAgent = userAgent
			}
			if cmd.Flags().Changed("timeout") {
				hopts.Timeout = timeout
			}
			deps := engine.Deps{
				HTTP:     fetcher.NewHTTP(hopts),
				Parser:   parser.New(),
				Markdown: markdown.New(),
				Storage:  st,
			}
			if browserName != "" {
				var endpoint string
				for _, b := range cfg.Browsers {
					if b.Name == browserName {
						endpoint = b.CDP
						break
					}
				}
				if endpoint == "" {
					return fmt.Errorf("browser %q not in config", browserName)
				}
				cdp, err := fetcher.NewCDP(fetcher.CDPOptions{Endpoint: endpoint, Timeout: timeout})
				if err != nil {
					return err
				}
				deps.CDP = cdp
			}
			e := engine.New(deps)
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout+5*time.Second)
			defer cancel()

			var urls []string
			if fromFile == "" && len(args) == 1 {
				urls = []string{args[0]}
			} else {
				urls = readURLs(fromFile, args)
			}
			if len(urls) == 0 {
				return fmt.Errorf("no URLs provided")
			}
			if depth > 0 {
				deepCtx, deepCancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
				defer deepCancel()
				runID, results, err := e.StartDeepRun(deepCtx, engine.Request{
					URL: urls[0], MaxDepth: depth, SameDomain: sameDomain, Cache: cache, UseBrowser: browserName, MaxPages: maxPages,
				})
				if err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "run %s: crawled %d pages\n", runID, len(results))
				if outDir != "" {
					if err := os.MkdirAll(outDir, 0o755); err != nil {
						return err
					}
					for _, r := range results {
						sum := sha256.Sum256([]byte(r.URL))
						name := hex.EncodeToString(sum[:]) + ".md"
						if err := os.WriteFile(filepath.Join(outDir, name), []byte(r.Markdown), 0o644); err != nil {
							return err
						}
					}
				} else {
					enc := json.NewEncoder(cmd.OutOrStdout())
					for _, r := range results {
						_ = enc.Encode(r)
					}
				}
				return nil
			}
			if len(urls) == 1 && outDir == "" {
				res, err := e.Run(ctx, engine.Request{URL: urls[0], Cache: cache, UseBrowser: browserName})
				if err != nil {
					return err
				}
				fmt.Fprint(cmd.OutOrStdout(), res.Markdown)
				return nil
			}
			results, _ := e.RunBatch(ctx, urls, engine.BatchOptions{Concurrency: concurrency, Cache: cache, UseBrowser: browserName})
			var failed int
			if outDir != "" {
				if err := os.MkdirAll(outDir, 0o755); err != nil {
					return err
				}
				for _, r := range results {
					if r.Error != "" {
						fmt.Fprintf(cmd.ErrOrStderr(), "failed: %s: %s\n", r.URL, r.Error)
						failed++
						continue
					}
					sum := sha256.Sum256([]byte(r.URL))
					name := hex.EncodeToString(sum[:]) + ".md"
					if err := os.WriteFile(filepath.Join(outDir, name), []byte(r.Markdown), 0o644); err != nil {
						return err
					}
				}
			} else {
				enc := json.NewEncoder(cmd.OutOrStdout())
				for _, r := range results {
					if r.Error != "" {
						failed++
					}
					_ = enc.Encode(r)
				}
			}
			if failed == len(results) {
				return fmt.Errorf("all %d URLs failed", failed)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&cache, "cache", true, "use SQLite cache")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "per-request timeout")
	cmd.Flags().StringVar(&userAgent, "user-agent", "picocrawl/0.x", "User-Agent header")
	cmd.Flags().StringVarP(&fromFile, "file", "f", "", "read URLs from file (- = stdin)")
	cmd.Flags().StringVarP(&outDir, "out", "o", "", "write each URL to <out>/<sha256>.md")
	cmd.Flags().IntVar(&concurrency, "concurrency", 4, "worker pool size")
	cmd.Flags().StringVar(&browserName, "browser", "", "browser config name (cdp endpoint)")
	cmd.Flags().IntVar(&depth, "depth", 0, "deep-crawl depth (0 = single page)")
	cmd.Flags().BoolVar(&sameDomain, "same-domain", false, "deep crawl: stay on the root domain")
	cmd.Flags().IntVar(&maxPages, "max-pages", 0, "deep crawl: max pages to fetch (0 = default cap)")
	cmd.Flags().BoolVar(&allowPrivate, "allow-private", false, "allow crawling loopback/private addresses")
	return cmd
}

func readURLs(from string, fallback []string) []string {
	if from == "-" {
		sc := bufio.NewScanner(os.Stdin)
		var out []string
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line != "" {
				out = append(out, line)
			}
		}
		return out
	}
	if from != "" {
		b, _ := os.ReadFile(from)
		var out []string
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line != "" {
				out = append(out, line)
			}
		}
		return out
	}
	return fallback
}
