package main

import (
	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	pcserver "github.com/andreahlert/picocrawl/internal/server"
)

func newMCPCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run MCP server over stdio",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := loadConfigOrEmpty()
			st, err := openStorage(cfg)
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
			mcps := pcserver.NewMCP(e, version)
			return server.ServeStdio(mcps)
		},
	}
}
