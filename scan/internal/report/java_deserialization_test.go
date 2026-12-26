package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func TestJavaDeserializationGlossary(t *testing.T) {
	decoder := func(file, operation, contract, capability string) analysis.CandidateUse {
		return analysis.CandidateUse{
			ID: file, Kind: analysis.DeserializationKind,
			Sink:            analysis.Evidence{Span: analysis.Span{File: file, StartLine: 1, EndLine: 1}},
			Deserialization: &analysis.DeserializationFacts{Operation: operation, ContractID: contract, Capability: capability},
			Assessment:      analysis.Assessment{Status: "completed", FindingStatus: "confirmed_vulnerability", QuestionVersion: analysispacks.DeserializationProtocol},
		}
	}
	java := decoder("Reader.java", "XStream.fromXML", "java-xstream-string-v1", analysis.DeserializationUnresolved)
	java.Deserialization.OptionGap = "version_unknown"
	java.Assessment = analysis.Assessment{Status: "not_run"}
	java.Gaps = []analysis.Gap{{Kind: "java_deserialization_type_policy", At: java.Sink.Span, Detail: "The receiver's permitted types and configuration are unverified."}}
	python := decoder("reader.py", "pickle.loads", analysispacks.PythonPickle, analysis.DeserializationCodeExecution)
	php := decoder("reader.php", "unserialize", analysispacks.PHPUnserialize, analysis.DeserializationObjectInjection)

	// Pin the saved entry independently of the mutable catalog.
	prior := analysis.FindingType{ID: "unsafe-deserialization", Label: "Unsafe deserialization", Coverage: "verified deserializer and request data paths", Description: "Request-controlled bytes reach a deserializer that supports code execution or object injection.", Interpretation: "What the format can do is a fact of the verified operation and its options, not a judgment. Code execution is by format design; for object injection the effect depends on the classes available, and no gadget chain is claimed. Decoding, format checks and unkeyed hashes are not protection.", Remediation: "Use a data-only format or loader for untrusted bytes."}
	encode := func(value any) string {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	enrich := func(uses ...analysis.CandidateUse) analysis.FindingType {
		t.Helper()
		r := analysis.AnalysisReport{Uses: uses}
		Enrich(&r)
		for i, use := range uses {
			f := r.Findings[i]
			switch use.ID {
			case java.ID:
				if f.RecordType != "analysis" || !strings.Contains(f.Title, "review") || strings.Contains(f.Summary, "code execution") || strings.Contains(f.Summary, "object injection") {
					t.Errorf("Java finding: %+v", f)
				}
			case python.ID:
				if !strings.Contains(f.Summary, "code execution by format design") {
					t.Errorf("Python finding: %+v", f)
				}
			case php.ID:
				if !strings.Contains(f.Summary, "object injection") || strings.Contains(f.Summary, "code execution") {
					t.Errorf("PHP finding: %+v", f)
				}
			}
		}
		var entry analysis.FindingType
		for _, typ := range r.FindingTypes {
			if typ.ID != prior.ID {
				continue
			}
			if entry.ID != "" {
				t.Fatal("duplicate deserialization glossary entry")
			}
			entry = typ
		}
		return entry
	}
	if got := encode(enrich(python, php)); got != encode(prior) {
		t.Errorf("prior glossary: %s", got)
	}
	var mixed string
	for _, tc := range []struct {
		name string
		uses []analysis.CandidateUse
	}{
		{"Java", []analysis.CandidateUse{java}},
		{"Java first", []analysis.CandidateUse{java, python, php}},
		{"Java last", []analysis.CandidateUse{php, python, java}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := enrich(tc.uses...)
			text := strings.ToLower(strings.Join([]string{entry.Coverage, entry.Description, entry.Interpretation, entry.Remediation}, " "))
			var qualified bool
			for _, field := range []string{entry.Coverage, entry.Description, entry.Interpretation} {
				field = strings.ToLower(field)
				if strings.Contains(field, "java") && strings.Contains(field, "xstream.fromxml") && strings.Contains(field, "version") && strings.Contains(field, "type permissions") && (strings.Contains(field, "unresolved") || strings.Contains(field, "unknown") || strings.Contains(field, "unverified")) {
					qualified = true
				}
			}
			if !qualified {
				t.Errorf("missing Java version and type permission uncertainty: %s", text)
			}
			for _, sentence := range strings.Split(strings.ReplaceAll(text, "xstream.fromxml", "xstream"), ".") {
				if len(tc.uses) > 1 && !strings.Contains(sentence, "java") && !strings.Contains(sentence, "xstream") {
					continue
				}
				if strings.Contains(sentence, "code execution") || strings.Contains(sentence, "object injection") {
					t.Errorf("unsupported Java impact: %s", sentence)
				}
			}
			if len(tc.uses) > 1 {
				if mixed != "" && mixed != encode(entry) {
					t.Errorf("order changed glossary: %s", encode(entry))
				}
				mixed = encode(entry)
			}
		})
	}
	// Filtering retains only selected uses before Enrich.
	if got := encode(enrich(php, python)); got != encode(prior) {
		t.Errorf("filtered glossary after mixed run: %s", got)
	}
	if got := enrich(); got.ID != "" {
		t.Errorf("unexpected glossary with no selected decoder: %+v", got)
	}
}
