package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestUsage(t *testing.T) {
	const codex = `{"type":"turn.completed","usage":{"input_tokens":1000,"cached_input_tokens":700,"output_tokens":11,"reasoning_output_tokens":4}}`
	const claude = `{"type":"result","subtype":"success","is_error":false,"usage":{"input_tokens":200,"cache_creation_input_tokens":100,"cache_read_input_tokens":700,"output_tokens":11},"result":"SECRET"}`
	items := strings.Repeat(`{"type":"item.completed","item":{"text":"SECRET"},"usage":{"input_tokens":777}}`+"\n", 2)
	for _, tc := range []struct{ name, client, input, want string }{
		{"codex", "codex", items + codex, `{"version":1,"client":"codex","total_input":1000,"cache_reads":700,"non_read_input":300,"output":11}`},
		{"claude", "claude", claude, `{"version":1,"client":"claude","total_input":1000,"cache_reads":700,"non_read_input":300,"output":11,"cache_writes":100}`},
		{"zero", "codex", `{"type":"turn.completed","usage":{"input_tokens":0,"cached_input_tokens":0,"output_tokens":0,"cache_write_input_tokens":0}}`, `{"version":1,"client":"codex","total_input":0,"cache_reads":0,"non_read_input":0,"output":0,"cache_writes":0}`},
		{"empty", "codex", "", ""},
		{"missing terminal", "codex", items, ""},
		{"failed turn", "codex", `{"type":"turn.failed","message":"SECRET"}`, ""},
		{"two totals", "codex", codex + "\n" + codex, ""},
		{"second start", "codex", strings.Repeat(`{"type":"turn.started"}`+"\n", 2) + codex, ""},
		{"two results", "claude", claude + "\n" + claude, ""},
		{"trailing", "codex", codex + "\nSECRET", ""},
		{"truncated", "claude", claude[:len(claude)-1], ""},
		{"invalid", "claude", strings.Replace(claude, "false", "true", 1), ""},
		{"failed", "claude", strings.Replace(claude, "success", "error_max_turns", 1), ""},
		{"missing read", "codex", strings.Replace(codex, "cached_input_tokens", "reads", 1), ""},
		{"missing writes", "claude", strings.Replace(claude, "cache_creation_input_tokens", "writes", 1), ""},
		{"null", "codex", strings.Replace(codex, "700", "null", 1), ""},
		{"fraction", "codex", strings.Replace(codex, "700", "0.5", 1), ""},
		{"negative", "claude", strings.Replace(claude, "200", "-1", 1), ""},
		{"overflow", "claude", strings.Replace(claude, "200", "9223372036854775807", 1), ""},
		{"too large", "codex", strings.Replace(codex, "1000", "18446744073709551616", 1), ""},
		{"impossible", "codex", strings.Replace(codex, "700", "1001", 1), ""},
		{"duplicate counter", "codex", strings.Replace(codex, "700", `700,"cached_input_tokens":5`, 1), ""},
		{"unknown schema", "codex", `{"type":"usage.v2","usage":{}}`, ""},
		{"negative reasoning", "codex", strings.Replace(codex, "tokens\":4", "tokens\":-3", 1), ""},
		{"excess reasoning", "codex", strings.Replace(codex, "tokens\":4", "tokens\":99", 1), ""},
		{"unknown codex count", "codex", strings.Replace(codex, "1000", `1000,"additional_input_tokens":30`, 1), ""},
		{"unknown claude count", "claude", strings.Replace(claude, "200", `200,"new_input_tokens":501`, 1), ""},
		{"negative web calls", "claude", strings.Replace(claude, "200", `200,"server_tool_use":{"web_search_requests":-1}`, 1), ""},
		{"bad cache breakdown", "claude", strings.Replace(claude, "200", `200,"cache_creation":{"ephemeral_5m_input_tokens":101,"ephemeral_1h_input_tokens":0}`, 1), ""},
		{"known claude details", "claude", strings.Replace(claude, "200", `200,"service_tier":"standard","cache_creation":{"ephemeral_5m_input_tokens":90,"ephemeral_1h_input_tokens":10},"server_tool_use":{"web_search_requests":1,"web_fetch_requests":0}`, 1), `{"version":1,"client":"claude","total_input":1000,"cache_reads":700,"non_read_input":300,"output":11,"cache_writes":100}`},
		{"unknown client", "antigravity", codex, ""},
		{"wrong format", "claude", codex, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, err bytes.Buffer
			code := run([]string{"usage", tc.client}, strings.NewReader(tc.input), &out, &err)
			if tc.want == "" {
				if code != 2 || out.Len() != 0 || err.Len() == 0 || strings.Contains(err.String(), "SECRET") {
					t.Fatalf("code %d stdout %q stderr %q", code, out.String(), err.String())
				}
			} else if code != 0 || strings.TrimSpace(out.String()) != tc.want || err.Len() != 0 {
				t.Fatalf("code %d stdout %q stderr %q", code, out.String(), err.String())
			}
		})
	}
}
