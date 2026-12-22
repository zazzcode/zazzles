package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"math"
)

type usageRecord struct {
	Version int    `json:"version"`
	Client  string `json:"client"`
	Total   int64  `json:"total_input"`
	Reads   int64  `json:"cache_reads"`
	NonRead int64  `json:"non_read_input"`
	Output  int64  `json:"output"`
	Writes  *int64 `json:"cache_writes,omitempty"`
}

var invalidUsage = errors.New("expected one successful run with valid token counters")

func readUsage(client string, in io.Reader) (usageRecord, error) {
	switch client {
	case "codex":
		return codexUsage(in)
	case "claude":
		return claudeUsage(in)
	default:
		return usageRecord{}, errors.New("unsupported usage client")
	}
}

func validCounts(counts ...*int64) bool {
	for _, v := range counts {
		if v == nil || *v < 0 {
			return false
		}
	}
	return true
}

func codexUsage(in io.Reader) (usageRecord, error) {
	// Each event is independent. Never accumulate item usage or emit a partial
	// result before ruling out a second turn, a failure or truncated input.
	dec := jsontext.NewDecoder(in)
	var thread, started, finished bool
	var result usageRecord
	for {
		var event struct {
			Type  string         `json:"type"`
			Usage jsontext.Value `json:"usage"`
		}
		err := json.UnmarshalDecode(dec, &event)
		if err == io.EOF && finished {
			return result, nil
		}
		if err != nil || finished {
			return usageRecord{}, invalidUsage
		}
		switch event.Type {
		case "thread.started":
			if thread || started {
				return usageRecord{}, invalidUsage
			}
			thread = true
		case "turn.started":
			if started {
				return usageRecord{}, invalidUsage
			}
			started = true
		case "item.started", "item.updated", "item.completed":
			continue
		case "turn.completed":
			result, err = codexCounters(event.Usage)
			if err != nil {
				return usageRecord{}, err
			}
			finished = true
		default:
			return usageRecord{}, invalidUsage
		}
	}
}

// Ignore unrelated result metadata, but require review of any new accounting
// fields before accepting a total from a different client schema.
func codexCounters(data jsontext.Value) (usageRecord, error) {
	var u struct {
		Input     *int64 `json:"input_tokens"`
		Cached    *int64 `json:"cached_input_tokens"`
		Output    *int64 `json:"output_tokens"`
		Writes    *int64 `json:"cache_write_input_tokens"`
		Reasoning *int64 `json:"reasoning_output_tokens"`
	}
	if err := json.Unmarshal(data, &u, json.RejectUnknownMembers(true)); err != nil ||
		!validCounts(u.Input, u.Cached, u.Output) || *u.Input < *u.Cached ||
		(u.Writes != nil && *u.Writes < 0) ||
		(u.Reasoning != nil && (*u.Reasoning < 0 || *u.Reasoning > *u.Output)) {
		return usageRecord{}, invalidUsage
	}
	return usageRecord{
		Version: 1, Client: "codex", Total: *u.Input, Reads: *u.Cached,
		NonRead: *u.Input - *u.Cached, Output: *u.Output, Writes: u.Writes,
	}, nil
}

func claudeUsage(in io.Reader) (usageRecord, error) {
	var result struct {
		Type    string         `json:"type"`
		Subtype string         `json:"subtype"`
		Failed  *bool          `json:"is_error"`
		Usage   jsontext.Value `json:"usage"`
	}
	if err := json.UnmarshalRead(in, &result); err != nil || result.Type != "result" || result.Subtype != "success" || result.Failed == nil || *result.Failed {
		return usageRecord{}, invalidUsage
	}
	var u struct {
		Input  *int64 `json:"input_tokens"`
		Writes *int64 `json:"cache_creation_input_tokens"`
		Reads  *int64 `json:"cache_read_input_tokens"`
		Output *int64 `json:"output_tokens"`
		Tier   string `json:"service_tier"`
		Geo    string `json:"inference_geo"`
		Speed  string `json:"speed"`
		Tools  *struct {
			Search uint64 `json:"web_search_requests"`
			Fetch  uint64 `json:"web_fetch_requests"`
		} `json:"server_tool_use"`
		Creation *struct {
			Short *int64 `json:"ephemeral_5m_input_tokens"`
			Long  *int64 `json:"ephemeral_1h_input_tokens"`
		} `json:"cache_creation"`
	}
	if err := json.Unmarshal(result.Usage, &u, json.RejectUnknownMembers(true)); err != nil ||
		!validCounts(u.Input, u.Writes, u.Reads, u.Output) || *u.Input > math.MaxInt64-*u.Writes {
		return usageRecord{}, invalidUsage
	}
	if c := u.Creation; c != nil && (!validCounts(c.Short, c.Long) || *u.Writes-*c.Short != *c.Long) {
		return usageRecord{}, invalidUsage
	}
	// Claude reports disjoint fresh, creation and read counts.
	nonRead := *u.Input + *u.Writes
	if nonRead > math.MaxInt64-*u.Reads {
		return usageRecord{}, invalidUsage
	}
	return usageRecord{Version: 1, Client: "claude", Total: nonRead + *u.Reads, Reads: *u.Reads, NonRead: nonRead, Output: *u.Output, Writes: u.Writes}, nil
}
