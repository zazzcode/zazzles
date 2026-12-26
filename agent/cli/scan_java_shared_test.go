//go:build cgo

package cli_test

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"testing"
)

const javaSharedBlue = `@GetMapping("/blue") public void blue(@RequestParam("token") String label, @RequestParam("token") String option){save(label, option);}`

const javaSharedMethod = "private void save(String a, String b){ LOG.info(a); LOG.info(b); }"

const javaSharedSource = `import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestParam;
import java.util.logging.Logger;
@RestController public class Demo {
    private static final Logger LOG = Logger.getLogger("demo");
    ` + javaSharedBlue + `
    @GetMapping("/green") public void green(@RequestParam("token") String label){save(label, "fixed");}
    ` + javaSharedMethod + `
}
`

func TestJavaSharedReceipts(t *testing.T) {
	r, m := javaHTTPBundle(t, javaSharedSource, []string{"--entry", "Demo.java"})
	functions := tableRows(r, "functions")
	if len(functions) != 1 {
		t.Fatalf("got %d enclosing functions, want Demo.save", len(functions))
	}
	fn := functions[0]
	sha := fmt.Sprintf("%x", sha256.Sum256([]byte(javaSharedSource)))
	start := strings.Index(javaSharedSource, javaSharedMethod)
	end := start + len(javaSharedMethod)
	id := prefixedHash("fn:v1:", "function", "Demo.java", sha, start, end)
	span := fn["span"].(javaObject)
	if fn["name"] != "Demo.save" || fn["id"] != id || fn["sha256"] != sha ||
		span["file"] != "Demo.java" || span["start_byte"] != float64(start) || span["end_byte"] != float64(end) {
		t.Fatalf("wrong enclosing method: %v", fn)
	}
	shared := r["shared_code"].(javaObject)
	cards := tableRows(shared, "cards")
	if len(cards) != 1 || cards[0]["function_id"] != id || cards[0]["id"] != prefixedHash("card:v1:", "card", id) {
		t.Fatalf("expected a single card for Demo.save, got %v", cards)
	}
	checkJavaSharedOwners(t, r, cards[0])
	rejectJavaSharedMutations(t, r, m, fn)
}

func checkJavaSharedOwners(t *testing.T, r, card javaObject) {
	t.Helper()
	entries := rowsBy(r, "entries", "id")
	contexts := rowsBy(r, "invocation_contexts", "entry_id")
	uses := rowsBy(r, "uses", "id")
	places := rowsBy(r["shared_code"].(javaObject), "places", "id")
	ids := stringList(card["place_ids"])
	if len(entries) != 2 || len(uses) != 3 || len(places) != 2 || len(ids) != 2 {
		t.Fatalf("entries %d, uses %d, places %d, card places %d", len(entries), len(uses), len(places), len(ids))
	}
	// Both parameters carry the configured token. Their declarations distinguish the arguments.
	want := map[[2]string]string{
		{"/blue", "LOG.info(a)"}:  "label",
		{"/green", "LOG.info(a)"}: "label",
		{"/blue", "LOG.info(b)"}:  "option",
	}
	for _, id := range ids {
		place := places[id]
		if place["role"] != "operation" {
			t.Fatalf("unexpected card place %v", place)
		}
		for _, owner := range tableRows(place, "entries") {
			entry := owner["entry_id"].(string)
			path := entries[entry]["http"].(javaObject)["path"].(string)
			owned := stringList(owner["use_ids"])
			if len(owned) != 1 {
				t.Fatalf("%s: expected one use at %s, got %v", path, id, owned)
			}
			use := uses[owned[0]]
			sink := use["sink"].(javaObject)
			key := [2]string{path, sink["text"].(string)}
			arg := want[key]
			deps := tableRows(use, "dependencies")
			if arg == "" || use["entry_id"] != entry || use["invocation_context_id"] != contexts[entry]["id"] ||
				use["function_id"] != card["function_id"] || sink["sha256"] != place["sha256"] ||
				sink["span"].(javaObject)["start_byte"] != place["location"].(javaObject)["start_byte"] ||
				len(deps) != 1 || deps[0]["source"].(javaObject)["text"] != `@RequestParam("token") String `+arg {
				t.Fatalf("unexpected owner or argument at %v: %v", key, owner)
			}
			delete(want, key)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing callers %v", want)
	}
}

func rejectJavaSharedMutations(t *testing.T, r, m, fn javaObject) {
	t.Helper()
	uses := tableRows(r, "uses")
	for _, use := range uses {
		if use["sink"].(javaObject)["text"] == "LOG.info(b)" {
			t.Run("unknown function", func(t *testing.T) {
				javaHTTPReject(t, r, m, true)(use, "function_id", "fn:v1:"+strings.Repeat("0", 64))
			})
		}
	}
	t.Run("orphan", func(t *testing.T) {
		// Use a real declaration with a valid ID and keep the table in ID order.
		start := strings.Index(javaSharedSource, javaSharedBlue)
		end := start + len(javaSharedBlue)
		line := 1 + strings.Count(javaSharedSource[:start], "\n")
		span := javaObject{"file": "Demo.java", "start_byte": start, "end_byte": end, "start_line": line, "end_line": line}
		id := prefixedHash("fn:v1:", "function", "Demo.java", fn["sha256"], start, end)
		orphan := javaObject{"id": id, "name": "Demo.blue", "span": span, "sha256": fn["sha256"]}
		rows := []any{fn, orphan}
		slices.SortFunc(rows, compareRowID)
		javaHTTPReject(t, r, m, true)(r, "functions", rows)
	})
	t.Run("wrong revision", func(t *testing.T) {
		// Update all references and the card ID so the only mismatch is the source revision.
		sha := strings.Repeat("a", 64)
		span := fn["span"].(javaObject)
		id := prefixedHash("fn:v1:", "function", span["file"], sha, span["start_byte"], span["end_byte"])
		wrong := decodeSaved(t, scanJSON(t, r))
		row := tableRows(wrong, "functions")[0]
		row["sha256"], row["id"] = sha, id
		changed := tableRows(wrong["shared_code"].(javaObject), "cards")[0]
		changed["function_id"], changed["id"] = id, prefixedHash("card:v1:", "card", id)
		for _, use := range tableRows(wrong, "uses") {
			use["function_id"] = id
		}
		checkJavaPair(t, writeScanPair(t, scanJSON(t, wrong), m), 1)
		checkStandaloneJava(t, wrong, 1)
	})
}
