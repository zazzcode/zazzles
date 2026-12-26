package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"
)

// Coding agents read AGENTS.md or CLAUDE.md at the start of every session. The team owns both files.
// The installer owns only its section, from the first to the last line, and only while it has a text that Zazzles wrote.
// Both lines are visible text: a hidden marker in the rules of an agent is something that a careful team refuses.
const (
	agentsFile   = "AGENTS.md"
	claudeFile   = "CLAUDE.md"
	sectionStart = "## Zazzles: security work and standards"
	sectionEnd   = "End of the Zazzles section. The installer updates it. Write your own rules outside of it."
)

var (
	//go:embed agents-section.md
	agentsSection string
	sectionEdge   = regexp.MustCompile(`(?m)^(` + regexp.QuoteMeta(sectionStart) + "|" + regexp.QuoteMeta(sectionEnd) + `)[ \t]*\r?(\n|\z)`)
)

type agentFilesPlan struct {
	changes []agentFileChange
	kept    []string
}

type agentFileChange struct {
	path, what string
	before     *fingerprint
	body       string // Empty means that the file goes.
}

func (t target) planAgentFiles(remove bool) agentFilesPlan {
	var plan agentFilesPlan
	edit := withSection
	if remove {
		edit = withoutSection
	}
	for _, file := range []struct{ path, other string }{{agentsFile, claudeFile}, {claudeFile, agentsFile}} {
		if link, err := t.root.Readlink(file.path); err == nil && strings.TrimPrefix(link, "./") == file.other {
			continue // Both names are one file.
		}
		before, text, err := t.agentFile(file.path)
		var body string
		if err == nil {
			body, err = edit(text)
		}
		switch {
		case err != nil:
			plan.kept = append(plan.kept, fmt.Sprintf("%s: %v", file.path, err))
		case body != text:
			plan.changes = append(plan.changes, agentFileChange{file.path, agentFileAction(before, body, remove), before, body})
		}
	}
	return plan
}

func (t target) agentFile(name string) (*fingerprint, string, error) {
	found, err := t.fingerprint(name)
	if err != nil || found == nil {
		return nil, "", err
	}
	body, err := t.read(name, found.Mode, maxMetadata)
	if err == nil && bytes.IndexByte(body, 0) >= 0 {
		err = errors.New("it is not plain text")
	}
	return &fingerprint{Digest: digest(body), Mode: found.Mode}, string(body), err
}

func withSection(text string) (string, error) {
	head, section, tail, err := cutSection(text)
	if err != nil {
		return "", err
	}
	if section == "" && text != "" {
		if !strings.HasSuffix(text, "\n") {
			head += lineEnd(text)
		}
		head += lineEnd(text)
	}
	return head + strings.ReplaceAll(agentsSection, "\n", lineEnd(text)) + tail, nil
}

func withoutSection(text string) (string, error) {
	head, section, tail, err := cutSection(text)
	if err != nil || section == "" {
		return text, err
	}
	if blank := lineEnd(text); strings.HasSuffix(head, "\n"+blank) {
		head = strings.TrimSuffix(head, blank)
	}
	return head + tail, nil
}

// cutSection returns the text before, in and after the section. Without its first and last line the section is empty.
func cutSection(text string) (head, section, tail string, err error) {
	edges := sectionEdge.FindAllStringSubmatchIndex(text, -1)
	if len(edges) == 0 {
		return text, "", "", nil
	}
	if len(edges) != 2 || text[edges[0][2]:edges[0][3]] != sectionStart || text[edges[1][2]:edges[1][3]] != sectionEnd {
		return "", "", "", errors.New("it does not have the first and the last line of the Zazzles section once each")
	}
	from, to := edges[0][0], edges[1][1]
	plain := strings.TrimRight(strings.ReplaceAll(text[from:to], "\r\n", "\n"), "\n") + "\n"
	if !(starter{path: "agents-section.md"}).published(digest([]byte(plain))) {
		return "", "", "", errors.New("somebody edited its Zazzles section")
	}
	return text[:from], text[from:to], text[to:], nil
}

func lineEnd(text string) string {
	if strings.Contains(text, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

func agentFileAction(before *fingerprint, body string, remove bool) string {
	switch {
	case before == nil:
		return "add %s: it leads coding agents to the guide and the standards"
	case body == "":
		return "remove %s: it held only the Zazzles section"
	case remove:
		return "update %s: the Zazzles section goes, all other text stays"
	default:
		return "update %s: only the Zazzles section, all other text stays"
	}
}

func (p agentFilesPlan) say(out io.Writer, prefix string) {
	for _, c := range p.changes {
		fmt.Fprintf(out, prefix+c.what+"\n", c.path)
	}
	for _, line := range p.kept {
		fmt.Fprintf(out, "keep %s\n", line)
	}
}

func (p agentFilesPlan) apply(t target) error {
	for _, c := range p.changes {
		mode := fs.FileMode(0o644)
		if c.before != nil {
			mode = c.before.Mode
		}
		write := func() error { return t.replace(c.path, c.before, []byte(c.body), mode) }
		if c.body == "" {
			write = func() error { return t.remove(c.path, c.before) }
		}
		if err := write(); err != nil {
			return err
		}
	}
	return nil
}
