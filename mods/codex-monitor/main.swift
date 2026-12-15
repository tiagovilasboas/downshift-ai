// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
//
// Downshift for Codex on macOS: the band lives in the menu bar and the pane
// floats beside the Codex app. Same behaviour as the Claude Code mod: the pane
// opens by itself, without taking focus, whenever a subagent is spawned; the
// band can be hidden and shown again; Refresh reads Downshift again.
//
// Downshift by Tiago Vilas Boas
// https://github.com/tiagovilasboas/downshift-ai
import SwiftUI
import AppKit

final class Monitor: NSObject, NSApplicationDelegate, ObservableObject {
    @Published var data: Snapshot?
    @Published var details = false
    @Published var everything = false
    @Published var bandHidden = UserDefaults.standard.bool(forKey: "bandHidden")
    private let bar = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
    private let panel = NSPanel(contentRect: NSRect(x: 0, y: 0, width: 460, height: 540),
                                styleMask: [.nonactivatingPanel, .borderless], backing: .buffered, defer: false)
    private var busy = false, again = false
    private var timer: Timer?
    private var observer: NSObjectProtocol?
    private var wanted = false
    private var spawned: Int?
    private let reader = Reader()
    private let args = Array(CommandLine.arguments.dropFirst())

    /// Where install.sh and Homebrew put the binary, for a launch with no arguments.
    static func installedDownshift() -> String? {
        let home = FileManager.default.homeDirectoryForCurrentUser.path
        return ["\(home)/.local/bin/downshift", "/opt/homebrew/bin/downshift", "/usr/local/bin/downshift"]
            .first { FileManager.default.isExecutableFile(atPath: $0) }
    }

    func applicationDidFinishLaunching(_ notification: Notification) {
        // args: the downshift binary, then an optional Codex conversation id
        guard let downshift = args.first ?? Monitor.installedDownshift() else { NSApp.terminate(nil); return }
        if getenv("LANG") == nil, let lang = Locale.preferredLanguages.first {
            setenv("LANG", lang.replacingOccurrences(of: "-", with: "_") + ".UTF-8", 1)
        }
        reader.downshift = downshift
        reader.session = args.count > 1 ? args[1] : nil
        signal(SIGPIPE, SIG_IGN)
        bar.button?.title = "◆"
        bar.button?.target = self
        bar.button?.action = #selector(toggle)
        panel.level = .floating
        panel.isOpaque = false
        panel.backgroundColor = .clear
        panel.hasShadow = true
        panel.isMovableByWindowBackground = true
        panel.hidesOnDeactivate = false
        panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary]
        panel.contentView = NSHostingView(rootView: Pane(monitor: self).cornerRadius(14))
        if let rect = NSScreen.main?.visibleFrame {
            panel.setFrameTopLeftPoint(NSPoint(x: rect.maxX - 480, y: rect.maxY - 12))
        }
        observer = NSWorkspace.shared.notificationCenter.addObserver(
            forName: NSWorkspace.didActivateApplicationNotification, object: nil, queue: .main
        ) { [weak self] _ in self?.follow() }
        // Opening the app is the explicit open, like `/ds-agents`.
        open()
        // panel.ts reads at most once every 3 s
        timer = Timer.scheduledTimer(withTimeInterval: 3, repeats: true) { [weak self] _ in self?.refresh() }
    }

    func applicationShouldHandleReopen(_ sender: NSApplication, hasVisibleWindows flag: Bool) -> Bool {
        open(); return true
    }

    /// The pane stays beside Codex: shown while Codex (or this app) is in front.
    func follow() {
        let front = NSWorkspace.shared.frontmostApplication?.bundleIdentifier
        if wanted && (front == "com.openai.codex" || front == Bundle.main.bundleIdentifier) {
            panel.orderFrontRegardless()
        } else if front != Bundle.main.bundleIdentifier {
            panel.orderOut(nil)
        }
    }

    func open() { wanted = true; panel.orderFrontRegardless(); refresh() }
    func close() { wanted = false; panel.orderOut(nil) }
    @objc func toggle() { panel.isVisible ? close() : open() }

    func toggleDetails() { details.toggle(); fit() }

    /// Grows or shrinks the pane to its content, keeping its top edge in place.
    func fit() {
        DispatchQueue.main.async {
            guard let view = self.panel.contentView else { return }
            let top = self.panel.frame.maxY
            let limit = (NSScreen.main?.visibleFrame.height ?? 900) - 40
            self.panel.setContentSize(NSSize(width: 460, height: min(view.fittingSize.height, limit)))
            self.panel.setFrameTopLeftPoint(NSPoint(x: self.panel.frame.minX, y: top))
        }
    }

    func toggleBand() {
        bandHidden.toggle()
        UserDefaults.standard.set(bandHidden, forKey: "bandHidden")
        drawBand()
    }

    func drawBand() {
        bar.button?.title = bandHidden ? "◆" : (data?.menuText ?? "◆ Downshift")
    }

    func refresh() {
        // A refresh dropped by an in-flight read is repeated once after it.
        guard !busy else { again = true; return }
        busy = true
        let worker = reader
        DispatchQueue.global(qos: .utility).async {
            let frame = worker.next()
            DispatchQueue.main.async { self.apply(frame) }
        }
    }

    func apply(_ frame: Snapshot?) {
        busy = false
        if let frame = frame {
            // The pane opens by itself, without focus, when a subagent is spawned.
            if let before = spawned, frame.spawned > before { wanted = true; follow() }
            spawned = frame.spawned
            data = frame
            fit()
        }
        drawBand()
        if again { again = false; refresh() }
    }
}

let app = NSApplication.shared
let monitor = Monitor()
app.setActivationPolicy(.accessory)
app.delegate = monitor
app.run()
