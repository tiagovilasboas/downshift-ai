// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"

	"github.com/tiagovilasboas/downshift-ai/internal/models"
)

// providersEnvelopeBytes is the fixed part of a providers result around the
// model list: the hint text, the agent prefix, the session summary and the
// JSON envelope. An estimate, rounded up.
const providersEnvelopeBytes = 400

// providersResultBytes estimates one `providers` result for harness: the
// detected model list as the tool serialises it, plus the fixed envelope. The
// server logs no size, so this is computed from the same resolver. 0 when the
// harness or its models cannot be resolved.
func providersResultBytes(harness string) int {
	md, ok := any(catalogLoader()).(models.Metadata)
	if !ok {
		return 0
	}
	list, err := mcpModels{md: md}.Available(context.Background(), harness)
	if err != nil {
		return 0
	}
	b, err := json.Marshal(list)
	if err != nil {
		return 0
	}
	return len(b) + providersEnvelopeBytes
}
