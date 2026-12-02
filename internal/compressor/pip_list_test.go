// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

func TestCompressPipList(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"list",
			"Package            Version\n------------------ ---------\ncertifi            2024.8.30\ncharset-normalizer 3.4.0\nidna               3.10\nrequests           2.32.3\n",
			"certifi 2024.8.30\ncharset-normalizer 3.4.0\nidna 3.10\nrequests 2.32.3\n"},
		{"outdated",
			"Package            Version Latest Type\n------------------ ------- ------ -----\ncharset-normalizer 3.3.0   3.4.0  wheel\nrequests           2.31.0  2.32.3 wheel\n",
			"Package Version Latest Type\ncharset-normalizer 3.3.0 3.4.0 wheel\nrequests 2.31.0 2.32.3 wheel\n"},
	}
	for _, c := range cases {
		r := compressor.CompressCommandOutput([]byte(c.in), compressor.FormatPipList, 0)
		if !r.Applied || string(r.Output) != c.want {
			t.Errorf("%s: applied=%v reason=%q\n got: %q\nwant: %q", c.name, r.Applied, r.Reason, r.Output, c.want)
		}
		if r.Applied && !compressor.IsLosslessReason(r.Reason) {
			t.Errorf("%s: reason %q must be lossless", c.name, r.Reason)
		}
	}
}

func TestCompressPipListStaysRaw(t *testing.T) {
	for name, in := range map[string]string{
		"editable column": "Package Version Editable project location\n------- ------- -------------------------\nmypkg   0.1.0   /work/my pkg\n",
		"json":            "[{\"name\": \"requests\", \"version\": \"2.32.3\"}]\n",
		"stray line":      "Package  Version\n-------- -------\nrequests 2.32.3\nWARNING: something\n",
		"sync output":     "Resolved 3 packages in 10ms\nAudited 3 packages in 0.1ms\n",
		"failed exit":     "Package  Version\n-------- -------\nrequests 2.32.3\n",
	} {
		exit := 0
		if name == "failed exit" {
			exit = 1
		}
		r := compressor.CompressCommandOutput([]byte(in), compressor.FormatPipList, exit)
		if r.Applied || string(r.Output) != in {
			t.Errorf("%s: want raw, got applied=%v %q", name, r.Applied, r.Output)
		}
	}
}
