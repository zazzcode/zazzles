package pipeline

import (
	"slices"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestJavaDeserializationEntries(t *testing.T) {
	checkJavaOperandEntries(t, "import com.thoughtworks.xstream.XStream;", "private final XStream decoder;",
		"private void run(String data) { decoder.fromXML(data); }", func(t *testing.T, u analysis.CandidateUse) {
			const contract = "java-xstream-string-v1"
			f := u.Deserialization
			if u.Kind != analysis.DeserializationKind || u.Sink.Text != "decoder.fromXML(data)" || u.APIModel == nil || u.APIModel.ID != contract || u.APIModel.Library != "com.thoughtworks.xstream.XStream" ||
				f == nil || f.Operation != "XStream.fromXML" || f.ContractID != contract || f.Capability != analysis.DeserializationUnresolved || f.OptionGap != "version_unknown" || f.Version != "" || f.Option != "" || len(f.Controls) != 0 ||
				len(f.Paths) != 1 || f.Paths[0].Dependency != 0 || f.Paths[0].Operand != "data" || f.Paths[0].Protection != "raw" {
				t.Fatalf("wrong decoder binding for %s: %+v", u.ID, f)
			}
			dep := u.Dependencies[0]
			steps := dep.Transfers
			if dep.SinkSlot != "data" || len(steps) != 3 || steps[1].Text != "String data" || steps[2].Kind != "deserialization_operand" || steps[2].Text != "data" ||
				!slices.Equal(u.Completeness.Evidence["deserialization_operand"], []analysis.Evidence{steps[2]}) {
				t.Fatalf("wrong operand for %s: %+v", u.ID, dep)
			}
			if !slices.ContainsFunc(u.Completeness.Blockers, func(g analysis.Gap) bool {
				return g.Kind == "java_deserialization_type_policy" && g.At == u.Sink.Span
			}) {
				t.Fatal("missing receiver policy gap")
			}
		})
}
