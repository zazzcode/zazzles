package cli_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// functionCapture returns a pinned report of the scanner's operation-function
// fixtures, as written or with the functions table and its references
// removed, as a build before the table wrote it.
func functionCapture(t *testing.T, name string, strip bool) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "scan", "cli", "testdata", "operation-function", "capture-"+name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strip {
		return raw
	}
	doc := decodeSaved(t, raw)
	delete(doc, "functions")
	for _, u := range doc["uses"].([]any) {
		delete(u.(map[string]any), "function_id")
	}
	// Without functions, each card of a function is one card for each of
	// its places, as the scanner saves them: a card of one place keeps its
	// sources, and a card of several places, which the captures count from the
	// roster only, splits into cards that count the entries of their place.
	// A report without functions is older than the registrations too, whose entries would
	// otherwise count for an operation alone and not for the function around it.
	if shared, _ := doc["shared_code"].(map[string]any); shared["cards"] != nil {
		shared["registrations"], shared["objects"] = []any{}, []any{}
		entries := map[any]int{}
		for _, p := range shared["places"].([]any) {
			entries[p.(map[string]any)["id"]] = len(p.(map[string]any)["entries"].([]any))
		}
		cards := []any{}
		for _, c := range shared["cards"].([]any) {
			c := c.(map[string]any)
			places := c["place_ids"].([]any)
			for _, place := range places {
				key, _ := json.Marshal([]any{"operation", place})
				one := map[string]any{"id": fmt.Sprintf("card:v1:%x", sha256.Sum256(key)), "place_ids": []any{place},
					"count_sources": c["count_sources"], "entries_by_source": c["entries_by_source"]}
				if len(places) > 1 {
					if len(c["count_sources"].([]any)) != 1 {
						t.Fatal("a card of several places with more sources than the roster")
					}
					one["entries_by_source"] = map[string]any{"roster": entries[place]}
				}
				cards = append(cards, one)
			}
		}
		sort.Slice(cards, func(i, j int) bool {
			return cards[i].(map[string]any)["id"].(string) < cards[j].(map[string]any)["id"].(string)
		})
		shared["cards"] = cards
	}
	if raw, err = json.Marshal(doc); err != nil {
		t.Fatal(err)
	}
	return raw
}

// packetDiff lists the paths where two packets differ.
func packetDiff(path string, a, b any, out *[]string) {
	switch x := a.(type) {
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok {
			*out = append(*out, path)
			return
		}
		keys := map[string]bool{}
		for k := range x {
			keys[k] = true
		}
		for k := range y {
			keys[k] = true
		}
		var sorted []string
		for k := range keys {
			sorted = append(sorted, k)
		}
		sort.Strings(sorted)
		for _, k := range sorted {
			packetDiff(path+"."+k, x[k], y[k], out)
		}
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			*out = append(*out, path)
			return
		}
		for i := range x {
			packetDiff(path+"[]", x[i], y[i], out)
		}
	default:
		if !reflect.DeepEqual(a, b) {
			*out = append(*out, path)
		}
	}
}

// comparablePacket replaces each work ID of a scan packet, wherever it
// appears, by the finding it stands for, since a work ID derives from the
// report's digest; leaves out the pins of the input files; and orders the
// packets by finding.
func comparablePacket(packet map[string]any, ids map[string]string) any {
	work := map[string]string{}
	for finding, id := range ids {
		work[id] = "work:" + finding
	}
	var walk func(v any) any
	walk = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			out := map[string]any{}
			for k, item := range x {
				out[k] = walk(item)
			}
			return out
		case []any:
			out := make([]any, len(x))
			for i := range x {
				out[i] = walk(x[i])
			}
			return out
		case string:
			if name, ok := work[x]; ok {
				return name
			}
		}
		return v
	}
	out := walk(packet).(map[string]any)
	delete(out, "pins")
	list := out["packets"].([]any)
	sort.Slice(list, func(i, j int) bool {
		return list[i].(map[string]any)["finding_id"].(string) < list[j].(map[string]any)["finding_id"].(string)
	})
	return out
}

// TestScanFunctionCapture runs intake and scan-packet over the scanner's
// pinned reports with functions, and over the same reports without them. The
// Agent offers the same work and hands on the same packets, which validate
// against the closed v1 packet schema: the function around an operation is
// not part of a packet, and each packet's caller stays the dispatched handler.
func TestScanFunctionCapture(t *testing.T) {
	for _, name := range []string{"ts", "py"} {
		t.Run(name, func(t *testing.T) {
			withTable, ids := sharedPacket(t, functionCapture(t, name, false), nil)
			without, idsWithout := sharedPacket(t, functionCapture(t, name, true), nil)
			if len(ids) == 0 || len(ids) != len(idsWithout) {
				t.Fatalf("work items %d, without the table %d", len(ids), len(idsWithout))
			}
			for finding := range ids {
				if _, ok := idsWithout[finding]; !ok {
					t.Fatalf("finding %s is work only with the table", finding)
				}
			}
			var diff []string
			packetDiff("$", comparablePacket(withTable, ids), comparablePacket(without, idsWithout), &diff)
			if len(diff) > 0 {
				t.Fatalf("the packets differ at:\n%s", strings.Join(diff, "\n"))
			}
		})
	}
}
