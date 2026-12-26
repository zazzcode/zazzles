package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const qmdVersion = "2.9.0"

var errSearch = errors.New("document search unavailable or stale, verify the root and read files directly")
var errScope = errors.New("document workspace identity mismatch, verify the assigned checkout")

type request struct {
	group, query        string
	count, lines, bytes int
}

func parseDocs(args []string) (request, error) {
	bad := errors.New("expected docs COLLECTION QUERY [--expand]")
	if len(args) != 2 && (len(args) != 3 || args[2] != "--expand") {
		return request{}, bad
	}
	q := strings.TrimSpace(args[1])
	valid := args[0] == "project"
	for _, group := range roots {
		valid = valid || args[0] == group
	}
	if !valid || q == "" || len(q) > 512 || q[0] == '-' || !utf8.ValidString(q) || strings.ContainsAny(q, "\x00\r\n") {
		return request{}, bad
	}
	r := request{args[0], q, 3, 20, 4096}
	if len(args) == 3 {
		r.count, r.lines, r.bytes = 6, 40, 16384
	}
	return r, nil
}

func lookupDocs(args []string) (report, error) {
	r, err := parseDocs(args)
	if err != nil {
		return report{}, err
	}
	root, err := os.Getwd()
	if err != nil {
		return report{}, errScope
	}
	ws, err := inspect(root, execute)
	if err != nil {
		return report{}, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return report{}, errSearch
	}
	return searchDocs(ws, execute, cache, r)
}

type adapter struct {
	dir, index string
	lock       *os.File
}

func (a adapter) invoke(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "qmd", append([]string{"--index", a.index}, args...)...)
	cmd.Dir = a.dir
	cmd.Env = []string{"HOME=" + a.dir, "PATH=" + os.Getenv("PATH"), "NO_COLOR=1",
		"XDG_CACHE_HOME=" + a.dir, "XDG_CONFIG_HOME=" + a.dir, "QMD_CONFIG_DIR=" + filepath.Join(a.dir, "config")}
	// Keep the writer lock held even if the parent process is interrupted.
	cmd.ExtraFiles = []*os.File{a.lock}
	out, err := cmd.Output()
	if err != nil {
		return nil, errSearch
	}
	return out, nil
}

func (a adapter) verifyVersion() error {
	data, err := a.invoke("--version")
	fields := strings.Fields(string(data))
	if err != nil || len(fields) < 2 || fields[0] != "qmd" || fields[1] != qmdVersion {
		return errSearch
	}
	return nil
}

// ls is a text interface in 2.9.0. Only the final URI is significant.
// Membership must agree in both directions, including empty collections.
func (a adapter) verifyMembers(docs corpus) error {
	remaining := docs.fingerprints()
	for group := range groups() {
		data, err := a.invoke("ls", group)
		if err != nil {
			return err
		}
		text := strings.TrimSpace(string(data))
		if text == "No files found in collection: "+group {
			continue
		}
		for line := range strings.SplitSeq(text, "\n") {
			_, id, ok := strings.Cut(line, "qmd://")
			if !ok || !strings.HasPrefix(id, group+"/") || remaining[id].Path == "" {
				return errSearch
			}
			delete(remaining, id)
		}
	}
	if len(remaining) > 0 {
		return errSearch
	}
	return nil
}

type match struct {
	File  string `json:"file"`
	Line  int    `json:"line"`
	DocID string `json:"docid"`
}
type excerpt struct {
	File      string `json:"file"`
	Heading   string `json:"heading"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}
type report struct {
	Index     string    `json:"index"`
	Branch    string    `json:"branch"`
	Head      string    `json:"head"`
	Hits      []excerpt `json:"hits"`
	More      bool      `json:"more"`
	Scanned   int       `json:"scanned"`
	Changed   int       `json:"changed"`
	Updates   int       `json:"updates"`
	DiskBytes int64     `json:"disk_bytes"`
	RefreshMS int64     `json:"refresh_ms"`
	ElapsedMS int64     `json:"elapsed_ms"`
}

func (a adapter) search(r request, docs corpus, result *report) error {
	data, err := a.invoke("search", r.query, "-c", r.group, "--json", "-n", strconv.Itoa(r.count+1))
	var hits []match
	if err != nil || json.Unmarshal(data, &hits) != nil || hits == nil || len(hits) > r.count+1 {
		return errSearch
	}
	result.Hits = []excerpt{}
	seen := map[string]bool{}
	for _, hit := range hits {
		id, ok := strings.CutPrefix(hit.File, "qmd://")
		id, named := strings.CutSuffix(id, "?index="+a.index)
		d, found := docs[id]
		if !ok || !named || !found || seen[id] || collection(d.Path) != r.group ||
			hit.DocID != "#"+d.Digest[:6] {
			return errSearch
		}
		seen[id] = true
		lines := strings.Split(d.Text, "\n")
		if hit.Line < 1 || hit.Line > len(lines) {
			return errSearch
		}
		if len(result.Hits) >= r.count || r.bytes == 0 {
			result.More = true
			continue
		}
		item := extract(d.Path, lines, hit.Line-1, r)
		if item.Text == "" {
			result.More = true
			continue
		}
		r.bytes -= len(item.Text)
		result.Hits = append(result.Hits, item)
	}
	return nil
}

func extract(path string, lines []string, at int, r request) excerpt {
	heading := filepath.Base(path)
	start := max(0, at-3)
	for i := at; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if hashes, tail, ok := strings.Cut(line, " "); ok && len(hashes) > 0 && len(hashes) <= 6 && strings.Trim(hashes, "#") == "" {
			heading = clipUTF8(tail, 160)
			start = max(start, i)
			break
		}
	}
	// Keep the cited line even if the preceding paragraph exhausts the budget.
	if len(strings.Join(lines[start:at+1], "\n")) > r.bytes {
		start = at
	}
	part := strings.Join(lines[start:min(len(lines), start+r.lines)], "\n")
	text := clipUTF8(part, r.bytes)
	end := start + strings.Count(text, "\n") + 1
	return excerpt{path, heading, start + 1, end, text, start > 0 || end < len(lines) || len(text) < len(part)}
}

func clipUTF8(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}
