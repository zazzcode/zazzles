// Package docblock keeps a generated block of a hand-written Markdown page
// equal to the text a test renders from the code. The block stands between
// two marker lines:
//
//	<!-- begin generated NAME: COMMAND -->
//	<!-- end generated NAME -->
//
// COMMAND is the go test command that rewrites the block. Text outside the
// markers stays hand-written. tools/mdlint accepts exactly these two forms.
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
	shown := strings.TrimLeft(page, "./")
	got, err := Replace(string(data), name, command, body)
	if err != nil {
		return fmt.Errorf("%s: %w; add the marker lines, then run %s", shown, err, command)
	}
	if got == string(data) {
		return nil
	}
	if update {
		return os.WriteFile(page, []byte(got), 0o644)
	}
	return fmt.Errorf("%s: the generated block %s differs from the code; run %s", shown, name, command)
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
