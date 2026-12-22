// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package transport serves the tools of internal/mcp/tools over MCP on stdio.
// It is the only package in the repository that imports the protocol library
// (the official Go SDK, pinned in go.mod): the tools stay plain functions, and
// the architecture test keeps the library out of every other package under
// internal/. One process answers both protocol eras, the initialize handshake of
// 2025-11-25 and earlier and the per-request metadata of 2026-07-28, because the
// library does; see docs/internal/plans/mcp-delegation-spec.md, R1.
//
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
package transport

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/tiagovilasboas/downshift-ai/internal/mcp/tools"
)

// MaxMessageBytes caps one incoming message, like the 1 MiB cap of the hooks.
const MaxMessageBytes = 1 << 20

// Info names the server to its clients.
type Info struct {
	Name         string
	Version      string
	Instructions string
	// OnFixedContext, when set, gets the client's name and the bytes of fixed
	// context the server put in its model context: the instructions and the
	// tool definitions. Called once per server process (one stdio client, one
	// session), at its first successful tools/list, which every client sends
	// in both protocol eras.
	OnFixedContext func(client string, fixedBytes int)
	// App, when set, is a screen some clients can open beside a conversation.
	App *App
}

// Server is an MCP server for a fixed set of tools.
type Server struct{ srv *mcp.Server }

// New builds a server for ts. log receives protocol and panic notes and must
// not write to standard output, which carries only protocol messages; nil
// discards them.
func New(info Info, ts []tools.Tool, log *slog.Logger) (*Server, error) {
	if err := tools.Validate(ts); err != nil {
		return nil, err
	}
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	defs := make([]*mcp.Tool, 0, len(ts))
	for _, t := range ts {
		defs = append(defs, &mcp.Tool{Name: t.Name, Description: t.Description, InputSchema: t.Schema(), Annotations: annotations(t), Meta: meta(t)})
	}
	s := mcp.NewServer(&mcp.Implementation{Name: info.Name, Version: info.Version},
		&mcp.ServerOptions{Instructions: info.Instructions, Logger: log})
	for i, t := range ts {
		s.AddTool(defs[i], adapt(t, log))
	}
	if info.App != nil {
		addApp(s, *info.App)
	}
	if info.OnFixedContext != nil {
		s.AddReceivingMiddleware(fixedContextOnce(FixedBytes(info.Instructions, defs), info.OnFixedContext))
	}
	return &Server{srv: s}, nil
}

// annotations maps a tool's hints to the protocol's. Destructive and OpenWorld
// are declared per tool: workers call a model API and may change files, and
// release and cancel delete transcripts or stop processes.
func annotations(t tools.Tool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{
		Title:           t.Title,
		ReadOnlyHint:    t.ReadOnly,
		IdempotentHint:  t.Idempotent,
		DestructiveHint: &t.Destructive,
		OpenWorldHint:   &t.OpenWorld,
	}
}

// meta carries the Claude Code extension that keeps a tool out of tool search's
// deferral; nil for every other tool (code.claude.com/docs/en/mcp).
func meta(t tools.Tool) mcp.Meta {
	if !t.AlwaysLoad {
		return nil
	}
	return mcp.Meta{"anthropic/alwaysLoad": true}
}

// Serve answers one client over in and out until the client closes the input
// or ctx ends. Messages are newline-delimited JSON.
func (s *Server) Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	return s.srv.Run(ctx, &mcp.IOTransport{
		Reader:        io.NopCloser(in),
		Writer:        nopWriteCloser{out},
		MaxLineLength: MaxMessageBytes,
	})
}

// adapt turns a plain tool into a library handler. A handler error becomes a
// failed result, so the model reads it; a panic becomes a failed result and the
// server keeps serving.
func adapt(t tools.Tool, log *slog.Logger) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (res *mcp.CallToolResult, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("tool panicked", "tool", t.Name)
				res, err = failed("internal error"), nil
			}
		}()
		var args json.RawMessage
		if req != nil && req.Params != nil {
			args = req.Params.Arguments
		}
		out, herr := t.Handler(tools.WithClient(ctx, clientName(req)), args)
		if herr != nil {
			return failed(herr.Error()), nil
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: out.Text}},
			IsError: out.IsError,
		}, nil
	}
}

// clientName is the clientInfo.name of the caller: the per-request metadata of
// the 2026-07-28 era, else the initialize handshake. "" when neither names one.
func clientName(req *mcp.CallToolRequest) string {
	if req == nil {
		return ""
	}
	if ci := req.ClientInfo(); ci != nil {
		return ci.Name
	}
	return ""
}

func failed(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: msg}}, IsError: true}
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }
