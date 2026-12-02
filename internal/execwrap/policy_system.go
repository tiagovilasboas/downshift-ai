// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import (
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// ════════════════════════════════════════════════════════════════════════════
// DOMAIN: system inspection — ps, du, df (read-only)
// ════════════════════════════════════════════════════════════════════════════

// System inspection families. Each reads process or disk state and writes
// nothing. Only the forms below wrap; any other option is refused, so an
// output shape the compressor does not know never runs through compact.
const (
	FamilyPs Family = "ps"
	FamilyDu Family = "du"
	FamilyDf Family = "df"
	// FamilyEnv is a bare `env` or `printenv`: the variable listing, its
	// secrets redacted (FormatEnvList).
	FamilyEnv Family = "env"
)

var (
	// rePsFields is a -o field list: lower-case names (pid, %cpu, args), no
	// "=header" rename.
	rePsFields = lazyre.New(`^[a-z%]+(?:,[a-z%]+)*$`)
	// rePsPids is a -p list of process ids.
	rePsPids = lazyre.New(`^\d+(?:,\d+)*$`)
	// rePsUsers is a -u list of user names or ids.
	rePsUsers = lazyre.New(`^[A-Za-z0-9_][A-Za-z0-9._-]*(?:,[A-Za-z0-9_][A-Za-z0-9._-]*)*$`)
)

// rowCutFamilies drop rows of a long table: a pipe stage after them (`ps aux
// | grep node`, `du -h | sort -h`, `| head`, `| wc -l`) would read a different
// table than the user asked for, so decideCompound refuses any pipe after
// them. df keeps every row, and only a filter stage (cut -c) is refused.
// env is listed too: a filter after it would read redacted, shortened values.
var rowCutFamilies = map[Family]bool{FamilyPs: true, FamilyDu: true, FamilyEnv: true}

// psValueFlags take one value word, checked by their pattern.
var psValueFlags = map[string]*lazyre.Regexp{
	"-o": rePsFields, "-eo": rePsFields, "-p": rePsPids, "-u": rePsUsers,
}

// inspectFamily names the ps, du, df or env family of argv, or FamilyNone.
func inspectFamily(argv []string) Family {
	switch argv[0] {
	case "env", "printenv":
		if len(argv) == 1 {
			return FamilyEnv
		}
	case "ps":
		if psForm(argv[1:]) {
			return FamilyPs
		}
	case "du":
		if duForm(argv[1:]) {
			return FamilyDu
		}
	case "df":
		if dfForm(argv[1:]) {
			return FamilyDf
		}
	}
	return FamilyNone
}

// psForm accepts `ps aux` alone, or any mix of -e, -f, -ef, -A, -o FIELDS,
// -eo FIELDS, -p PIDS and -u USERS. Width (-w), threads, environment (e, -E)
// and every other option change the table the compressor reads: refused.
func psForm(args []string) bool {
	if len(args) == 1 && args[0] == "aux" {
		return true
	}
	if len(args) == 0 {
		return false
	}
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-e" || a == "-f" || a == "-ef" || a == "-A":
		case psValueFlags[a] != nil:
			if i+1 >= len(args) || !psValueFlags[a].MatchString(args[i+1]) {
				return false
			}
			i++
		default:
			return false
		}
	}
	return true
}

// duForm accepts -h, -s, -c, -k (alone or joined: -sh), -d N or -dN, and
// path operands. Every other option (-a, -x, -L, --exclude, -B) is refused.
func duForm(args []string) bool {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-d":
			if i+1 >= len(args) || !smallNumber(args[i+1]) {
				return false
			}
			i++
		case strings.HasPrefix(a, "-d") && len(a) > 2:
			if !smallNumber(a[2:]) {
				return false
			}
		case strings.HasPrefix(a, "-"):
			if !flagCluster(a, "hsck") {
				return false
			}
		}
	}
	return true
}

// dfForm accepts -h and -k (alone or joined) and path operands.
func dfForm(args []string) bool {
	for _, a := range args {
		if strings.HasPrefix(a, "-") && !flagCluster(a, "hk") {
			return false
		}
	}
	return true
}

// flagCluster reports whether a is one dash and one or more of the letters.
func flagCluster(a, letters string) bool {
	return len(a) > 1 && a[0] == '-' && strings.Trim(a[1:], letters) == ""
}
