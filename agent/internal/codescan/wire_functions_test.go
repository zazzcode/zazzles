package codescan

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

const functionTestDigest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func functionTestRow(name string, start, end, first, last int) savedEnclosingFunction {
	s := span{File: "lib/webhook.ts", StartByte: start, EndByte: end, StartLine: first, EndLine: last}
	return savedEnclosingFunction{ID: enclosingFunctionID(s.File, functionTestDigest, start, end), Name: name, Span: s, SHA256: functionTestDigest}
}

func functionTestUse(start, end, line int, id string) scanUse {
	return scanUse{Sink: evidence{Span: span{File: "lib/webhook.ts", StartByte: start, EndByte: end, StartLine: line, EndLine: line}, SHA256: functionTestDigest}, FunctionID: &id}
}

// TestEnclosingFunctionID pins the worked example of the ID input in
// docs/scan/findings-schema.md, which the scanner's TestFunctionID pins too.
func TestEnclosingFunctionID(t *testing.T) {
	if got := enclosingFunctionID("R&D/lib/relay.ts", "8bd43def1d0a976cc4063aa6083ce66d8343a6c9ed8368e87d4b9a575393b122", 60, 167); got != "fn:v1:15a5a97f09cb2b2d3b6c446b0d20aec3f0b3cb0d1a1df11500292362a9ee09d6" {
		t.Fatalf("worked example: %s", got)
	}
}

// TestValidateFunctionsGrowth checks that the Agent's check of functions
// grows with the records: 100,000 references to one row, and 2,000 against
// 20,000 rows with one use each. The times are logged, not asserted.
func TestValidateFunctionsGrowth(t *testing.T) {
	one := functionTestRow("notify", 0, 1_000_000, 1, 100_000)
	r := report{Functions: []savedEnclosingFunction{one}}
	for i := range 100_000 {
		r.Uses = append(r.Uses, functionTestUse(i*10+1, i*10+5, i+1, one.ID))
	}
	start := time.Now()
	if err := validateFunctions(r); err != nil {
		t.Fatal(err)
	}
	t.Logf("100000 references to one row: %v", time.Since(start))
	for _, n := range []int{2_000, 20_000} {
		r := report{}
		for i := range n {
			row := functionTestRow(fmt.Sprint("f", i), i*100, i*100+90, i*10+1, i*10+9)
			r.Functions = append(r.Functions, row)
			r.Uses = append(r.Uses, functionTestUse(i*100+10, i*100+20, i*10+2, row.ID))
		}
		slices.SortFunc(r.Functions, func(a, b savedEnclosingFunction) int { return strings.Compare(a.ID, b.ID) })
		start := time.Now()
		if err := validateFunctions(r); err != nil {
			t.Fatal(err)
		}
		t.Logf("%d rows, one use each: %v", n, time.Since(start))
	}
}
