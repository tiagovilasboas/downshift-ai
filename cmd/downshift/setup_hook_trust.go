// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tiagovilasboas/downshift-ai/internal/core"
	"github.com/tiagovilasboas/downshift-ai/internal/hooktrust"
	"github.com/tiagovilasboas/downshift-ai/internal/setup"
)

// Setup's offer to trust Downshift's hooks, for harnesses that declare
// HookTrustCommand. Trust is written only after its own question, answered with the word trust,
// and nothing here ever fails setup.

// pendingHook is one wired Downshift hook the harness skips until trusted.
type pendingHook struct {
	wired  wiredHook
	listed hooktrust.Hook
}

// offerHookTrust is setup.Options.OfferHookTrust.
func offerHookTrust(o setup.Options, targets []setup.Target) {
	caps := map[string]core.HarnessCapabilities{}
	for _, nc := range core.AllHarnessCaps() {
		caps[nc.Harness] = nc.Caps
	}
	for _, t := range targets {
		command := caps[t.Name].HookTrustCommand
		w, ok := doctorWiringFor(t.Name)
		if command == "" || !ok {
			continue
		}
		if o.DryRun {
			fmt.Fprintf(o.Out, "%s: setup asks separately before trusting Downshift's hooks (never with --yes)\n", t.Name)
			continue
		}
		if err := offerTargetTrust(o, t, w, command); err != nil {
			fmt.Fprintf(o.Out, "%s: hook trust was not verified: %v\n  %s\n", t.Name, err, t.Activate)
		}
	}
}

func offerTargetTrust(o setup.Options, t setup.Target, w doctorWiring, command string) error {
	file := filepath.Join(o.Home, filepath.FromSlash(w.File))
	found := wiredIn(file, w)
	if len(found) == 0 {
		return nil
	}
	listed, err := listWithin(command, o.Home)
	if err != nil {
		return err
	}
	pending, unknown := pendingTrust(listed, file, found)
	if unknown > 0 {
		fmt.Fprintf(o.Out, "%s: trust of %d Downshift hooks was not verified (not listed, or an unknown state)\n  %s\n", t.Name, unknown, t.Activate)
	}
	if len(pending) == 0 {
		return nil
	}

	for _, p := range pending {
		if hidesText(p.wired.Command) || hidesText(p.wired.Matcher) {
			return fmt.Errorf("a hook in %s has characters a terminal can hide, so trust was not offered: matcher %+q, command %+q",
				setup.Display(o.Home, file), p.wired.Matcher, p.wired.Command)
		}
	}
	fmt.Fprintf(o.Out, "\n%s: these Downshift hooks are not trusted, so %s skips them:\n", t.Name, t.Name)
	for _, p := range pending {
		fmt.Fprintf(o.Out, "  %s, matcher %s (%s)\n    %s\n", p.wired.Spec.Event, p.wired.Matcher, p.listed.TrustStatus, p.wired.Command)
	}
	if !o.AskTrust {
		fmt.Fprintf(o.Out, "Trust was not written: setup asks only in a terminal and without --yes.\n  %s\n", t.Activate)
		return nil
	}
	if t.Mcp == nil {
		return errors.New("no config file is declared for this harness")
	}
	config := filepath.Join(o.Home, filepath.FromSlash(t.Mcp.File))
	if err := setup.ErrLinkedPath(config, o.LinkBases()...); err != nil {
		return err // it could not be written: do not ask
	}
	if !setup.ConfirmWord(o, fmt.Sprintf("Trust these %d hooks in %s? %s will run them without asking until they change. Type trust to accept: ",
		len(pending), setup.Display(o.Home, config), t.Name), "trust") {
		fmt.Fprintf(o.Out, "Trust was not written.\n  %s\n", t.Activate)
		return nil
	}
	return writeTrust(o, t, command, config, pending)
}

// hidesText reports whether s holds a character that is not drawn as itself: a
// control or escape character, a direction mark, or a space other than the plain
// one. What the person reads would then not be what the harness runs.
func hidesText(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) || !utf8.ValidString(s)
}

// writeTrust records the hashes of exactly what was shown: it lists again right
// before writing, backs the config up, and reports success only after a third
// listing says every hook is trusted.
func writeTrust(o setup.Options, t setup.Target, command, config string, shown []pendingHook) error {
	listed, err := listWithin(command, o.Home)
	if err != nil {
		return err
	}
	hashes := map[string]string{}
	for _, p := range shown {
		if !stillListed(listed, p.listed, func(h hooktrust.Hook) bool { return h.TrustStatus == p.listed.TrustStatus }) {
			return errors.New("a hook changed since the question, so nothing was written; run downshift setup again")
		}
		hashes[p.listed.Key] = p.listed.CurrentHash
	}
	backup, err := o.BackupBeforeExternalEdit(t, config)
	if err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if backup != "" {
		fmt.Fprintf(o.Out, "%s: backup of %s: %s\n", t.Name, setup.Display(o.Home, config), setup.Display(o.Home, backup))
	}
	ctx, cancel := context.WithTimeout(context.Background(), hookTrustTimeout)
	defer cancel()
	if err := trustHarnessHooks(ctx, command, hashes); err != nil {
		return err
	}
	// The harness can append its tables inside the managed MCP block.
	if err := o.TidyAfterExternalEdit(config); err != nil {
		fmt.Fprintf(o.Out, "%s: %s was not tidied: %v\n", t.Name, setup.Display(o.Home, config), err)
	}
	if listed, err = listWithin(command, o.Home); err != nil {
		return err
	}
	for _, p := range shown {
		if !stillListed(listed, p.listed, func(h hooktrust.Hook) bool { return h.TrustStatus == hooktrust.Trusted }) {
			return errors.New("a hook is still not trusted after the write")
		}
	}
	fmt.Fprintf(o.Out, "%s: %d Downshift hooks are now trusted. Open a new session.\n", t.Name, len(shown))
	return nil
}

// stillListed reports whether the shown hook is listed unchanged and passes ok.
func stillListed(listed []hooktrust.Hook, shown hooktrust.Hook, ok func(hooktrust.Hook) bool) bool {
	for _, h := range hooktrust.Match(listed, shown.SourcePath, shown.Event, shown.Matcher, shown.Command) {
		if h.Key == shown.Key && h.CurrentHash == shown.CurrentHash && h.Enabled && ok(h) {
			return true
		}
	}
	return false
}

// pendingTrust picks the untrusted or modified entries of the wired hooks.
// Disabled and managed ones are left alone. unknown counts hooks that cannot be
// judged.
func pendingTrust(listed []hooktrust.Hook, file string, found []wiredHook) (pending []pendingHook, unknown int) {
	for _, f := range found {
		matches := hooktrust.Match(listed, file, f.Spec.Event, f.Matcher, f.Command)
		if len(matches) == 0 {
			unknown++
		}
		for _, h := range matches {
			if !h.Enabled {
				continue
			}
			switch h.TrustStatus {
			case hooktrust.Untrusted, hooktrust.Modified:
				pending = append(pending, pendingHook{wired: f, listed: h})
			case hooktrust.Trusted, hooktrust.Managed:
			default:
				unknown++
			}
		}
	}
	return pending, unknown
}

// wiredIn reads the hook file; a missing or broken one has nothing wired.
func wiredIn(file string, w doctorWiring) []wiredHook {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	var raw any
	if json.Unmarshal(data, &raw) != nil {
		return nil
	}
	found, _ := matchWiredHooks(wiredCommands(raw, w), w.Hooks)
	return found
}

func listWithin(command, dir string) ([]hooktrust.Hook, error) {
	ctx, cancel := context.WithTimeout(context.Background(), hookTrustTimeout)
	defer cancel()
	return listHarnessHooks(ctx, command, dir)
}
