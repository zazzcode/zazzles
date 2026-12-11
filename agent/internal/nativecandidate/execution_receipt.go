package nativecandidate

import (
	"encoding/json"
	"errors"
	"os"
)

type isolatedExecutionReceipt struct {
	Schema    string   `json:"schema"`
	RequestID string   `json:"request_id"`
	Recipe    string   `json:"recipe"`
	Target    string   `json:"target"`
	Profile   string   `json:"profile"`
	Image     string   `json:"image"`
	Tool      Pin      `json:"tool"`
	BeforeID  string   `json:"before_id"`
	AfterID   string   `json:"after_id"`
	CorpusSHA string   `json:"corpus_sha256"`
	Argv      []string `json:"argv"`
	Exit      int      `json:"exit"`
	Executed  bool     `json:"executed"`
	Inputs    []Input  `json:"inputs"`
	Changes   []Change `json:"changes"`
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
