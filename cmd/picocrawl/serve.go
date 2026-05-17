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
	var bind, token, browserName string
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
			cfg := loadConfigOrEmpty()
			if !cmd.Flags().Changed("auth-token") {
				if v := os.Getenv("PICOCRAWL_TOKEN"); v != "" {
					token = v
				} else if cfg.Server.AuthToken != "" {
					token = cfg.Server.AuthToken
				}
			}
			if !cmd.Flags().Changed("bind") && cfg.Server.Bind != "" {
				bind = cfg.Server.Bind
			}
			deps := engine.Deps{
				HTTP:     fetcher.NewHTTP(httpOptions(cfg, false)),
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
				cdp, err := fetcher.NewCDP(fetcher.CDPOptions{Endpoint: endpoint})
				if err != nil {
					return err
				}
				deps.CDP = cdp
			}
			e := engine.New(deps)
			handler := server.NewREST(e, server.RESTOptions{AuthToken: token})
			srv := &http.Server{Addr: bind, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
			if token == "" && !isLoopbackBind(bind) {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"WARNING: serving on %s with no auth token; /v1 routes are publicly open. Set --auth-token or server.auth_token.\n", bind)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "picocrawl serve on %s\n", bind)
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&bind, "bind", ":8080", "address to bind")
	cmd.Flags().StringVar(&token, "auth-token", "", "bearer token (overrides config and PICOCRAWL_TOKEN)")
	cmd.Flags().StringVar(&browserName, "browser", "", "browser config name (cdp endpoint)")
	return cmd
}
