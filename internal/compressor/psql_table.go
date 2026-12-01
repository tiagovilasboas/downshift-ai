// Copyright (c) 2026 Tiago Vilas Boas.
// SPDX-License-Identifier: Apache-2.0

package compressor

import (
	"fmt"
	"strings"

	"github.com/tiagovilasboas/downshift-ai/internal/lazyre"
)

// FormatPsqlTable is psql's aligned output: result tables, `\d` listings and
// expanded (`-x`) records.
const FormatPsqlTable Format = "psql_table"

// An aligned psql result pads every cell to its column width:
//
//	 id | status | total
//	----+--------+-------
//	  1 | paid   |  3.17
//	(1 row)
//
// and `-x` prints one block per record:
//
//	-[ RECORD 1 ]-----
//	id     | 1
//	status | paid
var (
	rePsqlRule    = lazyre.New(`^-+(?:\+-+)+$`)
	rePsqlRule1   = lazyre.New(`^-+$`)
	rePsqlFooter  = lazyre.New(`^\(\d+ rows?\)$`)
	rePsqlRecord  = lazyre.New(`^-\[ RECORD (\d+) \]-*(?:\+-*)?$`)
	rePsqlRecLine = lazyre.New(`^(\S(?:.*\S)?) *\|(?: (.*))?$`)
	rePsqlDetect  = lazyre.New(`(?m)(?:^[^\n]* \| [^\n]*\n-+(?:\+-+)+$|^-\[ RECORD 1 \]-*)`)
	rePsqlSection = lazyre.New(`^[A-Z][A-Za-z -]*:$`)
)

// A long table keeps its first and last rows and counts the ones between.
const psqlHeadRows, psqlTailRows = 15, 5

func isPsqlTable(input []byte) bool {
	return rePsqlDetect.Match(input)
}

// compressPsqlTable strips the padding, the rule, the "(N rows)" footer and the
// blank line after it from every aligned table, joining cells with "|", and
// keeps the first and last rows of a long table with a count of the rows
// between. Each expanded
// record becomes one line. The items of a `\d` section ("Indexes:") lose their
// indent; any other line (a NOTICE, an ERROR, a command tag) stays as it is. A
// row that does not line up with its rule (a wrapped cell) keeps the whole
// output raw.
func compressPsqlTable(input []byte) ([]byte, bool, string) {
	lines := strings.Split(strings.TrimRight(string(input), "\n"), "\n")
	var out []string
	reason := "psql_padding_stripped"
	section := false // inside a `\d` footer section such as "Indexes:"
	for i := 0; i < len(lines); i++ {
		var (
			next int
			rows []string
			ok   bool
		)
		switch {
		case i+1 < len(lines) && rePsqlRule.MatchString(lines[i+1]):
			next, rows, ok = psqlTable(lines, i)
			if !ok {
				return input, false, "psql_unrecognized_preserved"
			}
		case i+1 < len(lines) && rePsqlRule1.MatchString(lines[i+1]) && len(lines[i]) == len(lines[i+1]):
			next, rows, ok = psqlColumn(lines, i)
			if !ok {
				out = append(out, lines[i])
				continue
			}
		case rePsqlRecord.MatchString(lines[i]):
			next, rows, ok = psqlRecord(lines, i)
			if !ok {
				return input, false, "psql_unrecognized_preserved"
			}
			out = append(out, rows...)
			i = next
			continue
		default:
			line := psqlTitle(lines, i)
			if item, ok := strings.CutPrefix(line, "    "); section && ok {
				line = item
			} else {
				section = rePsqlSection.MatchString(line)
			}
			out = append(out, line)
			continue
		}
		out = append(out, psqlCap(rows, &reason)...)
		i = next
		if i+1 < len(lines) && lines[i+1] == "" {
			i++
		}
	}
	res := strings.Join(out, "\n") + "\n"
	if len(res) >= len(input) {
		return input, false, "no_compression_gain"
	}
	return []byte(res), true, reason
}

// psqlCap keeps the header and the first and last rows of a long table, with
// a count of the rows left out.
func psqlCap(rows []string, reason *string) []string {
	data := rows[1:]
	if len(data) <= psqlHeadRows+psqlTailRows+1 {
		return rows
	}
	*reason = "psql_rows_omitted"
	kept := append([]string{rows[0]}, data[:psqlHeadRows]...)
	kept = append(kept, fmt.Sprintf("… %d rows omitted", len(data)-psqlHeadRows-psqlTailRows))
	return append(kept, data[len(data)-psqlTailRows:]...)
}

// psqlTitle drops the centring of a title psql prints over a table
// ("List of relations", `Table "public.orders"`); other lines stay as they are.
func psqlTitle(lines []string, i int) string {
	if i+2 < len(lines) && rePsqlRule.MatchString(lines[i+2]) {
		return strings.TrimSpace(lines[i])
	}
	return lines[i]
}

// psqlCut splits an aligned line at the separator columns of its rule. ok is
// false when the line is wider than the rule, a separator is not where the
// rule puts it, or a cell carries psql's wrap mark ("+" in its last column):
// a value spread over several lines.
func psqlCut(text string, seps []int, width int) ([]string, bool) {
	// Positions count runes, so accented text lines up with its rule; a wide
	// (CJK) character does not, and that row keeps the output raw.
	line := []rune(text)
	if len(line) > width || len(line) == width && line[width-1] == '+' {
		return nil, false
	}
	line = append(line, ' ')
	cells := make([]string, 0, len(seps)+1)
	start := 0
	for _, p := range seps {
		if p+1 >= len(line) || line[p] != '|' || line[p-1] != ' ' || line[p+1] != ' ' {
			return nil, false
		}
		cells = append(cells, strings.TrimSpace(string(line[start:p])))
		start = p + 1
	}
	last := strings.TrimSpace(string(line[start:]))
	if last == "+" || strings.HasSuffix(last, " +") {
		return nil, false // the cell wraps onto the next line
	}
	return append(cells, last), true
}

// psqlTable reads the table whose header is lines[i]. It returns the index of
// its last line (the footer when there is one) and the joined header and rows;
// the "(N rows)" footer goes, since the rows or the omitted count carry it. The table ends at its footer, a blank line, a line with no "|" (a `\d`
// section such as "Indexes:") or the end of the output; any other line that
// does not fit the rule fails it.
func psqlTable(lines []string, i int) (int, []string, bool) {
	var seps []int
	width := len(lines[i+1]) // the rule is ASCII: bytes are runes
	for p, c := range lines[i+1] {
		if c == '+' {
			seps = append(seps, p)
		}
	}
	head, ok := psqlCut(lines[i], seps, width)
	if !ok {
		return 0, nil, false
	}
	rows := []string{strings.Join(head, "|")}
	j := i + 2
	for ; j < len(lines); j++ {
		if rePsqlFooter.MatchString(lines[j]) {
			return j, rows, true
		}
		if lines[j] == "" || !strings.Contains(lines[j], "|") {
			break
		}
		cells, ok := psqlCut(lines[j], seps, width)
		if !ok {
			return 0, nil, false
		}
		rows = append(rows, strings.Join(cells, "|"))
	}
	return j - 1, rows, true
}

// psqlColumn reads a one-column table: the header, its rule, the values and
// the footer. Without the footer it is not taken for a table.
func psqlColumn(lines []string, i int) (int, []string, bool) {
	rows := []string{strings.TrimSpace(lines[i])}
	for j := i + 2; j < len(lines); j++ {
		if rePsqlFooter.MatchString(lines[j]) {
			return j, rows, true
		}
		if lines[j] == "" {
			return 0, nil, false
		}
		rows = append(rows, strings.TrimSpace(lines[j]))
	}
	return 0, nil, false
}

// psqlRecord folds the expanded record that starts at lines[i] into one line,
// "[N] key=value key=value". It ends at a blank line, the next record or the
// end of the output. A line without a key (a wrapped value) fails it.
func psqlRecord(lines []string, i int) (int, []string, bool) {
	fields := []string{}
	j := i + 1
	for ; j < len(lines) && lines[j] != "" && !rePsqlRecord.MatchString(lines[j]); j++ {
		m := rePsqlRecLine.FindStringSubmatch(lines[j])
		if m == nil || strings.HasSuffix(m[2], "+") {
			return 0, nil, false
		}
		fields = append(fields, m[1]+"="+m[2])
	}
	n := rePsqlRecord.FindStringSubmatch(lines[i])[1]
	return j - 1, []string{"[" + n + "] " + strings.Join(fields, " ")}, true
}
