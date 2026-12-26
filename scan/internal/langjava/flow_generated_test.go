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
// of the walk. ZAZZLES_WALK_PROGRAMS sets another number of programs and
// ZAZZLES_WALK_SEED runs one seed.

// genRecord is what the walk says about one argument of a call.
type genRecord struct {
	inputs  int
	limited bool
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
			for _, d := range u.Dependencies {
				if at := d.Transfers[len(d.Transfers)-1].Span; at.StartByte >= arg.Span.StartByte && at.EndByte <= arg.Span.EndByte {
					r.inputs |= map[bool]int{true: genInputA, false: genInputB}[strings.HasSuffix(d.Source.Text, " a")]
				}
			}
			records[genKey(path, i)] = r
		}
	}
	return records
}

// genProblem compares the runs with the records. An empty result means that they
// agree.
func genProblem(arrived map[string][2]int, complete bool, records map[string]genRecord, gaps []analysis.Gap) string {
	cut := false
	for _, g := range gaps {
		if g.Kind == "java_value_walk_failed" {
			return g.Detail
		}
		cut = cut || g.Kind == "work_limit" // Such as a call that is too long for a record.
	}
	for _, key := range slices.Sorted(maps.Keys(arrived)) {
		any, once := arrived[key][0], arrived[key][1]
		r, recorded := records[key]
		switch {
		case !recorded && once != 0 && !cut:
			return fmt.Sprintf("%s: no record, and %b arrives in one round", key, once)
		case recorded && once&^r.inputs != 0 && !r.limited:
			return fmt.Sprintf("%s: %b arrives in one round and the record has %b", key, once, r.inputs)
		case recorded && any&^r.inputs != 0 && !r.limited:
			return fmt.Sprintf("%s: %b arrives, the record has %b and no limit", key, any, r.inputs)
		}
	}
	if complete {
		for _, key := range slices.Sorted(maps.Keys(records)) {
			if r := records[key]; !r.limited && r.inputs&^arrived[key][0] != 0 {
				return fmt.Sprintf("%s: the record has %b without a limit, and only %b arrives", key, r.inputs, arrived[key][0])
			}
		}
	}
	return ""
}

// genTally sums what one worker saw.
type genTally struct {
	records, limited, whole, failures int
	shortest                          string
}

func (c *genTally) add(o genTally) {
	c.records, c.limited, c.whole, c.failures = c.records+o.records, c.limited+o.limited, c.whole+o.whole, c.failures+o.failures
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
	arrived, complete := genArrivals(methods, seed)
	if problem == "" {
		problem = genProblem(arrived, complete, genRecords(out.Uses, starts), out.Gaps)
	}
	if problem != "" {
		c.failures++
		c.fail(fmt.Sprintf("seed %d (path, call, argument) %s\n%s", seed, problem, text))
	}
	for _, u := range out.Uses {
		c.records++
		if len(u.Completeness.Judged) > 0 {
			c.limited++
		}
	}
	if complete {
		c.whole++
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
		first, programs = n, 1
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
	t.Logf("%d programs, %d of them run in every way, %d records, %d with a limit", programs, all.whole, all.records, all.limited)
	if programs >= 20000 && (all.records < 40000 || all.whole < 8000 || all.limited*3 > all.records*2) {
		t.Error("the programs test too little")
	}
}
