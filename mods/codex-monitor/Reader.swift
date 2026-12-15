// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0
import Foundation

// One long-lived `downshift panel --stream`: a newline asks for a frame, one
// JSON line answers. The monitor only asks again after the answer.
final class Reader {
    var downshift = ""
    var session: String?
    private var child: Process?
    private var request = Pipe()
    private var frames = Pipe()

    func next() -> Snapshot? {
        do {
            if child?.isRunning != true {
                let process = Process()
                request = Pipe()
                frames = Pipe()
                process.executableURL = URL(fileURLWithPath: downshift)
                process.arguments = ["panel", "--harness=codex", "--stream"] + (session.map { ["--session=\($0)"] } ?? [])
                process.standardInput = request
                process.standardOutput = frames
                process.standardError = FileHandle.nullDevice
                try process.run()
                child = process
            }
            try request.fileHandleForWriting.write(contentsOf: Data([10]))
            var line = Data()
            repeat {
                let bytes = frames.fileHandleForReading.availableData
                guard !bytes.isEmpty else { child = nil; return nil }
                line.append(bytes)
            } while line.last != 10
            return try? JSONDecoder().decode(Snapshot.self, from: line)
        } catch {
            if child?.isRunning == true { child?.terminate() }
            child = nil
            return nil
        }
    }
}
