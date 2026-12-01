// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"
	"testing"
)

func TestCompressPsqlTable(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"table", " id | status | total \n----+--------+-------\n  1 | paid   |  3.17\n  2 | new    | 12.00\n(2 rows)\n\n",
			"id|status|total\n1|paid|3.17\n2|new|12.00\n"},
		{"empty cell and error kept", " id | note \n----+------\n  1 | \n(1 row)\n\nUPDATE 4\npsql:x.sql:5: ERROR:  division by zero\n",
			"id|note\n1|\nUPDATE 4\npsql:x.sql:5: ERROR:  division by zero\n"},
		{"accented", " city      | uf \n-----------+----\n São Paulo | SP\n Goiânia   | GO\n(2 rows)\n",
			"city|uf\nSão Paulo|SP\nGoiânia|GO\n"},
		{"one column", " count \n-------\n   200\n(1 row)\n\n status | n \n--------+---\n new    | 5\n(1 row)\n\n",
			"count\n200\nstatus|n\nnew|5\n"},
		{"describe", "          Table \"public.t\"\n Column |  Type   \n--------+---------\n id     | integer\nIndexes:\n    \"t_pkey\" PRIMARY KEY, btree (id)\n\n",
			"Table \"public.t\"\nColumn|Type\nid|integer\nIndexes:\n\"t_pkey\" PRIMARY KEY, btree (id)\n"},
		{"expanded", "-[ RECORD 1 ]---------\nid      | 1\nname    | Ann\nnote    |\n-[ RECORD 2 ]---------\nid      | 2\nname    | Bob\nnote    | vip\n\n",
			"[1] id=1 name=Ann note=\n[2] id=2 name=Bob note=vip\n"},
		{"indent outside a section", " a | b \n---+---\n 1 | 2\n(1 row)\n\nNOTICE:  done\n    kept as is\n",
			"a|b\n1|2\nNOTICE:  done\n    kept as is\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ok, why := compressPsqlTable([]byte(c.in))
			if !ok || string(out) != c.want {
				t.Fatalf("ok=%v (%s)\n%s\nwant:\n%s", ok, why, out, c.want)
			}
		})
	}
}

func TestCompressPsqlTableCapsLongTables(t *testing.T) {
	var b strings.Builder
	b.WriteString(" id | name     \n----+----------\n")
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&b, " %3d | name %03d\n", i, i)
	}
	b.WriteString("(100 rows)\n\n")
	out, ok, why := compressPsqlTable([]byte(strings.Replace(b.String(), " id | name     \n----+----------", "  id | name     \n-----+----------", 1)))
	if !ok || why != "psql_rows_omitted" {
		t.Fatalf("ok=%v (%s)\n%s", ok, why, out)
	}
	s := string(out)
	for _, want := range []string{"id|name\n1|name 001\n", "15|name 015\n… 80 rows omitted\n96|name 096\n", "100|name 100\n"} {
		if !strings.Contains(s, want) {
			t.Fatalf("missing %q in\n%s", want, s)
		}
	}
}

// A cell that wraps, a row off the rule or a broken record keeps the output raw.
func TestCompressPsqlTableStaysRaw(t *testing.T) {
	for _, in := range []string{
		" id | note \n----+------\n  1 | a   +\n    | b\n(1 row)\n",
		" id | note | x \n----+------+---\n  1 | a   +| y\n    | b    | \n(1 row)\n",
		" id | note \n----+------\n  1 |note|x\n(1 row)\n",
		"-[ RECORD 1 ]---\nid   | 1\nnote | a +\n     | b\n",
	} {
		if out, ok, _ := compressPsqlTable([]byte(in)); ok {
			t.Fatalf("compacted %q:\n%s", in, out)
		}
	}
}
