// Package review keeps the private attempt and review log of a remediation
// (spec 04): at most three failed attempts per item over all runs, and one
// report for the owner. It closes nothing and changes no scanner result.
package review

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

// Usage lists the review commands for the remediate help text.
const Usage = `  review init DIR REQUEST.json
  review check DIR REQUEST.json
  review start DIR REQUEST.json
  review finish DIR REQUEST.json
  review record DIR REQUEST.json
  review answer DIR REQUEST.json
  review report DIR REQUEST.json
  review schema`

const maxRequest = 1 << 20

type items struct {
	Schema  string   `json:"schema"`
	Packet  string   `json:"packet"`
	WorkIDs []string `json:"work_ids"`
}

// Run executes one review command. It prints JSON on success and the error on
// diag with exit 1 otherwise.
func Run(args []string, out, diag io.Writer, now func() time.Time) int {
	if len(args) == 1 && args[0] == "schema" {
		out.Write(Schema)
		return 0
	}
	if len(args) != 3 {
		fmt.Fprintln(diag, "usage:\n"+Usage)
		return 1
	}
	result, err := run(args[0], args[1], args[2], now, diag)
	if err == nil {
		enc := json.NewEncoder(out)
		enc.SetEscapeHTML(false)
		err = enc.Encode(result)
	}
	if err != nil {
		fmt.Fprintln(diag, err)
		return 1
	}
	return 0
}

func run(cmd, dir, file string, now func() time.Time, diag io.Writer) (any, error) {
	if cmd == "init" {
		var req struct {
			Schema string `json:"schema"`
			Reason string `json:"reason"`
			By     *by    `json:"by"`
		}
		if err := readRequest(file, &req); err != nil {
			return nil, err
		}
		var id [16]byte
		if _, err := rand.Read(id[:]); err != nil {
			return nil, err
		}
		first := line{Event: eventStarted, Reason: req.Reason, LogID: hex.EncodeToString(id[:]), Dir: dir, By: req.By}
		if err := create(dir, first, now); err != nil {
			return nil, err
		}
		return map[string]any{"log": dir, "log_id": first.LogID, "reason": req.Reason}, nil
	}
	handlers := map[string]func(*store, *state, string) (any, error){
		"check": check, "start": start, "finish": finish, "record": record, "answer": answerCmd, "report": report,
	}
	h, ok := handlers[cmd]
	if !ok {
		return nil, errors.New("usage:\n" + Usage)
	}
	s, err := open(dir, now)
	if err != nil {
		return nil, err
	}
	defer s.close()
	if s.notice != "" {
		fmt.Fprintln(diag, "review log:", s.notice)
	}
	st, err := replay(s.lines)
	if err != nil {
		return nil, err
	}
	return h(s, st, file)
}

// readRequest reads a bounded request strictly and checks its schema ID.
func readRequest(file string, v any) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxRequest+1))
	if err != nil || len(raw) > maxRequest {
		return errors.New("unreadable or oversized request")
	}
	if err := strictDecode(raw, v); err != nil {
		return fmt.Errorf("invalid request: %v", err)
	}
	var id struct {
		Schema string `json:"schema"`
	}
	json.Unmarshal(raw, &id)
	if id.Schema != requestSchema {
		return fmt.Errorf("request schema must be %s", requestSchema)
	}
	return nil
}

// packetItems reads the named items of a saved packet. Work IDs are unique.
func packetItems(ref items) ([]codescan.SavedItem, error) {
	if len(ref.WorkIDs) == 0 || len(ref.WorkIDs) > maxItemsLine {
		return nil, fmt.Errorf("name 1 to %d work IDs", maxItemsLine)
	}
	sorted := slices.Clone(ref.WorkIDs)
	slices.Sort(sorted)
	if len(slices.Compact(sorted)) != len(ref.WorkIDs) {
		return nil, errors.New("work IDs must be unique")
	}
	ps, err := codescan.ReadSavedPacket(ref.Packet, ref.WorkIDs)
	return sanitize(ps), err
}

// sanitize writes hidden characters of packet text as visible escapes, so
// that neither the log nor the report carries them.
func sanitize(ps []codescan.SavedItem) []codescan.SavedItem {
	str := func(p *string) *string {
		if p == nil {
			return nil
		}
		v := visible(*p)
		return &v
	}
	for n := range ps {
		p := &ps[n]
		p.WorkID, p.FindingID, p.Status, p.Kind = visible(p.WorkID), visible(p.FindingID), visible(p.Status), visible(p.Kind)
		p.Title, p.EntryKind, p.EntryMethod, p.EntryPath, p.EntrySource = str(p.Title), str(p.EntryKind), str(p.EntryMethod), str(p.EntryPath), str(p.EntrySource)
		p.OperationName, p.OperationPath = str(p.OperationName), str(p.OperationPath)
		p.Strategy, p.ModelAnswers = visibleJSON(p.Strategy), visibleJSON(p.ModelAnswers)
	}
	return ps
}

func visibleJSON(raw json.RawMessage) json.RawMessage {
	var v any
	if raw == nil || json.Unmarshal(raw, &v) != nil {
		return raw
	}
	var walk func(any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case string:
			return visible(x)
		case []any:
			for i := range x {
				x[i] = walk(x[i])
			}
		case map[string]any:
			out := map[string]any{}
			for k, e := range x {
				out[visible(k)] = walk(e)
			}
			return out
		}
		return v
	}
	out, err := json.Marshal(walk(v))
	if err != nil {
		return raw
	}
	return out
}

// entryOf copies an item's packet fields into a log entry.
func entryOf(id string, p codescan.SavedItem, app *application) entry {
	e := entry{Item: id, Title: p.Title, FindingID: p.FindingID, WorkID: p.WorkID, FindingsSHA256: p.FindingsSHA256, Build: p.ScannerSHA256,
		Status: p.Status, Kind: p.Kind, Entry: entryRef{p.EntryKind, p.EntryMethod, p.EntryPath, p.EntrySource},
		Operation: operationRef{Name: p.OperationName, File: p.OperationPath, StartLine: p.OperationStart, EndLine: p.OperationEnd},
		Strategy:  p.Strategy, ModelAnswers: p.ModelAnswers}
	if e.Strategy == nil {
		e.Strategy = json.RawMessage("null")
	}
	e.Operation.Text = app.operationText(p)
	return e
}

// target is one packet item with its log item, if any.
type target struct {
	p        codescan.SavedItem
	match    string
	it       *itemState
	cands    []*itemState
	excluded []*itemState
}

// targets resolves every named item. Unless allowNew, each must already be
// in the log; a possible match is always refused until the agent decides.
func targets(st *state, ps []codescan.SavedItem, allowNew bool) ([]target, error) {
	var out []target
	for _, p := range ps {
		m, it, cands, excluded := st.resolve(p)
		switch {
		case m == matchPossible:
			return nil, fmt.Errorf("%s may be an earlier item; run check with continues or different first", p.WorkID)
		case m == matchNew && !allowNew:
			return nil, fmt.Errorf("%s is not in the log", p.WorkID)
		}
		out = append(out, target{p, m, it, cands, excluded})
	}
	return out, nil
}

// entries gives new items the next item numbers in request order.
func entries(st *state, ts []target, app *application) []entry {
	var es []entry
	next := len(st.order)
	for _, t := range ts {
		id := ""
		if t.it != nil {
			id = t.it.ID
		} else {
			next++
			id = fmt.Sprintf("item-%d", next)
		}
		es = append(es, entryOf(id, t.p, app))
	}
	return es
}

// commit appends a line and applies it to the state, so the result reads the
// log as it now is.
func commit(s *store, st *state, l line) error {
	if err := s.append(l); err != nil {
		return err
	}
	return st.apply(s.lines[len(s.lines)-1])
}

func itemOf(st *state, e entry) *itemState { return st.items[e.Item] }
