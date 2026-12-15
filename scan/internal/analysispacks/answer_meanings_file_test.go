package analysispacks_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

const answerMeaningFile = "../../../agent/internal/codescan/answer_meanings.json"

// TestAnswerMeaningCatalogFile keeps the Agent's embedded copy of the answer
// meanings equal to the scanner's catalog. -update rewrites it.
func TestAnswerMeaningCatalogFile(t *testing.T) {
	want, err := analysispacks.AnswerMeaningsJSON()
	if err != nil {
		t.Fatal(err)
	}
	if *updateDocs {
		if err := os.WriteFile(answerMeaningFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(answerMeaningFile)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s differs from the Go catalog; run go test ./scan/internal/analysispacks -run TestAnswerMeaningCatalogFile -update", answerMeaningFile)
	}
}
