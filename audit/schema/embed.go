// Package schema holds the published JSON Schemas of the audit bundle files. The files live
// here, beside this embed declaration, because go:embed cannot reach a parent directory;
// audit/internal/schema loads and applies them.
package schema

import "embed"

// Files holds every *.schema.json file of this directory.
//
//go:embed *.schema.json
var Files embed.FS
