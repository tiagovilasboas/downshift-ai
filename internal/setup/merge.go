// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// ---- merge ---------------------------------------------------------------

// QuoteCommand renders `<binary> <args>`, quoting the binary when needed.
func QuoteCommand(binary, args string) string {
	b := binary
	if strings.ContainsAny(b, " \t") {
		b = `"` + b + `"`
	}
	return b + " " + args
}

// IsDownshiftCommand reports whether command runs `downshift <args>` through
// any binary path, so a stale path can be replaced.
func IsDownshiftCommand(command, args string) bool {
	c := strings.TrimSpace(command)
	var bin, rest string
	if strings.HasPrefix(c, `"`) {
		end := strings.Index(c[1:], `"`)
		if end < 0 {
			return false
		}
		bin, rest = c[1:1+end], c[2+end:]
	} else if i := strings.IndexAny(c, " \t"); i >= 0 {
		bin, rest = c[:i], c[i:]
	} else {
		bin = c
	}
	base := strings.TrimSuffix(filepath.Base(strings.ReplaceAll(bin, `\`, "/")), ".exe")
	return base == "downshift" && strings.Join(strings.Fields(rest), " ") == strings.Join(strings.Fields(args), " ")
}

// defaultKeySet reports whether the document already holds d's key.
func defaultKeySet(doc *configfile.Object, d Default) bool {
	holder := doc
	if d.Parent != "" {
		pv, ok := doc.Get(d.Parent)
		if !ok {
			return false
		}
		holder, ok = configfile.AsObject(pv)
		if !ok {
			return false
		}
	}
	_, ok := holder.Get(d.Key)
	return ok
}

// MergeTarget applies every hook (and the status line) of t to doc in place.
// skipOptional leaves out the optional defaults (the main-session policy).
// optIn turns on the defaults that cost money; without it they are only
// suggested, and only when their key is unset.
func MergeTarget(doc *configfile.Object, t Target, binary, stateDir string, skipOptional, optIn bool) ([]string, error) {
	var notes []string
	for _, d := range t.Defaults {
		if skipOptional && d.Optional {
			continue
		}
		if d.OptIn && !optIn {
			if d.Suggest != "" && !defaultKeySet(doc, d) {
				notes = append(notes, d.Suggest)
			}
			continue
		}
		parent := doc
		if d.Parent != "" {
			pv, ok := doc.Get(d.Parent)
			if !ok || pv == nil {
				next := configfile.NewObject()
				doc.Set(d.Parent, next)
				parent = next
			} else if next, isObj := configfile.AsObject(pv); isObj {
				parent = next
			} else {
				return nil, fmt.Errorf("%q is not a JSON object, left untouched", d.Parent)
			}
		}
		v, ok := parent.Get(d.Key)
		if !ok {
			parent.Set(d.Key, d.Value)
			continue
		}
		if d.Note != "" && fmt.Sprint(v) != fmt.Sprint(d.Value) {
			notes = append(notes, d.Note)
		}
	}
	if len(t.Hooks) == 0 {
		return mergeStatusLine(doc, t, binary, notes)
	}
	holder := doc
	for _, key := range t.HooksPath {
		next, err := childObject(holder, key)
		if err != nil {
			return nil, err
		}
		holder = next
	}
	if t.Group != "" {
		if err := adoptFlatHooks(holder, t, binary); err != nil {
			return nil, err
		}
	}
	for _, h := range t.Hooks {
		cmd := QuoteCommand(binary, h.Args)
		if h.Wrapper != "" {
			cmd = WrapperPath(stateDir, h)
		}
		home, wired := locateHook(holder, h, cmd)
		if wired {
			continue
		}
		if t.Group != "" && home == holder {
			group, err := childObject(holder, t.Group)
			if err != nil {
				return nil, err
			}
			home = group
		}
		list, err := eventList(home, h.Event)
		if err != nil {
			return nil, err
		}
		switch {
		case t.Nested && h.Flat:
			list = ensureFlatCommandHook(list, h, cmd)
		case t.Nested:
			list = ensureNestedHook(list, h, cmd, ownedMatchers(t.Hooks, h.Event))
		default:
			list = ensureFlatHook(list, h, cmd, ownedMatchers(t.Hooks, h.Event))
		}
		home.Set(h.Event, list)
	}
	return mergeStatusLine(doc, t, binary, notes)
}

// childObject returns the object under key, creating it when absent.
func childObject(parent *configfile.Object, key string) (*configfile.Object, error) {
	v, ok := parent.Get(key)
	if !ok || v == nil {
		next := configfile.NewObject()
		parent.Set(key, next)
		return next, nil
	}
	next, isObj := configfile.AsObject(v)
	if !isObj {
		return nil, fmt.Errorf("%q is not a JSON object, left untouched", key)
	}
	return next, nil
}

// eventList returns the hook list under event; nil when absent.
func eventList(o *configfile.Object, event string) ([]any, error) {
	v := o.Value(event)
	list, isArr := v.([]any)
	if v != nil && !isArr {
		return nil, fmt.Errorf("%q is not a JSON array, left untouched", event)
	}
	return list, nil
}

// mergeStatusLine applies the optional statusline default and returns the notes.
func mergeStatusLine(doc *configfile.Object, t Target, binary string, notes []string) ([]string, error) {
	if sl := t.StatusLine; sl != nil {
		note, err := ensureStatusLine(doc, *sl, binary)
		if err != nil {
			return nil, err
		}
		if note != "" {
			notes = append(notes, note)
		}
	}
	return notes, nil
}

// locateHook looks for h under its event anywhere in holder, its own list or a
// named group (Antigravity), and points every Downshift command found at cmd.
// wired reports that one of them sits on a matcher covering the tools of h, so
// setup adds nothing and keeps that matcher. Otherwise home is the object whose
// list setup edits: the first that carries the hook, or holder.
func locateHook(holder *configfile.Object, h Hook, cmd string) (home *configfile.Object, wired bool) {
	var walk func(v any, in *configfile.Object, under bool, matcher string)
	walk = func(v any, in *configfile.Object, under bool, matcher string) {
		switch x := v.(type) {
		case *configfile.Object:
			if m, ok := x.Value("matcher").(string); ok {
				matcher = m
			}
			if c := HookCommand(x); under && runsHook(c, h, cmd) {
				if c != cmd {
					x.Set("command", cmd)
				}
				if h.Flat && x.Value("type") == nil {
					x.Set("type", "command")
				}
				if home == nil {
					home = in
				}
				wired = wired || MatcherCovers(matcher, h.Matcher)
			}
			for _, k := range x.Keys() {
				if k == h.Event {
					walk(x.Value(k), x, true, matcher)
				} else {
					walk(x.Value(k), in, under, matcher)
				}
			}
		case []any:
			for _, item := range x {
				walk(item, in, under, matcher)
			}
		}
	}
	walk(holder, holder, false, "")
	if home == nil {
		home = holder
	}
	return home, wired
}

func HookCommand(o *configfile.Object) string {
	c, _ := o.Value("command").(string)
	return c
}
