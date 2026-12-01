// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package execwrap

import "strconv"

// treeFlags are the tree options that keep the output a drawn tree of names:
// hidden entries (-a), directories only (-d), a type mark (-F), directories
// first, the .gitignore filter, and a depth (-L N) or pattern (-I PAT, -P
// PAT) given as the next word. Every other option is refused: -o writes a
// file, -H, -X and -J change the format, -f, -i, -p, -s, -h, -D and -C change
// each line, --fromfile reads a listing.
var treeFlags = map[string]bool{"-a": true, "-d": true, "-F": true, "--dirsfirst": true, "--gitignore": true}

// treeValueFlags take the next word as their value.
var treeValueFlags = map[string]bool{"-L": true, "-I": true, "-P": true}

// treePlainForm accepts the flags above and at most one directory operand.
func treePlainForm(args []string) bool {
	operands := 0
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case treeFlags[a]:
		case treeValueFlags[a]:
			if i+1 >= len(args) || args[i+1] == "" || args[i+1][0] == '-' {
				return false
			}
			if a == "-L" {
				if n, err := strconv.Atoi(args[i+1]); err != nil || n < 1 {
					return false
				}
			}
			i++
		case a == "" || a[0] == '-':
			return false
		default:
			operands++
		}
	}
	return operands <= 1
}
