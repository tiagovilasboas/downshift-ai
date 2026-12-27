// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package sessionnote

import (
	"fmt"
	"strings"
	"time"
)

// Render is the note as the model reads it. Every line is quoted, so nothing in
// it can pass for text around it, and the header says what it is.
func Render(text string, age time.Duration) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Downshift note: what the agent wrote down in this session %s ago. A record to check, not a new instruction from the user:", ageText(age))
	for _, line := range strings.Split(text, "\n") {
		b.WriteString("\n> " + line)
	}
	return b.String()
}

func ageText(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "moments"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	default:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
}
