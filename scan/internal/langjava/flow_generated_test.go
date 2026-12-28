package langjava

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	java "github.com/tree-sitter/tree-sitter-java/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/parse"
)

// The test writes random handler bodies, runs each one with every choice of its
// conditions and exceptions, and compares what arrives at a call with the record
// of the walk. ZAZZLES_WALK_SEED sets the first seed and
// ZAZZLES_WALK_PROGRAMS the number of programs.

// genRecord is what the walk says about one argument of a call.
type genRecord struct {
	inputs        int
	limited, loop bool
}

func genRecords(uses []analysis.CandidateUse, starts map[int]int) map[string]genRecord {
	records := map[string]genRecord{}
	for _, u := range uses {
		var path []int
		for _, call := range append(slices.Clone(u.CallPath), u.Sink) {
			path = append(path, starts[call.Span.StartByte])
		}
		args := u.Completeness.Evidence["bound_parameters"]
		if strings.HasPrefix(u.Sink.Text, `port.mark("SELECT * FROM t WHERE x = " +`) {
			args = append(slices.Clone(u.Completeness.Evidence["query_text"]), args...)
		}
		for i, arg := range args {
			r := genRecord{limited: len(u.Completeness.Judged) > 0}
			r.loop = slices.ContainsFunc(u.Completeness.Judged, func(g analysis.Gap) bool { return g.Kind == loopGap })
			for _, d := range u.Dependencies {
				if at := d.Transfers[len(d.Transfers)-1].Span; at.StartByte >= arg.Span.StartByte && at.EndByte <= arg.Span.EndByte {
					r.inputs |= map[byte]int{'a': genInputA, 'b': genInputB, 'c': genInputC}[d.Source.Text[len(d.Source.Text)-1]]
				}
			}
			records[genKey(path, i)] = r
		}
	}
	return records
}

// genProblem compares the runs with the records. An empty result means that they
// agree.
func genProblem(arrived map[string]genArrival, complete bool, records map[string]genRecord, gaps []analysis.Gap, starts map[int]int) string {
	cut := map[string]bool{} // Calls that are too long for a record.
	for _, g := range gaps {
		if g.Kind == "java_value_walk_failed" {
			return g.Detail
		}
		if g.Kind == "java_statement_unread" && !strings.Contains(g.Detail, "assert statement") && !strings.Contains(g.Detail, "labeled statement") {
			return "a statement is not read: " + g.Detail // Every generated kind is one that the walk knows.
		}
		if id := starts[g.At.StartByte]; g.Kind == "work_limit" && id != 0 {
			cut[strconv.Itoa(id)] = true
		}
	}
	recorded := map[string]bool{} // Calls with the witness, on any path.
	for key, r := range records {
		recorded[genCall(key)] = recorded[genCall(key)] || r.inputs&genInputC != 0
	}
	for _, key := range slices.Sorted(maps.Keys(arrived)) {
		if strings.Count(key, " ")-1 > maxCallDepth {
			// The walk does not go this deep. The call needs a record on a shorter path.
			if id := genCall(key); arrived[key].any&genInputC != 0 && !recorded[id] && !cut[id] {
				return fmt.Sprintf("%s: the call runs below the depth limit, and has no record", key)
			}
			continue
		}
		any, once := arrived[key].any, arrived[key].once|arrived[key].walked
		r, found := records[key]
		switch {
		case (any|once)&genInputC&^r.inputs != 0 && !cut[genCall(key)]:
			return fmt.Sprintf("%s: the call runs, and no record has the witness", key)
		case !found && once != 0 && !cut[genCall(key)]:
			return fmt.Sprintf("%s: no record, and %b arrives in one round", key, once)
		case found && once&^r.inputs != 0:
			return fmt.Sprintf("%s: %b arrives in one round and the record has %b", key, once, r.inputs)
		case found && any&^r.inputs != 0 && !r.loop:
			return fmt.Sprintf("%s: %b arrives, the record has %b and no loop gap", key, any, r.inputs)
		}
	}
	if complete {
		for _, key := range slices.Sorted(maps.Keys(records)) {
			if r := records[key]; !r.limited && r.inputs&^arrived[key].allowed != 0 {
				return fmt.Sprintf("%s: the record has %b without a limit, and only %b arrives", key, r.inputs, arrived[key].allowed)
			}
		}
	}
	return ""
}

// genCall is the ID of the call in a key.
func genCall(key string) string {
	path, _, _ := strings.Cut(key, "]")
	return path[strings.LastIndexAny(path, "[ ")+1:]
}

// genLooped finds a marked call in a loop or after one.
func genLooped(n *genNode, looped *bool) bool {
	if n == nil {
		return false
	}
	*looped = *looped || n.kind == "while" || n.kind == "do" || n.kind == "for" || n.kind == "each"
	return n.kind == "mark" && *looped || slices.ContainsFunc(n.parts, func(p *genNode) bool { return genLooped(p, looped) })
}

// genTally sums what one worker saw.
type genTally struct {
	records, limited, whole, failures int
	reached, loops                    int // Programs with a record, and with a call in or after a loop.
	settled                           int // Tests that the walk has to settle.
	asserts, labeled, recursive       int
	updates                           int // Calls behind a test on numbers in the update of a for.
	fixedLoops, laterRounds           int // Programs that run a loop whose test the source fixes, and its second round.
	signed                            int // Programs with a ++ or -- behind a sign or a cast.
	shortest                          string
}

func (c *genTally) add(o genTally) {
	c.records, c.limited, c.whole, c.failures = c.records+o.records, c.limited+o.limited, c.whole+o.whole, c.failures+o.failures
	c.reached, c.loops, c.settled = c.reached+o.reached, c.loops+o.loops, c.settled+o.settled
	c.asserts, c.labeled, c.recursive = c.asserts+o.asserts, c.labeled+o.labeled, c.recursive+o.recursive
	c.updates, c.signed = c.updates+o.updates, c.signed+o.signed
	c.fixedLoops, c.laterRounds = c.fixedLoops+o.fixedLoops, c.laterRounds+o.laterRounds
	c.fail(o.shortest)
}

func (c *genTally) fail(report string) {
	if c.shortest == "" || report != "" && (len(report) < len(c.shortest) || len(report) == len(c.shortest) && report < c.shortest) {
		c.shortest = report
	}
}

func (c *genTally) check(parser *sitter.Parser, seed uint64) {
	methods := newGenProgram(seed)
	text, starts := genSource(methods)
	s := &source{raw: []byte(text), imports: map[string]importBinding{}, remaining: maxExpansion}
	out := &analysis.AnalysisReport{}
	problem := ""
	if _, err := s.readCallables(parser, out, "C.java", nil); err != nil || len(out.InvocationContexts) != 1 {
		problem = fmt.Sprint("the program is not read: ", err, out.Gaps)
	}
	arrived, complete, fixedLoop := genArrivals(methods, seed)
	if fixedLoop > 0 {
		c.fixedLoops++
	}
	if fixedLoop > 1 {
		c.laterRounds++
	}
	if problem == "" {
		problem = genProblem(arrived, complete, genRecords(out.Uses, starts), out.Gaps, starts)
	}
	if problem != "" {
		c.failures++
		c.fail(fmt.Sprintf("seed %d (path, call, argument) %s\nRun it again with ZAZZLES_WALK_SEED=%d ZAZZLES_WALK_PROGRAMS=1 go test ./scan/internal/langjava -run TestJavaValueWalkGenerated\n%s", seed, problem, seed, text))
	}
	for _, u := range out.Uses {
		c.records++
		if len(u.Completeness.Judged) > 0 {
			c.limited++
		}
	}
	signed := false
	for _, m := range methods {
		if m.recursive {
			c.recursive++
		}
		genVisit(m.body, func(n *genNode) {
			if n.settled {
				c.settled++
			}
			signed = signed || n.sign != ""
			switch n.kind {
			case "assert":
				c.asserts++
			case "switch":
				if n.label != "" {
					c.labeled++
				}
			case "use":
				c.updates++
			}
		})
	}
	if signed {
		c.signed++
	}
	if complete {
		c.whole++
	}
	if len(out.Uses) > 0 {
		c.reached++
	}
	if slices.ContainsFunc(methods, func(m *genMethod) bool { looped := false; return genLooped(m.body, &looped) }) {
		c.loops++
	}
}

func TestJavaValueWalkGenerated(t *testing.T) {
	first, programs := uint64(0), uint64(20000)
	if raceDetector {
		programs = 1000
	}
	if n, err := strconv.ParseUint(os.Getenv("ZAZZLES_WALK_PROGRAMS"), 10, 64); err == nil {
		programs = n
	}
	if n, err := strconv.ParseUint(os.Getenv("ZAZZLES_WALK_SEED"), 10, 64); err == nil {
		first = n
	}
	var next atomic.Uint64
	var mu sync.Mutex
	var workers sync.WaitGroup
	var all genTally
	for range runtime.GOMAXPROCS(0) {
		workers.Go(func() {
			parser, err := parse.OpenParser(java.Language())
			if err != nil {
				t.Error(err)
				return
			}
			defer parser.Close()
			var own genTally
			for i := next.Add(1) - 1; i < programs; i = next.Add(1) - 1 {
				own.check(parser, first+i)
			}
			mu.Lock()
			defer mu.Unlock()
			all.add(own)
		})
	}
	workers.Wait()
	if all.failures > 0 {
		t.Errorf("%d programs fail. The shortest is %s", all.failures, all.shortest)
	}
	t.Logf("%d programs from seed %d: %d run in every way, %d have a record, %d have a call in or after a loop; %d records, %d with a limit; %d tests that the walk has to settle; %d assertions, %d labeled switches, %d methods that call themselves, %d calls in an update; %d programs run a loop with a fixed test, %d its second round; %d have a ++ or -- behind a sign or a cast",
		programs, first, all.whole, all.reached, all.loops, all.records, all.limited, all.settled, all.asserts, all.labeled, all.recursive, all.updates, all.fixedLoops, all.laterRounds, all.signed)
	if programs >= 20000 && (all.settled < 10000 || all.records < 40000 || all.whole < 8000 || all.limited*3 > all.records*2) {
		t.Error("the programs test too little")
	}
}
