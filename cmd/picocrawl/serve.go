package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/picocrawl/picocrawl/internal/engine"
	"github.com/picocrawl/picocrawl/internal/fetcher"
	"github.com/picocrawl/picocrawl/internal/markdown"
	"github.com/picocrawl/picocrawl/internal/parser"
	"github.com/picocrawl/picocrawl/internal/server"
	"github.com/picocrawl/picocrawl/internal/storage"
)

func newServeCmd() *cobra.Command {
	var bind, token string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run REST API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			dbPath := filepath.Join(home, ".picocrawl", "picocrawl.db")
			_ = os.MkdirAll(filepath.Dir(dbPath), 0o755)
			st, err := storage.Open(dbPath)
			if err != nil {
				return err
			}
			e := engine.New(engine.Deps{
				HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{}),
				Parser:   parser.New(),
				Markdown: markdown.New(),
				Storage:  st,
			})
			handler := server.NewREST(e, server.RESTOptions{AuthToken: token})
			srv := &http.Server{Addr: bind, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
			fmt.Fprintf(cmd.OutOrStdout(), "picocrawl serve on %s\n", bind)
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&bind, "bind", ":8080", "address to bind")
	cmd.Flags().StringVar(&token, "auth-token", os.Getenv("PICOCRAWL_TOKEN"), "bearer token")
	return cmd
}
