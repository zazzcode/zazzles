package judge

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

func TestConfiguredSecretLoggingPolicy(t *testing.T) {
	for _, tc := range []struct {
		name, role, state, class, content, redaction, verdict, want string
		missingBinding                                              bool
	}{
		{"credential", analysis.ConfiguredAuthorization, analysis.ConfiguredContent, "configured_secret", "yes", "no", "vulnerable", "confirmed_vulnerability", false},
		{"ordinary endpoint", analysis.ConfiguredDestination, analysis.ConfiguredContent, "other", "yes", "no", "not_applicable", "not_applicable", false},
		{"model infers a URL credential from the destination alone", analysis.ConfiguredDestination, analysis.ConfiguredContent, "configured_secret", "yes", "no", "vulnerable", "needs_evidence", false},
		{"unknown URL role", analysis.ConfiguredDestination, analysis.ConfiguredContent, "unknown", "yes", "no", "vulnerable", "needs_evidence", false},
		{"hostname projection", analysis.ConfiguredDestination, analysis.ConfiguredURLMetadata, "configured_secret", "no", "not_applicable", "protected", "protected_for_claim", false},
		{"credential also used as authorization", analysis.ConfiguredAuthorization, analysis.ConfiguredURLMetadata, "configured_secret", "no", "not_applicable", "protected", "needs_evidence", false},
		{"invented content", analysis.ConfiguredDestination, analysis.ConfiguredNonContent, "configured_secret", "yes", "no", "vulnerable", "needs_evidence", false},
		{"unresolved mask", analysis.ConfiguredAuthorization, analysis.ConfiguredUnknownContent, "configured_secret", "yes", "no", "vulnerable", "needs_evidence", false},
		{"missing binding", analysis.ConfiguredAuthorization, analysis.ConfiguredContent, "configured_secret", "yes", "no", "vulnerable", "needs_evidence", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := configuredLogClaim(tc.role, tc.state)
			if tc.missingBinding {
				u.Context = u.Context[:len(u.Context)-1]
			}
			analysispacks.Attach(&u)
			c, err := New("openai", "fixture-model", "fixture-key")
			if err != nil {
				t.Fatal(err)
			}
			c.UseEndpoint("https://test.invalid/decisions", &http.Client{Transport: configuredLogTransport(func(r *http.Request) (*http.Response, error) {
				var request struct {
					Input     string
					Questions []struct {
						Name    string
						Choices []map[string]string
					}
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Fatal(err)
				}
				if len(request.Questions) != 4 || request.Questions[0].Name != "data_class" ||
					request.Questions[0].Choices[0]["value"] != "configured_secret" ||
					!strings.Contains(request.Input, tc.role) || !strings.Contains(request.Input, "credential_role_operand") {
					t.Fatalf("configured role or questions missing: %+v", request.Questions)
				}
				raw, err := json.Marshal(map[string]any{"model": "fixture-model", "answers": []map[string]string{
					{"type": "choice", "name": "data_class", "choice": tc.class},
					{"type": "choice", "name": "content_exposure", "choice": tc.content},
					{"type": "choice", "name": "redaction", "choice": tc.redaction},
					{"type": "choice", "name": "log_exposure", "choice": tc.verdict},
				}})
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(raw)))}, err
			})})
			a := c.Assess(context.Background(), u)
			if a.Status != "completed" || a.QuestionVersion != analysispacks.ConfiguredLoggingProtocol || a.FindingStatus != tc.want {
				t.Fatalf("assessment=%+v, want %s", a, tc.want)
			}
		})
	}
}

func TestConfiguredLogDestinationGate(t *testing.T) {
	u := configuredLogClaim(analysis.ConfiguredDestination, analysis.ConfiguredContent)
	a, fixed := sendGate(u, ScheduleOptions{})
	if !fixed || a.Status != "not_run" || len(a.BlockingGaps) != 1 || a.BlockingGaps[0].Kind != ConfiguredDestinationRoleUnresolved {
		t.Fatalf("destination-only record should stay in Review before dispatch: %+v", a)
	}
	u.Dependencies[1].SinkSlot = analysis.ConfiguredAuthorization
	if a, fixed := sendGate(u, ScheduleOptions{}); fixed {
		t.Fatalf("verified credential operand should still be assessed: %+v", a)
	}
}

func configuredLogClaim(role, state string) analysis.CandidateUse {
	evidence := func(kind, text string, byteOffset int) analysis.Evidence {
		return analysis.Evidence{Kind: kind, Text: text, Span: analysis.Span{File: "server.ts", StartLine: 1, EndLine: 1, StartByte: byteOffset, EndByte: byteOffset + len(text)}}
	}
	source := evidence(analysis.ConfigurationSource, "process.env.CHANNEL", 1)
	return analysis.CandidateUse{
		ID: "configured-log", Kind: "log_sink_candidate", Sink: evidence("log_sink_candidate", "console.error(channel)", 100),
		Dependencies: []analysis.Dependency{
			{SinkSlot: state, Source: source, Transfers: []analysis.Evidence{evidence("log_argument", "channel", 114)}},
			{SinkSlot: role, Source: source, Transfers: []analysis.Evidence{evidence("credential_role_operand", "channel", 60)}},
		},
		Context: []analysis.Evidence{
			evidence("logger_binding", "console.error", 100),
			evidence("credential_role_operation", "fetch(target, options)", 46),
			evidence("sink_binding", "fetch", 46),
		},
	}
}

type configuredLogTransport func(*http.Request) (*http.Response, error)

func (f configuredLogTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
