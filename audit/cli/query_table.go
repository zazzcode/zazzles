package cli

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// writeTable prints the lines as space-padded tables with a header row. Consecutive lines of
// one shape share a table; a blank line separates tables. summary prints one row per field.
// Every cell has control characters and terminal sequences removed.
func writeTable(w io.Writer, sub string, lines []outLine) error {
	var out strings.Builder
	if sub == "summary" && len(lines) == 1 {
		var rows [][]string
		for _, e := range lines[0].obj {
			rows = append(rows, []string{e.key, cell(e.value)})
		}
		writeRows(&out, []string{"FIELD", "VALUE"}, rows)
		_, err := io.WriteString(w, out.String())
		return err
	}
	for start := 0; start < len(lines); {
		end := start + 1
		for end < len(lines) && sameShape(lines[start], lines[end]) {
			end++
		}
		columns := tableColumns(sub, lines[start])
		var rows [][]string
		for _, line := range lines[start:end] {
			cells := cellsOf(line)
			row := make([]string, len(columns))
			for i, column := range columns {
				row[i] = cell(cells.get(column))
			}
			rows = append(rows, row)
		}
		header := make([]string, len(columns))
		for i, column := range columns {
			header[i] = strings.ToUpper(column)
		}
		if start > 0 {
			out.WriteString("\n")
		}
		writeRows(&out, header, rows)
		start = end
	}
	_, err := io.WriteString(w, out.String())
	return err
}

// queryColumns are the fixed column sets of the table format, by subcommand and by the first
// field of a line; the record table of deps and dep has its own.
var queryColumns = map[string][]string{
	"dep copy":          {"copy", "name", "version", "scope", "band", "disposition", "by", "reason", "shared_with"},
	"copy copy":         {"copy", "name", "version", "scope", "locator", "vendored_in", "disposition", "by", "reason", "controllers", "advisories", "dependents", "next_steps"},
	"why copy":          {"copy", "roots", "shortest", "controllers", "vendored_in"},
	"advisories id":     {"id", "package", "versions", "band", "band_source", "epss", "kev", "affected", "fixed", "symbols", "copies", "aliases", "url"},
	"release evaluator": {"evaluator"},
	"release copy":      {"copy", "package", "action", "at", "result", "reason", "blocking"},
	"validate file":     {"file", "schema", "mode", "result", "line", "reason", "error"},
}

var recordColumns = []string{"#", "ID", "ACTION", "TARGET", "ALONE", "CLEARS", "LEAVES", "OPEN", "FLAGS"}

// tableColumns names the columns of a run of lines; a shape without a fixed set prints its
// own fields in order.
func tableColumns(sub string, line outLine) []string {
	if line.raw != nil {
		return recordColumns
	}
	first := ""
	if len(line.obj) > 0 {
		first = line.obj[0].key
	}
	if sub == "residual" && first != "more" {
		return []string{first, "copies", "shared", "by_band", "by_reason", "scope", "route", "routes"}
	}
	if columns, fixed := queryColumns[sub+" "+first]; fixed {
		return columns
	}
	var columns []string
	for _, e := range line.obj {
		columns = append(columns, e.key)
	}
	return columns
}

func cellsOf(line outLine) object {
	if line.raw != nil {
		return line.table
	}
	return line.obj
}

// sameShape groups stored records together, and objects whose first key is the same.
func sameShape(a, b outLine) bool {
	if (a.raw != nil) != (b.raw != nil) {
		return false
	}
	ca, cb := cellsOf(a), cellsOf(b)
	return len(ca) > 0 && len(cb) > 0 && ca[0].key == cb[0].key
}

func writeRows(out *strings.Builder, header []string, rows [][]string) {
	widths := make([]int, len(header))
	for _, row := range append([][]string{header}, rows...) {
		for i, value := range row {
			widths[i] = max(widths[i], len([]rune(value)))
		}
	}
	for _, row := range append([][]string{header}, rows...) {
		var line strings.Builder
		for i, value := range row {
			if i > 0 {
				line.WriteString("  ")
			}
			line.WriteString(value)
			if i < len(row)-1 {
				line.WriteString(strings.Repeat(" ", widths[i]-len([]rune(value))))
			}
		}
		out.WriteString(strings.TrimRight(line.String(), " "))
		out.WriteString("\n")
	}
}

// cell renders one value for a table: lists joined by commas, objects as key=value pairs, and
// text with control characters removed.
func cell(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return cleanCell(v)
	case int:
		return strconv.Itoa(v)
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case []string:
		parts := make([]string, len(v))
		for i, s := range v {
			parts[i] = cleanCell(s)
		}
		return strings.Join(parts, ",")
	case object:
		parts := make([]string, len(v))
		for i, e := range v {
			parts[i] = cleanCell(e.key) + "=" + cell(e.value)
		}
		return strings.Join(parts, " ")
	case []object:
		parts := make([]string, len(v))
		for i, o := range v {
			parts[i] = cell(o)
		}
		return strings.Join(parts, "; ")
	}
	return cleanCell(fmt.Sprint(value))
}

// c1Codes are the C1 forms of terminal sequences: CSI (U+009B) with its parameters and final
// byte, and OSC (U+009D) up to BEL or ST (U+009C).
var c1Codes = regexp.MustCompile("\u009b[0-?]*[ -/]*[@-~]|\u009d[^\u0007\u009c\x1b]*(?:\u0007|\u009c|\x1b\\\\)?")

// cleanCell removes ESC and C1 terminal sequences whole, then every control or format
// character.
func cleanCell(s string) string {
	s = c1Codes.ReplaceAllString(terminalCodes.ReplaceAllString(s, ""), "")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, s)
}
