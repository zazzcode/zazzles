// Package docblock keeps a generated block of a hand-written Markdown page
// equal to the text a test renders from the code. The block stands between
// two marker lines:
//
//	<!-- begin generated NAME: COMMAND -->
//	<!-- end generated NAME -->
//
// COMMAND is the go test command that rewrites the block. Text outside the
// markers stays hand-written. tools/mdlint accepts the markers of the blocks it
// lists, so a new block is added there too.
package docblock

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Begin is the first marker line of a block.
func Begin(name, command string) string {
	return "<!-- begin generated " + name + ": " + command + " -->"
}

// End is the last marker line of a block.
func End(name string) string {
	return "<!-- end generated " + name + " -->"
}

// Sync compares the block name of page with body. With update it rewrites the
// block instead. An error names the page, the block and the command.
func Sync(page, name, command, body string, update bool) error {
	data, err := os.ReadFile(page)
	if err != nil {
		return err
	}
	shown := page
	for strings.HasPrefix(shown, "../") {
		shown = strings.TrimPrefix(shown, "../")
	}
	if strings.Contains(string(data), "\r\n") {
		return fmt.Errorf("%s: line ends must be LF", shown)
	}
	got, err := Replace(string(data), name, command, body)
	if err != nil {
		return fmt.Errorf("%s: %w; correct the marker lines, then run %s", shown, err, command)
	}
	if got == string(data) {
		return nil
	}
	if update {
		return os.WriteFile(page, []byte(got), 0o644)
	}
	return fmt.Errorf("%s: the generated block %s differs from the code; run %s\n%s", shown, name, command, firstDifference(string(data), got))
}

// firstDifference shows the first line that differs, as it is and as it should be.
func firstDifference(page, want string) string {
	is, should := strings.Split(page, "\n"), strings.Split(want, "\n")
	for i := range min(len(is), len(should)) {
		if is[i] != should[i] {
			return fmt.Sprintf("line %d is:        %s\nline %d should be: %s", i+1, is[i], i+1, should[i])
		}
	}
	return fmt.Sprintf("the page has %d lines, it should have %d", len(is), len(should))
}

// Replace returns text with the block name set to body.
func Replace(text, name, command, body string) (string, error) {
	beginPrefix := "<!-- begin generated " + name + ":"
	end := End(name)
	var out []string
	state := 0 // 0 before the block, 1 inside it, 2 after it
	for _, line := range strings.SplitAfter(text, "\n") {
		trimmed := strings.TrimRight(line, "\n")
		switch {
		case strings.HasPrefix(trimmed, beginPrefix):
			if state != 0 {
				return "", fmt.Errorf("block %s begins twice", name)
			}
			state = 1
			out = append(out, Begin(name, command)+"\n\n"+strings.TrimRight(body, "\n")+"\n\n")
		case trimmed == end:
			if state != 1 {
				return "", fmt.Errorf("block %s ends before it begins", name)
			}
			state = 2
			out = append(out, line)
		case state != 1:
			out = append(out, line)
		}
	}
	if state != 2 {
		return "", errors.New("no generated block " + name)
	}
	return strings.Join(out, ""), nil
}

// Cell escapes text for one Markdown table cell.
func Cell(text string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, "|", `\|`), "\n", " ")
}
