package server

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/picocrawl/picocrawl/internal/engine"
)

// NewMCP builds an MCP server exposing crawl_url and get_cached tools.
func NewMCP(eng *engine.Engine) *server.MCPServer {
	s := server.NewMCPServer("picocrawl", "0.0.1", server.WithToolCapabilities(false))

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
			res, err := eng.Run(ctx, engine.Request{URL: url, UseBrowser: browser, MaxDepth: depth, Cache: true})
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
			res, err := eng.Run(ctx, engine.Request{URL: url, Cache: true})
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			if !res.FromCache {
				return mcp.NewToolResultError(fmt.Sprintf("not in cache: %s", url)), nil
			}
			return mcp.NewToolResultText(res.Markdown), nil
		},
	)

	return s
}
