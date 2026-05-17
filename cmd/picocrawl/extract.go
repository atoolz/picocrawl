package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/picocrawl/picocrawl/internal/config"
	"github.com/picocrawl/picocrawl/internal/engine"
	"github.com/picocrawl/picocrawl/internal/extractor"
	"github.com/picocrawl/picocrawl/internal/fetcher"
	"github.com/picocrawl/picocrawl/internal/llm"
	"github.com/picocrawl/picocrawl/internal/markdown"
	"github.com/picocrawl/picocrawl/internal/parser"
	"github.com/picocrawl/picocrawl/internal/storage"
)

func newExtractCmd() *cobra.Command {
	var schemaPath, llmName string
	var timeout time.Duration
	cmd := &cobra.Command{
		Use:   "extract <url>",
		Short: "Crawl URL then extract structured JSON via LLM + schema",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := loadConfigOrEmpty()
			var picked *config.LLM
			for i := range cfg.LLMs {
				if cfg.LLMs[i].Name == llmName {
					picked = &cfg.LLMs[i]
				}
			}
			if picked == nil {
				return fmt.Errorf("llm %q not in config", llmName)
			}
			schema, err := os.ReadFile(schemaPath)
			if err != nil {
				return err
			}
			home, _ := os.UserHomeDir()
			st, err := storage.Open(filepath.Join(home, ".picocrawl", "picocrawl.db"))
			if err != nil {
				return err
			}
			defer st.Close()
			e := engine.New(engine.Deps{
				HTTP:     fetcher.NewHTTP(httpOptions(cfg, false)),
				Parser:   parser.New(),
				Markdown: markdown.New(),
				Storage:  st,
			})
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			res, err := e.Run(ctx, engine.Request{URL: args[0], Cache: true})
			if err != nil {
				return err
			}
			c := llm.New(llm.Options{BaseURL: picked.BaseURL, Model: picked.Model, APIKey: picked.APIKey})
			x := extractor.New(c)
			out, err := x.Extract(ctx, res.Markdown, schema)
			if err != nil {
				return err
			}
			_ = st.SaveExtraction(ctx, args[0], filepath.Base(schemaPath), llmName, out)
			fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return nil
		},
	}
	cmd.Flags().StringVar(&schemaPath, "schema", "", "JSON Schema file (required)")
	cmd.Flags().StringVar(&llmName, "llm", "openai", "llm name from config")
	cmd.Flags().DurationVar(&timeout, "timeout", 5*time.Minute, "overall timeout for crawl + LLM extraction")
	_ = cmd.MarkFlagRequired("schema")
	return cmd
}
