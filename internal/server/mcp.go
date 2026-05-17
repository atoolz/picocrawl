package server

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/andreahlert/picocrawl/internal/engine"
)

// NewMCP builds an MCP server exposing crawl_url, get_cached, and list_runs tools.
func NewMCP(eng *engine.Engine, version string) *server.MCPServer {
	s := server.NewMCPServer("picocrawl", version, server.WithToolCapabilities(false))

	s.AddTool(
		mcp.NewTool("crawl_url",
			mcp.WithDescription("Fetch a URL and return LLM-ready Markdown."),
			mcp.WithString("url", mcp.Required()),
			mcp.WithString("browser"),
			mcp.WithNumber("depth"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			url, err := req.RequireString("url")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			browser := req.GetString("browser", "")
			depth := req.GetInt("depth", 0)
			base := engine.Request{URL: url, UseBrowser: browser, MaxDepth: depth, Cache: true}
			if depth > 0 {
				runID, results, err := eng.StartDeepRun(ctx, base)
				if err != nil {
					return mcp.NewToolResultError(err.Error()), nil
				}
				b, _ := json.Marshal(map[string]any{"run_id": runID, "results": results})
				return mcp.NewToolResultText(string(b)), nil
			}
			res, err := eng.Run(ctx, base)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			b, _ := json.Marshal(res)
			return mcp.NewToolResultText(string(b)), nil
		},
	)

	s.AddTool(
		mcp.NewTool("get_cached",
			mcp.WithDescription("Return cached Markdown for a URL if present."),
			mcp.WithString("url", mcp.Required()),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			url, err := req.RequireString("url")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			res, err := eng.GetCached(ctx, url)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			if res == nil {
				return mcp.NewToolResultError(fmt.Sprintf("not in cache: %s", url)), nil
			}
			return mcp.NewToolResultText(res.Markdown), nil
		},
	)

	s.AddTool(
		mcp.NewTool("list_runs",
			mcp.WithDescription("List recent tracked crawl runs, newest first."),
		),
		func(ctx context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			runs, err := eng.ListRuns(ctx)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			b, _ := json.Marshal(runs)
			return mcp.NewToolResultText(string(b)), nil
		},
	)

	return s
}
