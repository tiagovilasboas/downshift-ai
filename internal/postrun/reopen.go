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
	"strings"
	"sync"
	"time"

	"github.com/tiagovilasboas/downshift-ai/internal/checkcmd"
	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/execwrap"
	"github.com/tiagovilasboas/downshift-ai/internal/hookport"
	"github.com/tiagovilasboas/downshift-ai/internal/paths"
	"github.com/tiagovilasboas/downshift-ai/internal/telemetry"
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
	reopenLockWait  = time.Second
)

var (
	hintIDRe = lazyre.New(`downshift retrieve ([0-9a-f]{12})`)
	// reFixFlag marks a check that writes files: a lint fix or a formatter.
	reFixFlag = lazyre.New(`(?:^|\s)(?:--fix|--write|-w|format)(?:[\s=]|$)`)
	reopenMu  sync.Mutex
	// reopenSubagentTools names subagent spawn/delegation tools whose
	// completion may have changed files outside main-session edit tools.
	reopenSubagentTools = map[string]bool{
		"agent":            true,
		"task":             true,
		"invoke_subagent":  true,
		"invoke_sub_agent": true,
		"spawn_agent":      true,
		"spawn_run":        true,
		"spawn_sub_agents": true,
		"subagent":         true,
	}
)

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

// noteReopen nets the raw output an agent reads back by a road other than
// `downshift retrieve` or Read(offset, limit), so a cut that only moved the
// bytes to a later call is not counted as saved:
//
//   - a tool call that reads a CCR store file's content (`cat`, Read or grep
//     of ccr/<id>.txt, see storeReadIDs) is a retrieval of that id, when
//     netStore; otherwise the pre-run hook netted it and it is skipped;
//   - a shell command run again, after its output was cut, with the same
//     command before its first pipe and no file edit in between, whose new
//     output was not cut, is a retrieval of the earlier cut.
//
// delivered is the result the agent saw. The bytes go to the retrieval log, and
// the accounting caps every id's reads at what its cut saved. Fail open.
func noteReopen(in, delivered hookport.ToolOutput, o Options, now time.Time, netStore bool) {
	defer func() { _ = recover() }()
	sess := seenSession(o, in.Session)
	if sess == "" || isRetrieveTool(in.ToolName) || (in.Category == core.CategoryShell && isRetrieveCommand(in.Command)) {
		return
	}
	seen := int64(len(delivered.Stdout) + len(delivered.Stderr) + len(delivered.Content))
	if ids := storeReadIDs(in); len(ids) > 0 {
		if netStore && seen > 0 {
			for _, id := range ids {
				execwrap.RecordRetrievalMeta(id, o.Session, int(seen/int64(len(ids))), execwrap.RetrievalMeta{Tool: reopenToolStore}, now)
			}
		}
		return
	}
	if in.Category == core.CategoryEdit || isSubagentTool(in.ToolName) {
		updateReopen(sess, o.Agent, now, func(r *reopenRecord) bool { r.Edit = now.UnixNano(); return true })
		return
	}
	if in.Category != core.CategoryShell {
		return
	}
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
	if seen > 0 {
		r, ok := loadReopen(sess, o.Agent)
		if cut, hit := r.Cuts[key]; ok && hit && cut.At > r.Edit && now.Sub(time.Unix(0, cut.At)) <= execwrap.ReopenWindow {
			execwrap.RecordRetrievalMeta(cut.ID, o.Session, int(seen), execwrap.RetrievalMeta{Tool: reopenToolRerun}, now)
			return
		}
	}
	if mayEditFiles(in.Command) {
		updateReopen(sess, o.Agent, now, func(r *reopenRecord) bool { r.Edit = now.UnixNano(); return true })
	}
}

func isSubagentTool(toolName string) bool {
	return reopenSubagentTools[strings.ToLower(toolName)]
}

// mayEditFiles reports whether a shell command may have changed files, which
// clears the rerun check. A read-only command, or a segment that is a test,
// lint or type check with no fix or format flag, does not; any other segment
// (sed -i, go fmt, git checkout, a build) does.
func mayEditFiles(command string) bool {
	c := strings.TrimSpace(command)
	if execwrap.IsWrapped(c) {
		if _, rest, ok := strings.Cut(c, " -- "); ok {
			c = rest
		}
	}
	if execwrap.ReadOnly(c) {
		return false
	}
	c = strings.ReplaceAll(c, ">&", ">") // 2>&1 is a redirect, not a separator
	for _, cmd := range strings.FieldsFunc(c, func(r rune) bool { return r == ';' || r == '&' }) {
		for i, stage := range strings.Split(cmd, "|") {
			if stage = strings.TrimSpace(stage); stage != "" && !stageReadsOnly(stage, i > 0) {
				return true
			}
		}
	}
	return false
}

// stageReadsOnly reports whether one pipeline stage leaves files alone.
func stageReadsOnly(stage string, consumer bool) bool {
	return execwrap.ReadOnly(stage) ||
		(consumer && consumerReadsOnly(stage)) ||
		(checkcmd.IsCheck(stage) && !reFixFlag.MatchString(stage))
}

// consumerReadsOnly checks a stdin consumer: `sed -n A,Bp` and `nl` by their
// own validators, anything else behind a read-only producer so the pipe rules
// of execwrap decide it (tee and sed -i stay refused).
func consumerReadsOnly(stage string) bool {
	switch w := strings.Fields(stage); w[0] {
	case "sed":
		return execwrap.ValidSedPipeRange(w[1:])
	case "nl":
		return execwrap.ValidNlPipeArgs(w[1:])
	}
	return execwrap.ReadOnly("git status | " + stage)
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
	reopenMu.Lock()
	defer reopenMu.Unlock()
	if paths.PrivateDir(filepath.Dir(p)) != nil {
		return
	}
	lock, err := telemetry.LockFile(p, reopenLockWait)
	if err != nil {
		return
	}
	defer lock.Unlock()
	// The lock file's mtime is its last use: pruneLockFile only removes one
	// unused for a whole TTL, never one that may be held.
	_ = os.Chtimes(p+".lock", now, now)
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
