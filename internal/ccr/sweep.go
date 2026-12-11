// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package ccr

// Sweep removes expired entries and trims the store to its budget without
// writing anything. Put prunes only when something new is stored, so an idle
// store keeps expired files on disk until the next write; the hook calls Sweep
// at the start of a session to close that gap. Best effort: errors are ignored.
func (s Store) Sweep() { s.prune("", s.now()) }

// Sweep is Store.Sweep for the samples directory.
func (s Sampler) Sweep() { s.prune("", s.now()) }
