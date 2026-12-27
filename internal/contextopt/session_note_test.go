// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package contextopt

import (
	"errors"
	"testing"
)

func TestSessionNoteEnabled(t *testing.T) {
	broken := errors.New("broken")
	for _, c := range []struct {
		file bool
		err  error
		env  string
		want bool
	}{
		{false, nil, "", false}, {true, nil, "", true}, {true, broken, "", false},
		{false, nil, "1", true}, {true, nil, "0", false}, {false, nil, "yes", false},
	} {
		if got := SessionNoteEnabled(Config{SessionNote: c.file}, c.err, c.env); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}
