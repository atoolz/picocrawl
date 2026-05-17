package main

import (
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/server"
	"github.com/spf13/cobra"

	"github.com/picocrawl/picocrawl/internal/engine"
	"github.com/picocrawl/picocrawl/internal/fetcher"
	"github.com/picocrawl/picocrawl/internal/markdown"
	"github.com/picocrawl/picocrawl/internal/parser"
	pcserver "github.com/picocrawl/picocrawl/internal/server"
	"github.com/picocrawl/picocrawl/internal/storage"
)

func newMCPCmd(version string) *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run MCP server over stdio",
		RunE: func(cmd *cobra.Command, args []string) error {
			home, _ := os.UserHomeDir()
			st, err := storage.Open(filepath.Join(home, ".picocrawl", "picocrawl.db"))
			if err != nil {
				return err
			}
			cfg := loadConfigOrEmpty()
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
