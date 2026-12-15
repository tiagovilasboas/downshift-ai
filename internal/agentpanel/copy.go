// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package agentpanel

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
	"github.com/tiagovilasboas/downshift-ai/mods"
)

// The copy is the Claude Code mod's own strings (embedded with the mod), so
// both harnesses read the same text: hooks/shared/i18n/{en,pt}.ts.
const copyDir = mods.Agents + "/hooks/shared/i18n"

var (
	entryLine   = lazyre.New(`(?m)^\s*'([\w.-]+)':\s*'((?:[^'\\]|\\.)*)',?\s*$`)
	placeholder = lazyre.New(`\{(\w+)\}`)
	tablesOnce  sync.Once
	tables      map[string]map[string]string
)

func loadTables() {
	tables = map[string]map[string]string{}
	for _, lang := range []string{"en", "pt"} {
		t := map[string]string{}
		raw, err := fs.ReadFile(mods.FS, copyDir+"/"+lang+".ts")
		if err == nil {
			for _, m := range entryLine.FindAllStringSubmatch(string(raw), -1) {
				t[m[1]] = strings.ReplaceAll(m[2], `\'`, `'`)
			}
		}
		tables[lang] = t
	}
}

// Language is language.ts without the Claude Code setting: LC_ALL, then
// LC_MESSAGES, then LANG. A value starting with pt (or "portug…") is
// Portuguese; anything else, or nothing set, is English.
func Language() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
		if v == "" || v == "c" || v == "posix" {
			continue
		}
		if strings.HasPrefix(v, "pt") || strings.HasPrefix(v, "portug") {
			return "pt"
		}
		return "en"
	}
	return "en"
}

// Speaker renders the copy in one language.
type Speaker struct{ Lang string }

// T is i18n.ts t: the key's text with {name} filled; English when the
// language lacks it; the key itself when neither has it.
func (s Speaker) T(key string, values ...any) string {
	tablesOnce.Do(loadTables)
	text, ok := tables[s.Lang][key]
	if !ok {
		if text, ok = tables["en"][key]; !ok {
			text = key
		}
	}
	vals := map[string]string{}
	for i := 0; i+1 < len(values); i += 2 {
		vals[fmt.Sprint(values[i])] = fmt.Sprint(values[i+1])
	}
	return placeholder.ReplaceAllStringFunc(text, func(m string) string {
		if v, ok := vals[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	})
}

// TN is i18n.ts tn: the _one or _other form of key for n.
func (s Speaker) TN(key string, n int, values ...any) string {
	form := "_other"
	if n == 1 {
		form = "_one"
	}
	return s.T(key+form, append([]any{"n", n}, values...)...)
}

// Decimal formats n with places decimals, a comma in Portuguese.
func (s Speaker) Decimal(n float64, places int) string {
	out := fmt.Sprintf("%.*f", places, n)
	if s.Lang == "pt" {
		out = strings.Replace(out, ".", ",", 1)
	}
	return out
}

// Tokens is i18n.ts compact: 14.4k or 14,4 mil.
func (s Speaker) Tokens(n int64) string {
	k, m := "k", "M"
	if s.Lang == "pt" {
		k, m = " mil", " mi"
	}
	switch {
	case n >= 999_950:
		return s.Decimal(float64(n)/1_000_000, 1) + m
	case n >= 1_000:
		return s.Decimal(float64(n)/1_000, 1) + k
	}
	return fmt.Sprint(n)
}

// ModelName is format.ts modelName: claude-sonnet-5-5 reads sonnet-5-5.
func (s Speaker) ModelName(id string) string {
	if id == "" || id == "unknown" {
		return s.T("model.unknown")
	}
	id = strings.TrimPrefix(id, "claude-")
	if i := strings.LastIndexByte(id, '-'); i >= 0 && len(id)-i == 9 && isDigits(id[i+1:]) {
		id = id[:i]
	}
	return id
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}
