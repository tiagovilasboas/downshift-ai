// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
	"os"
	"path/filepath"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
)

const (
	// reopenSubdir holds one record per session (and agent) of the shell
	// commands whose output was cut, keyed by a hash of the command.
	reopenSubdir = "reopen-cuts"
	// reopenMaxCuts bounds one session's record.
	reopenMaxCuts = 64
	// Retrieval tools of the reads this file nets.
	reopenToolRerun = "rerun"
	reopenToolStore = "ccr-direct"
)

var hintIDRe = lazyre.New(`downshift retrieve ([0-9a-f]{12})`)

// reopenRecord is a session's cut commands: hashed command key to cut, and
// the time of the session's last file edit. No command text, no path.
type reopenRecord struct {
	Edit int64                `json:"edit,omitempty"`
	Cuts map[string]reopenCut `json:"cuts,omitempty"`
}

type reopenCut struct {
	ID string `json:"id"`
	At int64  `json:"at"`
}

// NoteReopen nets the raw output an agent reads back by a road other than
// `downshift retrieve` or Read(offset, limit), so a cut that only moved the
// bytes to a later call is not counted as saved:
//
//   - any tool call whose input names a CCR store file (`cat`, Read or grep of
//     ccr/<id>.txt) is a retrieval of that id;
//   - a shell command run again, after its output was cut, with the same
//     command before its first pipe and no file edit in between, whose new
//     output was not cut, is a retrieval of the earlier cut.
//
// delivered is the result the agent saw. The bytes go to the retrieval log, and
// the accounting caps every id's reads at what its cut saved. Fail open.
func NoteReopen(in, delivered hookport.ToolOutput, o Options, now time.Time) {
	defer func() { _ = recover() }()
	sess := seenSession(o, in.Session)
	if sess == "" || isRetrieveTool(in.ToolName) || (in.Category == core.CategoryShell && isRetrieveCommand(in.Command)) {
		return
	}
	seen := int64(len(delivered.Stdout) + len(delivered.Stderr) + len(delivered.Content))
	if ids := execwrap.StoreIDs(in.Command + "\n" + string(in.ToolInput)); len(ids) > 0 {
		if seen > 0 {
			for _, id := range ids {
				execwrap.RecordRetrievalMeta(id, o.Session, int(seen/int64(len(ids))), execwrap.RetrievalMeta{Tool: reopenToolStore}, now)
			}
		}
		return
	}
	switch in.Category {
	case core.CategoryEdit:
		updateReopen(sess, o.Agent, now, func(r *reopenRecord) bool { r.Edit = now.UnixNano(); return true })
	case core.CategoryShell:
		key := execwrap.RerunKey(in.Command)
		if key == "" {
			return
		}
		text := delivered.Stdout + "\n" + delivered.Stderr
		if m := hintIDRe.FindStringSubmatch(text); m != nil {
			updateReopen(sess, o.Agent, now, func(r *reopenRecord) bool {
				r.Cuts[key] = reopenCut{ID: m[1], At: now.UnixNano()}
				trimCuts(r)
				return true
			})
			return
		}
		if seen <= 0 {
			return
		}
		r, ok := loadReopen(sess, o.Agent)
		cut, hit := r.Cuts[key]
		if !ok || !hit || cut.At <= r.Edit || now.Sub(time.Unix(0, cut.At)) > execwrap.ReopenWindow {
			return
		}
		execwrap.RecordRetrievalMeta(cut.ID, o.Session, int(seen), execwrap.RetrievalMeta{Tool: reopenToolRerun}, now)
	}
}

func reopenPath(sess, agent string) (string, error) {
	dir, err := paths.Join(reopenSubdir)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(sess + agentScope(agent)))
	return filepath.Join(dir, hex.EncodeToString(sum[:])[:24]+".json"), nil
}

func loadReopen(sess, agent string) (reopenRecord, bool) {
	r := reopenRecord{Cuts: map[string]reopenCut{}}
	p, err := reopenPath(sess, agent)
	if err != nil {
		return r, false
	}
	if _, err := paths.RegularFile(p); err != nil {
		return r, false
	}
	data, err := os.ReadFile(p)
	if err != nil || json.Unmarshal(data, &r) != nil {
		return reopenRecord{Cuts: map[string]reopenCut{}}, false
	}
	if r.Cuts == nil {
		r.Cuts = map[string]reopenCut{}
	}
	return r, true
}

func updateReopen(sess, agent string, now time.Time, change func(*reopenRecord) bool) {
	p, err := reopenPath(sess, agent)
	if err != nil {
		return
	}
	r, _ := loadReopen(sess, agent)
	if !change(&r) {
		return
	}
	writeJSONFile(p, r, now)
	pruneDedupDir(filepath.Dir(p), p, readCutTTL, now)
}

// trimCuts drops the oldest cuts past reopenMaxCuts.
func trimCuts(r *reopenRecord) {
	for len(r.Cuts) > reopenMaxCuts {
		oldest, at := "", int64(0)
		for k, c := range r.Cuts {
			if oldest == "" || c.At < at {
				oldest, at = k, c.At
			}
		}
		delete(r.Cuts, oldest)
	}
}
