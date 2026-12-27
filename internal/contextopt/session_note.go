// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextopt

// SessionNoteEnabled resolves the session-note switch. env is
// DOWNSHIFT_SESSION_NOTE ("1" on, "0" off, wins over the file). It stores text
// the agent wrote, so it is off unless asked for, a broken file included.
func SessionNoteEnabled(cfg Config, cfgErr error, env string) bool {
	switch env {
	case "1":
		return true
	case "0":
		return false
	}
	return cfgErr == nil && cfg.SessionNote
}
