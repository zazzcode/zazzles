package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
)

// cached is a transport that keeps every answer "found" and "not found" of Maven Central and OSV
// in a directory, so that a second run of the check asks nothing again. It is for the check
// command only: Audit asks its own facts.
type cached struct {
	dir  string
	next http.RoundTripper
	// saved and read count the answers that came from the directory and from next.
	saved, read *atomic.Int64
}

// kept is one answer as it is written to the directory.
type kept struct {
	Status int         `json:"status"`
	Header http.Header `json:"header"`
	Body   []byte      `json:"body"`
}

func (c cached) RoundTrip(request *http.Request) (*http.Response, error) {
	var body []byte
	if request.Body != nil {
		var err error
		if body, err = io.ReadAll(request.Body); err != nil {
			return nil, err
		}
		request.Body = io.NopCloser(bytes.NewReader(body))
	}
	named := sha256.Sum256(append([]byte(request.Method+" "+request.URL.String()+"\n"), body...))
	file := filepath.Join(c.dir, hex.EncodeToString(named[:]))
	if data, err := os.ReadFile(file); err == nil {
		var answer kept
		if json.Unmarshal(data, &answer) == nil {
			c.saved.Add(1)
			return &http.Response{StatusCode: answer.Status, Header: answer.Header, Body: io.NopCloser(bytes.NewReader(answer.Body)), Request: request}, nil
		}
	}
	response, err := c.next.RoundTrip(request)
	if err != nil {
		return nil, err
	}
	c.read.Add(1)
	defer response.Body.Close()
	answer := kept{Status: response.StatusCode, Header: response.Header}
	if answer.Body, err = io.ReadAll(response.Body); err != nil {
		return nil, err
	}
	if answer.Status == http.StatusOK || answer.Status == http.StatusNotFound {
		if data, err := json.Marshal(answer); err == nil {
			_ = os.WriteFile(file, data, 0o644) // A cache that cannot be written is no cache.
		}
	}
	response.Body = io.NopCloser(bytes.NewReader(answer.Body))
	return response, nil
}
