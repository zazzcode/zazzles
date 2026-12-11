package nativecandidate

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
)

func materialized(execution isolatedExecutionReceipt) bool {
	return execution.Exit == 0 || (execution.Exit == 1 && slices.Contains(
		[]string{"npm.bulk", "python.pins"}, execution.Recipe))
}

func validateExecution(execution isolatedExecutionReceipt, req Request, attempt Attempt, requestID string) error {
	commands, reason := recipeCommands(req, attempt)
	if execution.Schema != "zazzles.native.execution/v1" || !execution.Executed ||
		execution.RequestID != requestID || execution.Recipe != attempt.Recipe || execution.Target != attempt.Target ||
		execution.Tool != req.Tool || execution.Profile != req.Profile || execution.Image != req.Image ||
		execution.BeforeID != req.BeforeID || !hasDigest(execution.CorpusSHA, "") ||
		!slices.Equal(execution.Inputs, req.Inputs) || reason != "" || !slices.Equal(execution.Argv, commands.Materialize) ||
		execution.Exit < 0 || execution.Exit > 255 {
		return errors.New("execution receipt differs from the qualified trial")
	}
	if execution.Preview != nil && (!slices.Equal(execution.Preview.Argv, commands.Observe) ||
		len(commands.Observe) == 0 || execution.Preview.Exit < 0 || execution.Preview.Exit > 1 ||
		!hasDigest(execution.Preview.StdoutSHA, "")) {
		return errors.New("preview receipt differs from the qualified trial")
	}
	return nil
}

type isolatedExecutionReceipt struct {
	Schema    string              `json:"schema"`
	RequestID string              `json:"request_id"`
	Recipe    string              `json:"recipe"`
	Target    string              `json:"target"`
	Profile   string              `json:"profile"`
	Image     string              `json:"image"`
	Tool      Pin                 `json:"tool"`
	BeforeID  string              `json:"before_id"`
	AfterID   string              `json:"after_id"`
	CorpusSHA string              `json:"corpus_sha256"`
	Argv      []string            `json:"argv"`
	Exit      int                 `json:"exit"`
	Executed  bool                `json:"executed"`
	Inputs    []Input             `json:"inputs"`
	Changes   []Change            `json:"changes"`
	Preview   *commandObservation `json:"preview,omitempty"`
}

type commandObservation struct {
	Argv      []string `json:"argv"`
	Exit      int      `json:"exit"`
	StdoutSHA string   `json:"stdout_sha256"`
}

func frozenCaptureHash(bundle string) (string, error) {
	root, err := os.OpenRoot(bundle)
	if err != nil {
		return "", err
	}
	defer root.Close()
	data, err := readAt(root, "raw/comparison-context.json", 4<<20)
	var context struct {
		Observation struct {
			FixtureSHA string `json:"feed_fixture_sha256"`
		} `json:"observed"`
	}
	if err != nil || json.Unmarshal(data, &context) != nil || !hasDigest(context.Observation.FixtureSHA, "") {
		return "", errors.New("capture has no observed frozen corpus")
	}
	return context.Observation.FixtureSHA, nil
}
