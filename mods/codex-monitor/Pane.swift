// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// The dashboard pane, laid out like the Claude Code mod's desktop pane
// (mods/downshift-agents/hooks/features/dashboard/desktop): DOWNSHIFT AGENTS
// with the LIVE pill, Tasks, three tiles (agents, tokens saved, on a lighter
// model), Agents with the orchestrator as root, the Efficiency card, then
// All agents / Active only, Details / Less, Hide band / Show band, Refresh.
// Details expands the pane in place.
import SwiftUI

private let accent = Color(red: 0.36, green: 0.90, blue: 0.74)
private let surface = Color.white.opacity(0.05)
private let edge = Color.white.opacity(0.09)

func hue(_ name: String?) -> Color {
    switch name {
    case "accent": return accent
    case "warn": return .orange
    case "fail": return .red
    case "muted": return .secondary
    default: return .white
    }
}

struct Pane: View {
    @ObservedObject var monitor: Monitor
    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            header
            if let s = monitor.data {
                content(s).frame(maxWidth: .infinity, alignment: .leading)
                buttons(s)
                HStack {
                    Text(s.note)
                    Spacer()
                    Text(s.updated)
                }.font(.caption2).foregroundColor(.secondary)
            } else {
                ProgressView().controlSize(.small)
            }
        }
        // The pane is as tall as what it shows, like the mod's pane.
        .padding(14).frame(width: 460, alignment: .topLeading).fixedSize(horizontal: false, vertical: true)
        .background(Color(red: 0.11, green: 0.11, blue: 0.11))
        .foregroundColor(.white).font(.system(size: 12)).preferredColorScheme(.dark)
    }

    var header: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 8) {
                Image(systemName: "arrow.down.right.circle.fill").foregroundColor(accent)
                Text("DOWNSHIFT AGENTS").font(.system(size: 14, weight: .semibold))
                Spacer()
                if let s = monitor.data {
                    let live = s.status == "live"
                    let color: Color = live ? accent : (s.status == "unavailable" ? .orange : .secondary)
                    Text((live ? "● " : "") + s.pill).font(.system(size: 9, weight: .bold))
                        .padding(.horizontal, 7).padding(.vertical, 2).foregroundColor(color)
                        .overlay(Capsule().stroke(color.opacity(0.7)))
                }
                Button(action: monitor.close) { Image(systemName: "xmark").foregroundColor(.secondary) }.buttonStyle(.plain)
            }
            if let notice = monitor.data?.notice {
                Text(notice).font(.caption).foregroundColor(.orange)
            }
        }
    }

    func panel<Content: View>(_ icon: String, _ title: String, _ aside: String = "", _ asideTint: Color = .secondary,
                              @ViewBuilder _ body: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(spacing: 6) {
                Image(systemName: icon).foregroundColor(accent).font(.system(size: 11))
                Text(title.uppercased()).font(.system(size: 11, weight: .semibold))
                Spacer()
                Text(aside).font(.system(size: 11)).foregroundColor(asideTint)
            }
            body()
        }.padding(9).frame(maxWidth: .infinity, alignment: .leading)
            .background(surface).overlay(RoundedRectangle(cornerRadius: 8).stroke(edge)).cornerRadius(8)
    }

    @ViewBuilder func content(_ s: Snapshot) -> some View {
        VStack(alignment: .leading, spacing: 9) {
            tasks(s)
            HStack(spacing: 8) { ForEach(Array(s.tiles.enumerated()), id: \.offset) { _, t in tile(t) } }
            agents(s)
            if let e = s.efficiency { rows("chart.line.uptrend.xyaxis", e) }
            if monitor.details { ForEach(Array(s.details.enumerated()), id: \.offset) { _, c in rows("square.stack.3d.down.right", c) } }
        }
    }

    func tasks(_ s: Snapshot) -> some View {
        let t = s.tasks
        return panel("checklist", t.title, t.percent == nil ? t.summary : t.summary, t.percent == nil ? .secondary : accent) {
            if let pct = t.percent {
                ProgressView(value: Double(pct), total: 100).tint(accent)
            }
            if let now = t.now {
                HStack(spacing: 6) {
                    Image(systemName: "chevron.left.forwardslash.chevron.right").foregroundColor(accent).font(.system(size: 10))
                    Text(t.nowLabel).font(.system(size: 9, weight: .bold)).foregroundColor(.secondary)
                    Text(now).lineLimit(1)
                }
            }
            if !t.alerts.isEmpty { Text(t.alerts.joined(separator: " · ")).font(.caption).foregroundColor(.orange) }
            if monitor.details && !t.items.isEmpty {
                if let source = t.source { Text(source).font(.caption).foregroundColor(.secondary) }
                ForEach(Array(t.items.enumerated()), id: \.offset) { _, i in
                    HStack(spacing: 6) { Text(i.mark).foregroundColor(hue(i.color)); Text(i.label).lineLimit(1) }
                }
            }
        }
    }

    func tile(_ t: Tile) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(t.label).font(.system(size: 9, weight: .semibold)).foregroundColor(.secondary).lineLimit(1)
            Text(t.value).font(.system(size: 17, weight: .semibold)).foregroundColor(hue(t.color)).lineLimit(1).minimumScaleFactor(0.6)
            Text(t.note).font(.system(size: 9)).foregroundColor(t.noteColor == nil ? .secondary : hue(t.noteColor)).lineLimit(2)
        }.padding(8).frame(maxWidth: .infinity, minHeight: 70, alignment: .topLeading)
            .background(surface).overlay(RoundedRectangle(cornerRadius: 8).stroke(edge)).cornerRadius(8)
    }

    func agents(_ s: Snapshot) -> some View {
        let list = monitor.everything ? s.agents.all : s.agents.rows
        return panel("person.2", s.agents.title, s.agents.summary, s.agents.counts.active > 0 ? accent : .secondary) {
            if list.isEmpty {
                Text(s.agents.empty).foregroundColor(.secondary)
            } else {
                HStack(spacing: 6) {
                    Text(s.agents.root.active ? "◆" : "◇").foregroundColor(s.agents.root.active ? accent : .secondary)
                    Text(s.agents.root.label).fontWeight(.semibold)
                    Text(s.agents.root.model).foregroundColor(.secondary)
                    Spacer()
                    Text(s.agents.root.state).foregroundColor(s.agents.root.active ? accent : .secondary)
                }
                ForEach(Array(list.enumerated()), id: \.offset) { _, r in
                    Divider().opacity(0.35)
                    agentRow(r)
                }
                if let more = s.agents.more, !monitor.everything { Text(more).foregroundColor(.secondary) }
            }
        }
    }

    func agentRow(_ r: AgentLine) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            HStack(spacing: 6) {
                Text(r.mark).foregroundColor(hue(r.color))
                Text(r.type).fontWeight(.medium).lineLimit(1)
                Text(r.model).foregroundColor(.secondary).lineLimit(1)
                if !r.task.isEmpty { Text(r.task).foregroundColor(.secondary).lineLimit(1) }
                Spacer(minLength: 4)
                Text(r.right).foregroundColor(hue(r.color)).monospacedDigit().lineLimit(1)
            }
            if monitor.details {
                ForEach(r.detail, id: \.self) { Text($0).font(.caption).foregroundColor(.secondary).padding(.leading, 16) }
            }
        }.padding(.leading, CGFloat(max(0, r.depth - 1)) * 14)
    }

    func rows(_ icon: String, _ c: Card) -> some View {
        panel(icon, c.title) {
            ForEach(Array(c.rows.enumerated()), id: \.offset) { _, r in
                HStack { Text(r.label).foregroundColor(.secondary); Spacer(); Text(r.value).monospacedDigit() }
            }
        }
    }

    func pill(_ title: String, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Text(title).foregroundColor(accent).padding(.horizontal, 10).padding(.vertical, 5)
                .background(accent.opacity(0.14)).cornerRadius(6)
        }.buttonStyle(.plain)
    }

    func buttons(_ s: Snapshot) -> some View {
        HStack(spacing: 8) {
            pill(monitor.everything ? s.button("active") : s.button("all")) { monitor.everything.toggle(); monitor.fit() }
            pill(monitor.details ? s.button("less") : s.button("details")) { monitor.toggleDetails() }
            pill(monitor.bandHidden ? s.button("showBand") : s.button("hideBand")) { monitor.toggleBand() }
            pill(s.button("refresh")) { monitor.refresh() }
            Spacer()
        }
    }
}
