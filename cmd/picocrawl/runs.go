package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/storage"
)

func openEngine() (*engine.Engine, *storage.Storage, error) {
	cfg := loadConfigOrEmpty()
	st, err := openStorage(cfg)
	if err != nil {
		return nil, nil, err
	}
	e := engine.New(engine.Deps{
		HTTP:     fetcher.NewHTTP(httpOptions(cfg, false)),
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  st,
	})
	return e, st, nil
}

func newRunsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "runs", Short: "Inspect crawl runs"}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List recent runs",
		RunE: func(cmd *cobra.Command, args []string) error {
			e, st, err := openEngine()
			if err != nil {
				return err
			}
			defer st.Close()
			runs, err := e.ListRuns(cmd.Context())
			if err != nil {
				return err
			}
			for _, r := range runs {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%d/%d\n", r.ID, r.Status, r.Done, r.Total)
			}
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "resume <run-id>",
		Short: "Resume a tracked run from its pending URLs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			e, st, err := openEngine()
			if err != nil {
				return err
			}
			defer st.Close()
			ctx, cancel := context.WithTimeout(cmd.Context(), 10*time.Minute)
			defer cancel()
			results, err := e.ResumeRun(ctx, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "resumed %s: %d pages done\n", args[0], len(results))
			return nil
		},
	})

	return cmd
}
