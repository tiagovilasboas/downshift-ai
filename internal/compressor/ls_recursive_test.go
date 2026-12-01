// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor_test

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/tiagovilasboas/downshift-ai/internal/compressor"
)

// compactLsRecursive is the wrapper's call for an ls -R run that exited 0.
func compactLsRecursive(in string) (string, bool) {
	r := compressor.CompressCommandOutput([]byte(in), compressor.FormatLsRecursive, 0)
	return string(r.Output), r.Applied
}

func TestCompressLsRecursive(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"bsd form, first block without header",
			"alpha_one.go\nalpha_one_test.go\nalpha_two.go\nreadme.md\nsub\n\n./sub:\nbeta.go\nbeta_test.go\n",
			"alpha_{one.go,one_test.go,two.go} readme.md sub\n./sub:\nbeta{.go,_test.go}\n"},
		{"gnu form, every block has a header; empty directory keeps its header",
			"src:\nempty\nmain.go\nmain_test.go\n\nsrc/empty:\n\nsrc/more:\nnotes.txt\n",
			"src:\nempty main{.go,_test.go}\nsrc/empty:\nsrc/more:\nnotes.txt\n"},
		{"-a drops . and ..",
			".:\n.\n..\n.hidden\nlib_alpha.go\nlib_alpha_test.go\n\n./x:\n.\n..\n",
			".:\n.hidden lib_alpha{.go,_test.go}\n./x:\n"},
		{"odd names are quoted and never grouped",
			"d:\nmy file.txt\nodd{a}.go\nlist,csv\nport:\nplain_alpha_one.go\nplain_alpha_two.go\nplain_alpha_three.go\n",
			"d:\n'my file.txt' 'odd{a}.go' 'list,csv' 'port:' plain_alpha_{one.go,two.go,three.go}\n"},
		{"several operands: files first, then each directory",
			"notes.md\n\ndocs:\nguide_install.md\nguide_usage.md\n\nsrc:\nmain.go\n",
			"notes.md\ndocs:\nguide_{install.md,usage.md}\nsrc:\nmain.go\n"},
		{"-lR keeps the condensed long rows",
			"total 16\ndrwxr-xr-x  3 user  staff    96 Jan  2 10:00 sub\n-rw-r--r--  1 user  staff  1234 Jan  2 10:00 main.go\n\n./sub:\ntotal 8\n-rw-r--r--  1 user  staff    56 Jan  2 10:00 x.go\n\n./empty:\ntotal 0\n",
			"  96 Jan  2 10:00 sub/\n1234 Jan  2 10:00 main.go\n./sub:\n56 Jan  2 10:00 x.go\n./empty:\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, ok := compactLsRecursive(tc.in)
			if !ok || out != tc.want {
				t.Fatalf("ok=%v\ngot:\n%s\nwant:\n%s", ok, out, tc.want)
			}
		})
	}
}

func TestCompressLsRecursiveStaysRaw(t *testing.T) {
	cases := map[string]string{
		"single quote in a name":        "d:\nit's.txt\nmore_one.go\nmore_one_test.go\n",
		"block without header":          "a_one.go\na_one_test.go\n\nb_one.go\nb_one_test.go\n",
		"blank line inside a block":     "d:\na_one.go\n\n\na_one_test.go\n",
		"mixed long rows and names":     "d:\n-rw-r--r--  1 user  staff  1234 Jan  2 10:00 main.go\nplain_name.go\n",
		"long row name ends in a colon": "d:\n-rw-r--r--  1 user  staff  1234 Jan  2 10:00 port:\n",
		"carriage return":               "d:\r\nab_one.go\r\nab_one_test.go\r\n",
		"nothing to gain":               "a\nb\n",
		"empty":                         "",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			out, ok := compactLsRecursive(in)
			if ok || out != in {
				t.Fatalf("compacted:\n%s", out)
			}
		})
	}
}

// decodeLsRecursive reads the view back into one entry per header and name.
func decodeLsRecursive(out string) []string {
	var got []string
	header := ""
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if strings.HasSuffix(line, ":") {
			header = line
			got = append(got, header)
			continue
		}
		for rest := line; rest != ""; {
			var tok string
			if rest[0] == '\'' {
				end := strings.IndexByte(rest[1:], '\'') + 1
				tok, rest = rest[1:end], strings.TrimPrefix(rest[end+1:], " ")
				got = append(got, header+"/"+tok)
				continue
			}
			tok, rest, _ = strings.Cut(rest, " ")
			pre, group, braced := strings.Cut(tok, "{")
			if !braced {
				got = append(got, header+"/"+tok)
				continue
			}
			for _, r := range strings.Split(strings.TrimSuffix(group, "}"), ",") {
				got = append(got, header+"/"+pre+r)
			}
		}
	}
	return got
}

// rawLsRecursive is the same entries read from ls -R output.
func rawLsRecursive(in string) []string {
	var want []string
	for k, block := range strings.Split(strings.TrimSuffix(in, "\n"), "\n\n") {
		lines := strings.Split(block, "\n")
		header := ""
		if k > 0 || strings.HasSuffix(lines[0], ":") {
			header, lines = lines[0], lines[1:]
			want = append(want, header)
		}
		for _, n := range lines {
			if n != "." && n != ".." {
				want = append(want, header+"/"+n)
			}
		}
	}
	return want
}

func TestCompressLsRecursiveRoundTrip(t *testing.T) {
	var b strings.Builder
	for d := 0; d < 40; d++ {
		if d > 0 {
			fmt.Fprintf(&b, "\n./pkg_%02d:\n", d)
		}
		for f := 0; f < 60; f++ {
			fmt.Fprintf(&b, "handler_%02d_%s.go\n", f/3, []string{"a", "b", "c_test"}[f%3])
		}
		b.WriteString("Read Me.txt\nweird{x}\nab\nabc\nabcd\nabcd.go\n")
	}
	inputs := []string{b.String(),
		"alpha_one.go\nalpha_one_test.go\n\n./sub:\nbeta.go\nbeta_test.go\n\n./sub/empty:\n",
	}
	for i, in := range inputs {
		out, ok := compactLsRecursive(in)
		if !ok {
			t.Fatalf("input %d not compacted", i)
		}
		if got, want := decodeLsRecursive(out), rawLsRecursive(in); !reflect.DeepEqual(got, want) {
			t.Fatalf("input %d: decoded %d entries, want %d\n%s", i, len(got), len(want), out)
		}
	}
}

// reLsLongName reads the name of one ls -l row.
var reLsLongName = regexp.MustCompile(`^[-bcdlpsDCMnP?]\S{9,10}\s+\d+\s+\S+\s+\S+\s+\S+\s+\S+\s+\S+\s+\S+ (.+)$`)

// lsRecursiveInvariant: every header and every name survives. Names under a
// header are decoded from the brace form; a -lR row keeps its name at the end
// of its own line.
func lsRecursiveInvariant(in, out []byte) []string {
	var lost []string
	if !strings.HasPrefix(string(in), "total ") && !strings.Contains(string(in), "\ntotal ") {
		got, want := decodeLsRecursive(string(out)), rawLsRecursive(string(in))
		if !reflect.DeepEqual(got, want) {
			lost = append(lost, fmt.Sprintf("decoded %d entries, want %d", len(got), len(want)))
		}
		return lost
	}
	outLines := strings.Split(string(out), "\n")
	for _, l := range strings.Split(string(in), "\n") {
		want := l
		if m := reLsLongName.FindStringSubmatch(l); m != nil {
			want = m[1]
		} else if l == "" || strings.HasPrefix(l, "total ") {
			continue
		}
		found := false
		for _, o := range outLines {
			if o == want || strings.HasSuffix(o, " "+want) || strings.HasSuffix(o, " "+want+"/") {
				found = true
				break
			}
		}
		if !found {
			lost = append(lost, l)
		}
	}
	return lost
}
