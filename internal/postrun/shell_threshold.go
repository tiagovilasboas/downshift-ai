// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package postrun

import "github.com/tiagovilasboas/downshift-ai/internal/execwrap"

// shellThreshold is the size above which the balanced cut applies to the
// output of a shell command. A configured size wins. Otherwise the kind of
// output decides (search, git and listing sooner, file reads later); a failed
// run keeps the default, and so does a lookup that already fits a head/tail
// limit the agent chose, because those rows are what it asked for.
func shellThreshold(o Options, command, output string, exit int) int {
	if o.BalanceThreshold > 0 || exit != 0 {
		return balanceThreshold(o)
	}
	kind := execwrap.OutputKindOf(command)
	if kind == execwrap.OutputLookup && execwrap.WithinRequestedLimit(command, []byte(output)) {
		return balanceThreshold(o)
	}
	return kind.PostRunThreshold()
}
