package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// blockName is the info string of the fenced block that carries declarations.
const blockName = "pr-size"

// declaration is the content of the pull request body's pr-size block.
type declaration struct {
	Generated []Generated `json:"generated"`
	Exception *Exception  `json:"exception"`
}

// Generated declares regenerated output with the command that reproduces it
// and the test or provenance evidence that supports it. A Path ending in a
// slash covers every changed path under that directory.
type Generated struct {
	Path    string `json:"path"`
	Command string `json:"command"`
	Check   string `json:"check"`
}

// Exception records why a pull request stays whole at or above the cap.
type Exception struct {
	Class        string `json:"class"`
	Reason       string `json:"reason"`
	Verification string `json:"verification"`
}

var exceptionClasses = map[string]bool{"atomic": true, "mechanical": true, "generated": true}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func (g Generated) covers(p string) bool {
	if strings.HasSuffix(g.Path, "/") {
		return strings.HasPrefix(p, g.Path)
	}
	return p == g.Path
}

// parseBody reads the single top-level pr-size block. A block shown inside
// another fence is an example and is ignored.
func parseBody(text string) (declaration, error) {
	var zero declaration
	var blocks []string
	var fence, info string
	var content []string
	for line := range strings.SplitSeq(text, "\n") {
		marker, rest := fenceLine(line)
		switch {
		case fence == "" && marker != "":
			fence, info, content = marker, strings.TrimSpace(rest), nil
		case fence != "" && marker != "" && marker[0] == fence[0] && len(marker) >= len(fence) && blank(rest):
			if info == blockName {
				blocks = append(blocks, strings.Join(content, "\n"))
			}
			fence = ""
		case fence != "":
			content = append(content, line)
		}
	}
	if fence != "" && info == blockName {
		return zero, errors.New("unterminated pr-size block")
	}
	switch len(blocks) {
	case 0:
		return zero, nil
	case 1:
		return decode(blocks[0])
	}
	return zero, errors.New("more than one pr-size block")
}

// fenceLine returns the run of backticks or tildes that opens or closes a
// fenced block and the text after it, or an empty marker for any other line.
func fenceLine(line string) (marker, rest string) {
	line = strings.TrimRight(line, "\r")
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return "", ""
	}
	n := len(trimmed) - len(strings.TrimLeft(trimmed, trimmed[:1]))
	// A backtick fence cannot carry a backtick after its marker: such a line
	// is inline code.
	if n < 3 || (trimmed[0] == '`' && strings.Contains(trimmed[n:], "`")) {
		return "", ""
	}
	return trimmed[:n], trimmed[n:]
}

func decode(block string) (declaration, error) {
	var d declaration
	decoder := json.NewDecoder(bytes.NewReader([]byte(block)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&d); err != nil {
		return declaration{}, fmt.Errorf("pr-size block: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return declaration{}, errors.New("pr-size block: content after the JSON object")
	}
	return d, d.validate()
}

func (d declaration) validate() error {
	if e := d.Exception; e != nil && (!exceptionClasses[e.Class] || blank(e.Reason) || blank(e.Verification)) {
		return errors.New("exception needs class atomic, mechanical or generated, a reason and a verification")
	}
	for i, g := range d.Generated {
		name := strings.TrimSuffix(g.Path, "/")
		if !cleanPath(name) {
			return fmt.Errorf("generated path %q is not a clean repository path", g.Path)
		}
		if blank(g.Command) || blank(g.Check) {
			return fmt.Errorf("generated path %q needs a command and a check", g.Path)
		}
		for _, earlier := range d.Generated[:i] {
			if earlier.covers(g.Path) || g.covers(earlier.Path) {
				return fmt.Errorf("generated path %q repeats or overlaps %q", g.Path, earlier.Path)
			}
		}
	}
	return nil
}
