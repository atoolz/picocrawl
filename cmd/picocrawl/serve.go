package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/server"
)

func newServeCmd() *cobra.Command {
	var bind, token, browserName, tlsCert, tlsKey string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run REST API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := loadConfigOrEmpty()
			st, err := openStorage(cfg)
			if err != nil {
				return err
			}
			defer st.Close()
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
			if !cmd.Flags().Changed("tls-cert") && cfg.Server.TLSCert != "" {
				tlsCert = cfg.Server.TLSCert
			}
			if !cmd.Flags().Changed("tls-key") && cfg.Server.TLSKey != "" {
				tlsKey = cfg.Server.TLSKey
			}
			if (tlsCert == "") != (tlsKey == "") {
				return fmt.Errorf("--tls-cert and --tls-key must be set together")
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
			tlsOn := tlsCert != "" && tlsKey != ""
			if token == "" && !isLoopbackBind(bind) {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"WARNING: serving on %s with no auth token; /v1 routes are publicly open. Set --auth-token or server.auth_token.\n", bind)
			}
			if token != "" && !tlsOn && !isLoopbackBind(bind) {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"WARNING: serving on %s without TLS; the bearer token travels in cleartext. Set --tls-cert/--tls-key or run behind a TLS-terminating proxy.\n", bind)
			}
			if tlsOn {
				fmt.Fprintf(cmd.OutOrStdout(), "picocrawl serve on %s (TLS)\n", bind)
				return srv.ListenAndServeTLS(tlsCert, tlsKey)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "picocrawl serve on %s\n", bind)
			return srv.ListenAndServe()
		},
	}
	cmd.Flags().StringVar(&bind, "bind", ":8080", "address to bind")
	cmd.Flags().StringVar(&token, "auth-token", "", "bearer token (overrides config and PICOCRAWL_TOKEN)")
	cmd.Flags().StringVar(&browserName, "browser", "", "browser config name (cdp endpoint)")
	cmd.Flags().StringVar(&tlsCert, "tls-cert", "", "TLS certificate file (enables HTTPS; requires --tls-key)")
	cmd.Flags().StringVar(&tlsKey, "tls-key", "", "TLS private key file (requires --tls-cert)")
	return cmd
}
