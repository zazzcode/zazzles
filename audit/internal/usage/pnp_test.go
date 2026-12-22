package usage_test

import (
	"strings"
	"testing"

	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

// fakePnP is a small stand-in for the loader Yarn Plug'n'Play writes on install: it names
// every installed package, so a read would count a declared dependency as mentioned.
const fakePnP = `#!/usr/bin/env node
/* eslint-disable */
"use strict";
const RAW_RUNTIME_STATE = '{"packageRegistryData":[["zz-dep",[["npm:1.0.0",{"packageLocation":"./.yarn/cache/zz-dep-npm-1.0.0-0a1b2c.zip/node_modules/zz-dep/"}]]]]}';
`

// TestUsageSkipsYarnPnPFiles: Yarn Plug'n'Play's generated install files are never read, at
// any directory level, like lockfiles, so they neither reference a dependency nor make the
// scan incomplete when they are larger than the per-file limit.
func TestUsageSkipsYarnPnPFiles(t *testing.T) {
	names := []string{".pnp.cjs", ".pnp.js", ".pnp.loader.mjs", ".pnp.data.json"}
	t.Run("small files add no reference", func(t *testing.T) {
		files := map[string]string{"src/index.js": "module.exports = 1;\n"}
		for _, name := range names {
			files[name] = fakePnP
			files["packages/a/"+name] = fakePnP
		}
		c := counting(tree(files))
		res := Scan(c, Request{Root: ".", Dependencies: named("zz-dep")})
		if r := res.Dependencies["zz-dep"]; !res.Complete || r.Status != StatusNotFound || len(r.Mentions) != 0 {
			t.Fatalf("complete %v limit %q: %+v", res.Complete, res.Limit, r)
		}
		for name := range c.opens {
			if name != "src/index.js" {
				t.Errorf("read %s", name)
			}
		}
	})
	t.Run("a file over the size limit does not make the scan incomplete", func(t *testing.T) {
		files := map[string]string{"src/index.js": "module.exports = 1;\n", ".pnp.cjs": fakePnP + strings.Repeat("// padding\n", 64)}
		res := Scan(tree(files), Request{Root: ".", Dependencies: named("zz-dep"), Limits: Limits{FileBytes: 256}})
		if r := res.Dependencies["zz-dep"]; !res.Complete || res.Limit != "" || r.Status != StatusNotFound {
			t.Fatalf("complete %v limit %q: %+v", res.Complete, res.Limit, r)
		}
	})
	t.Run("a hand-written file with a similar name is read", func(t *testing.T) {
		res := scanTree(map[string]string{"src/pnp.cjs": "require('zz-dep');\n"}, named("zz-dep")...)
		if r := res.Dependencies["zz-dep"]; r.Status != StatusReferenced {
			t.Fatalf("%+v", r)
		}
	})
}
