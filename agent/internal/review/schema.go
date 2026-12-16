package review

import _ "embed"

// Schema is the JSON schema of review requests and log lines. The published
// copy in docs/agent/schema/ must equal it.
//
//go:embed schema.json
var Schema []byte
