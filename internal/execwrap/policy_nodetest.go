// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

// nodeTestArgs reads `node --test [PATH...]`: the built-in runner with only
// file or directory operands. Any other flag (--eval, --require, --import,
// --watch, --test-reporter, --experimental-*) or a second node option keeps
// the command unwrapped, since a flag could run code the agent did not name
// or change the report format the compactor reads.
func nodeTestArgs(argv []string) bool {
	if len(argv) < 2 || argv[0] != "node" || argv[1] != "--test" {
		return false
	}
	for _, p := range argv[2:] {
		if !plainFileOperand(p) {
			return false
		}
	}
	return true
}

// FamilyNodeTest is `node --test [PATH...]`.
const FamilyNodeTest Family = "node-test"
