// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package core

// MCPCaps is what Downshift's own MCP server can truthfully know about the
// harness that started it, used only to attribute the bytes its tool results
// add to the context (added_mcp rows). Embedded in HarnessCapabilities, so the
// fields read as caps.MCPClientNames and caps.MCPSessionEnv.
type MCPCaps struct {
	// MCPClientNames lists the clientInfo.name values the harness's MCP client
	// sends (initialize request, or per-request metadata). Declared only from
	// the harness's own source or binary; empty means unverified, and the rows
	// stay "unknown".
	MCPClientNames []string
	// MCPSessionEnv names the variable holding the harness's session id in the
	// environment it gives an MCP server process. Declared only where observed;
	// empty means the server cannot know the session, and its rows carry none.
	MCPSessionEnv string
	// MCPDefersToolSchemas means the harness loads only an MCP server's
	// instructions and tool names at start (schemas arrive on demand), so the
	// fixed-context charge covers those, not the full tool definitions.
	MCPDefersToolSchemas bool
	// MCPTab says how a person opens a screen of an MCP server as a tab in the
	// harness's own app; empty means the app has no such tab, or it is
	// unverified. The panel is offered only to the harnesses that declare it.
	MCPTab string
	// MCPThreadMeta is the request metadata key under which the app names the
	// conversation a tab belongs to; empty when it names none.
	MCPThreadMeta string
}

var (
	// claudeCodeMCP: the client sends clientInfo.name "claude-code" (Claude
	// Code 2.1.328 binary) and the server process gets CLAUDE_CODE_SESSION_ID,
	// the id its hooks send as session_id (live MCP server env, 2026-12-10).
	claudeCodeMCP = MCPCaps{MCPClientNames: []string{"claude-code"}, MCPSessionEnv: "CLAUDE_CODE_SESSION_ID", MCPDefersToolSchemas: true}
	// codexMCP: clientInfo.name "codex-mcp-client" (codex-cli 0.163.0 binary,
	// rmcp client); no session variable for MCP servers is known. The tab was
	// opened in the desktop app 26.1215 on macOS, 2026-12-22. Codex lists the
	// server under "Deferred tool namespaces", with no schema of ours, in 40 of 43
	// session logs of 0.178 to 0.180 (2026-12; the other three are its own review
	// subagents). The list holds about 200 bytes of the instructions and no tool
	// name, so the instructions-and-names charge is an upper bound. Logs of 0.163
	// have no such list; no version in between was seen.
	codexMCP = MCPCaps{
		MCPClientNames:       []string{"codex-mcp-client"},
		MCPDefersToolSchemas: true,
		MCPThreadMeta:        "threadId",
		MCPTab: "the desktop app can show the Downshift panel as a tab. Quit the app and open it again; " +
			"then, in a conversation's side panel, choose + and …, and pick Downshift. Once opened it joins the shortcuts there, and stays while you open it every week.",
	}
)
