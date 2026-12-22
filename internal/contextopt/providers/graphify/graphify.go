// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

// Package graphify holds the facts about Graphify, an optional code-graph
// indexer: the agent queries a graph of the code instead of reading every
// file. It is not a context provider and is never recorded as the companion.
// Downshift does not install, run, wrap or configure it: setup recommends it
// when no known indexer (Indexers) is on PATH, and doctor says which one is. The
// commands below were read from `graphify --help` and `graphify-mcp --help`
// (graphifyy 0.9.35, 2026-12-21).
package graphify

import "github.com/tiagovilasboas/downshift-ai/internal/contextopt"

const (
	// Binary is the CLI the PyPI package graphifyy installs (with graphify-mcp).
	Binary = "graphify"
	// InstallHint is the upstream install command.
	InstallHint = "uv tool install graphifyy"
	// EnableHint: index the code with no LLM, then register the MCP server in
	// the harness. MCP keeps the graph out of always-loaded context, unlike
	// `graphify install`, which writes a skill or an AGENTS.md section.
	EnableHint = "`graphify extract . --code-only` indexes the code locally (no API key); register `graphify-mcp` as an MCP server (stdio) in the harness; `graphify update .` refreshes the index"
	// Project is the upstream repository (package metadata).
	Project = "https://github.com/Graphify-Labs/graphify"
)

// Indexers are the code-graph indexer binaries Downshift knows: Graphify
// first, then Serena. Any of them on PATH means an indexer is in place. The
// CodeGraph CLI is not listed: its binary name was not verified.
var Indexers = []string{Binary, "serena"}

// Recommendation is what setup prints when no known indexer is on PATH.
func Recommendation() contextopt.Recommendation {
	return contextopt.Recommendation{
		Name:         "Graphify",
		Binary:       Binary,
		Alternatives: Indexers[1:],
		Purpose:      "code-graph indexer; the agent queries the graph and can read fewer files",
		Install:      InstallHint,
		Enable:       EnableHint,
		Project:      Project,
	}
}
