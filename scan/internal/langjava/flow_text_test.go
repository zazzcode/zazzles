package langjava

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// JavaText.java beside the files says how a real JDK made them.
//
//go:embed testdata/java-text/texts.tsv
var javaTextRows string

//go:embed testdata/java-text/assignments.tsv
var javaAssignmentRows string

func javaRows(t *testing.T, file string, columns, least int) (rows [][]string) {
	t.Helper()
	written := strings.NewReplacer(`\\`, `\`, `\n`, "\n", `\r`, "\r", `\t`, "\t", `\f`, "\f")
	for _, line := range strings.Split(strings.TrimSuffix(file, "\n"), "\n") {
		row := strings.Split(line, "\t")
		if len(row) != columns {
			t.Fatalf("row %q", line)
		}
		row[0] = written.Replace(row[0])
		if row[1] != "refused" { // Java has nothing to say of the others.
			rows = append(rows, row)
		}
	}
	if len(rows) < least {
		t.Fatalf("only %d rows", len(rows))
	}
	return rows
}

// Where Java has a comment or a literal, the reader has it too, and nowhere else.
func TestJavaTextResults(t *testing.T) {
	failures, open := 0, 0
	for _, row := range javaRows(t, javaTextRows, 2, 7000) {
		tokens, whole := javaTokens([]byte(row[0]))
		var spans []string
		for _, m := range javaMarks(tokens) {
			spans = append(spans, fmt.Sprintf("%c%d-%d", "cl"[m.kind], m.start, m.end))
		}
		// The tokenizer of Java does not tell of a // comment that ends with the text. No
		// token can follow it.
		if last := len(spans) - 1; last >= 0 && tokens[len(tokens)-1].kind == javaComment && !strings.HasSuffix(row[1], spans[last]) {
			if at := tokens[len(tokens)-1]; at.end == len(row[0]) && strings.HasPrefix(row[0][at.start:], "//") {
				spans, open = spans[:last], open+1
			}
		}
		if got := strings.Join(spans, " "); !whole || got != row[1] {
			if failures++; failures <= 20 {
				t.Errorf("%q has %q (whole: %t), and Java gives %q", row[0], got, whole, row[1])
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d rows differ", failures)
	}
	t.Logf("%d rows end with a // comment", open)
}

// Every plain name that Java assigns is found. What is found besides stands in a field or
// an element that is assigned, is declared, or stands in parentheses in front of the ++ of
// another name, as the type of a cast does.
func TestJavaAssignmentResults(t *testing.T) {
	failures, more := 0, 0
	for _, row := range javaRows(t, javaAssignmentRows, 3, 5000) {
		raw := []byte(row[0])
		tokens, whole := javaTokens(raw)
		var got []string
		for _, n := range assignedNames(raw, tokens) {
			got = append(got, fmt.Sprintf("%s@%d", raw[n.start:n.end], n.start))
		}
		for _, name := range strings.Fields(row[1]) {
			if !whole || !slices.Contains(got, name) {
				if failures++; failures <= 20 {
					t.Errorf("%q: %s is assigned, and only %q are found", row[0], name, got)
				}
			}
		}
		known := strings.Fields(row[1] + " " + row[2])
		for _, name := range got {
			word, _, _ := strings.Cut(name, "@")
			_, place, _ := strings.Cut(name, "@")
			at, _ := strconv.Atoi(place)
			if rest := strings.TrimLeft(row[0][at+len(word):], ") "); rest != row[0][at+len(word):] && (strings.HasPrefix(rest, "++") || strings.HasPrefix(rest, "--")) {
				continue
			}
			if !slices.Contains(known, name) && !slices.Contains(known, word+"@declared") {
				more++
				t.Logf("%q: %s is no assignment", row[0], name)
			}
		}
	}
	if failures > 0 || more > 0 {
		t.Errorf("%d assignments are missed, %d names are found without one", failures, more)
	}
}
