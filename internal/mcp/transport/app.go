// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package transport

import (
	"context"
	"encoding/base64"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// App is one screen a client can open beside a conversation (the MCP Apps
// extension). Its tool is marked for the screen only, never for the model, and
// a client it is not offered to does not hear of it, so it adds nothing to any
// model's context.
type App struct {
	Tool, Title string
	URI, HTML   string
	IconSVG     string
	// Offer says whether the client, by its clientInfo.name, gets the screen.
	Offer func(client string) bool
	// View is the data the screen draws. meta is what the client says about
	// the call, which is where a client names its conversation.
	View func(client string, meta map[string]any) any
}

const appMIME = "text/html;profile=mcp-app"

func addApp(s *mcp.Server, a App) {
	// The standard key and the client's own: "thread" is a tab of a conversation.
	thread := []any{map[string]any{"type": "thread"}}
	s.AddResource(&mcp.Resource{URI: a.URI, Name: a.Tool, Title: a.Title, MIMEType: appMIME},
		func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
				URI: a.URI, MIMEType: appMIME, Text: a.HTML,
				Meta: mcp.Meta{
					"ui":        map[string]any{"prefersBorder": false},
					"openai/ui": map[string]any{"availableDisplayModes": []any{"fullscreen", "inline"}, "preferredDisplayMode": "fullscreen"},
				},
			}}}, nil
		})
	no := false
	s.AddTool(&mcp.Tool{
		Name: a.Tool, Title: a.Title, Description: "Shows the Downshift panel to the user.",
		InputSchema: map[string]any{"type": "object"},
		Annotations: &mcp.ToolAnnotations{Title: a.Title, ReadOnlyHint: true, IdempotentHint: true, DestructiveHint: &no, OpenWorldHint: &no},
		Icons: []mcp.Icon{{Source: "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(a.IconSVG)),
			MIMEType: "image/svg+xml", Sizes: []string{"any"}}},
		Meta: mcp.Meta{
			"ui":        map[string]any{"resourceUri": a.URI, "visibility": []any{"app"}, "entrypoints": thread},
			"openai/ui": map[string]any{"entrypoints": thread},
		},
	}, func(_ context.Context, req *mcp.CallToolRequest) (res *mcp.CallToolResult, err error) {
		defer func() {
			if recover() != nil {
				res, err = failed("internal error"), nil
			}
		}()
		if !offered(a, req) {
			return failed("this client has no Downshift panel"), nil
		}
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: "Downshift panel"}},
			StructuredContent: a.View(clientName(req), req.Params.Meta),
		}, nil
	})
	s.AddReceivingMiddleware(hideApp(a))
}

// offered is true when a offers its screen to the caller. The caller's name
// decides, not whether it declares the MCP Apps extension: Codex lists the
// tools for its tab menu over a connection that does not declare it
// (codex 0.179.0, 2026-12-22).
func offered(a App, req mcp.Request) bool {
	r, ok := req.(interface{ ClientInfo() *mcp.Implementation })
	if !ok {
		return false
	}
	info := r.ClientInfo()
	return info != nil && a.Offer(info.Name)
}

// hideApp takes the screen out of every answer to a client that does not get
// it: the tool, the resource, and the resources capability, which exists only
// for the screen and can make a client add resource tools of its own.
func hideApp(a App) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if err != nil || offered(a, req) {
				return res, err
			}
			switch r := res.(type) {
			case *mcp.InitializeResult:
				r.Capabilities = withoutResources(r.Capabilities)
			case *mcp.DiscoverResult:
				r.Capabilities = withoutResources(r.Capabilities)
			case *mcp.ListToolsResult:
				r.Tools = slices.DeleteFunc(slices.Clone(r.Tools), func(t *mcp.Tool) bool { return t.Name == a.Tool })
			case *mcp.ListResourcesResult:
				r.Resources = slices.DeleteFunc(slices.Clone(r.Resources), func(x *mcp.Resource) bool { return x.URI == a.URI })
			}
			return res, nil
		}
	}
}

func withoutResources(c *mcp.ServerCapabilities) *mcp.ServerCapabilities {
	if c == nil {
		return nil
	}
	out := *c
	out.Resources = nil
	return &out
}
