// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"path/filepath"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
)

// A command whose output was cut, run again bare with a pipe so nothing cuts
// it, reads the cut output back: the runner nets it in the retrieval log.
func TestPostRun_BareRerunOfCutCommandIsNetted(t *testing.T) {
	state := postRunEnv(t, true)
	port := portFor("claude-code")
	cut := "ok\n[downshift compact: 9000 to 40 bytes; downshift retrieve 0123456789ab]\n"
	honorAnswer(t, port, bashPost(t, "'/bin/downshift' compact --session=x -- git show HEAD", cut, ""))
	rerun := "line one\nline two\n"
	honorAnswer(t, port, bashPost(t, "git show HEAD 2>&1 | sed -n 1,2p", rerun, ""))
	var got int64
	for _, r := range execwrap.ReadRetrievalEntries(filepath.Join(state, execwrap.EventsFileName)) {
		if r.Kept == "0123456789ab" && r.Tool == "rerun" {
			got += r.Bytes
		}
	}
	if got != int64(len(rerun)) {
		t.Fatalf("netted %d bytes, want %d", got, len(rerun))
	}
}
