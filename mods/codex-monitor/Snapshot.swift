// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The frame `downshift panel --stream` sends (cmd/downshift/panel.go, built by
// internal/agentpanel): the band and the pane already decided, ported from the
// Claude Code mod's rules. Swift only draws it, so both harnesses show the same
// figures and copy.
import Foundation

struct Part: Decodable { let text: String; let color: String?; let bold: Bool }
struct Segment: Decodable { let key, text: String; let parts: [Part] }
struct Row: Decodable { let label, value: String }
struct Card: Decodable { let title: String; let rows: [Row] }
struct TaskItem: Decodable { let mark, color, label: String }
struct Tile: Decodable {
    let label, value, note: String
    let color, noteColor: String?
    enum CodingKeys: String, CodingKey { case label, value, note, color, noteColor = "note_color" }
}

struct Tasks: Decodable {
    let title, summary, nowLabel: String
    let percent: Int?
    let source, now: String?
    let alerts: [String]
    let items: [TaskItem]
    enum CodingKeys: String, CodingKey { case title, summary, percent, source, now, alerts, items, nowLabel = "now_label" }
}

struct AgentLine: Decodable {
    let mark, color, type, task, model, effort, right: String
    let depth: Int
    let detail: [String]
}

struct Root: Decodable { let label, model, state: String; let active: Bool }
struct Counts: Decodable { let total, active, failed, stale: Int }

struct Agents: Decodable {
    let title, summary, empty: String
    let root: Root
    let rows, all: [AgentLine]
    let more: String?
    let counts: Counts
}

struct Snapshot: Decodable {
    let session, status, pill, note, updated, menuText: String
    let notice: String?
    let band: [Segment]
    let tasks: Tasks
    let agents: Agents
    let savings, efficiency: Card?
    let tiles: [Tile]
    let details: [Card]
    let buttons: [String: String]
    let spawned: Int
    enum CodingKeys: String, CodingKey {
        case session, status, pill, note, updated, notice, band, tasks, agents, savings, efficiency, tiles, details, buttons, spawned
        case menuText = "menu_text"
    }
    func button(_ key: String) -> String { buttons[key] ?? key }
}
