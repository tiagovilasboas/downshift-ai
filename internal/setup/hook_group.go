// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package setup

import (
	"slices"

	"github.com/tiagovilasboas/downshift-ai/internal/setup/configfile"
)

// A target with a Group keeps its hooks in a file that maps hook names to
// events: {"<name>":{"<event>":[{"matcher","hooks":[{"type","command"}]}]}}.
// Older setups wrote {"matcher","command"} entries, some at the top level.

// adoptFlatHooks moves our entries that are outside that shape into it: a
// top-level event list goes under t.Group, a flat entry inside a named hook is
// rewritten there. One whose tools a well-formed entry of ours already takes is
// dropped. Entries that are not ours stay as they are.
func adoptFlatHooks(holder *configfile.Object, t Target, binary string) error {
	for _, name := range slices.Clone(holder.Keys()) {
		for _, h := range t.Hooks {
			// name is either an event (the old top level) or a hook name.
			in, top := holder, name == h.Event
			if !top {
				var ok bool
				if in, ok = configfile.AsObject(holder.Value(name)); !ok {
					continue
				}
			}
			cmd := QuoteCommand(binary, h.Args)
			list, _ := in.Value(h.Event).([]any)
			kept, moved := splitOwnHooks(list, h, cmd, top)
			if len(moved) == 0 {
				continue
			}
			if len(kept) == 0 {
				in.Del(h.Event)
			} else {
				in.Set(h.Event, kept)
			}
			for _, entry := range moved {
				matcher, _ := entry.Value("matcher").(string)
				if namedHookTakes(holder, h, cmd, matcher) {
					continue
				}
				dest := in
				if top {
					var err error
					if dest, err = childObject(holder, t.Group); err != nil {
						return err
					}
				}
				have, err := eventList(dest, h.Event)
				if err != nil {
					return err
				}
				dest.Set(h.Event, append(have, entry))
			}
			if !top && in.Len() == 0 {
				holder.Del(name)
			}
		}
	}
	return nil
}

// splitOwnHooks separates our flat entries (and, with nested, our commands in
// well-formed entries) from list. moved holds them in the well-formed shape.
func splitOwnHooks(list []any, h Hook, cmd string, nested bool) (kept []any, moved []*configfile.Object) {
	for _, item := range list {
		entry, ok := configfile.AsObject(item)
		if !ok {
			kept = append(kept, item)
			continue
		}
		matcher, _ := entry.Value("matcher").(string)
		if runsHook(HookCommand(entry), h, cmd) {
			if h.Flat {
				if !nested {
					kept = append(kept, item)
					continue
				}
				moved = append(moved, flatCommandEntry(entry))
				continue
			}
			moved = append(moved, wellFormed(matcher, entry))
			continue
		}
		inner, _ := entry.Value("hooks").([]any)
		var rest []any
		for _, hk := range inner {
			if ho, ok := configfile.AsObject(hk); (nested || h.Flat) && ok && runsHook(HookCommand(ho), h, cmd) {
				if h.Flat {
					moved = append(moved, flatCommandEntry(ho))
				} else {
					moved = append(moved, wellFormed(matcher, ho))
				}
				continue
			}
			rest = append(rest, hk)
		}
		if len(rest) != len(inner) {
			if len(rest) == 0 {
				continue
			}
			entry.Set("hooks", rest)
		}
		kept = append(kept, item)
	}
	return kept, moved
}

// flatCommandEntry wraps one flat command handler, keeping its extra fields.
func flatCommandEntry(hook *configfile.Object) *configfile.Object {
	hk := configfile.NewObject()
	hk.Set("type", "command")
	for _, k := range hook.Keys() {
		if k != "matcher" {
			hk.Set(k, hook.Value(k))
		}
	}
	return hk
}

// wellFormed wraps one hook, keeping its other fields (a timeout, say).
func wellFormed(matcher string, hook *configfile.Object) *configfile.Object {
	hk := flatCommandEntry(hook)
	g := configfile.NewObject()
	if matcher != "" {
		g.Set("matcher", matcher)
	}
	g.Set("hooks", []any{hk})
	return g
}

// namedHookTakes reports whether some named hook already runs h, well-formed,
// on a tool that matcher selects: adding another would run it twice.
func namedHookTakes(holder *configfile.Object, h Hook, cmd, matcher string) bool {
	for _, name := range holder.Keys() {
		group, ok := configfile.AsObject(holder.Value(name))
		if !ok {
			continue
		}
		list, _ := group.Value(h.Event).([]any)
		for _, item := range list {
			entry, ok := configfile.AsObject(item)
			if !ok {
				continue
			}
			if h.Flat {
				if runsHook(HookCommand(entry), h, cmd) {
					return true
				}
				continue
			}
			have, _ := entry.Value("matcher").(string)
			inner, _ := entry.Value("hooks").([]any)
			for _, hk := range inner {
				if ho, ok := configfile.AsObject(hk); ok && runsHook(HookCommand(ho), h, cmd) && MatchersOverlap(have, matcher) {
					return true
				}
			}
		}
	}
	return false
}
