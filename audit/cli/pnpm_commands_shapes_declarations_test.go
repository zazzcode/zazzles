//go:build pmintegration

package cli

func pnpmDeclarationShapes() []pnpmShape {
	return []pnpmShape{
		{name: "single exact",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A fix inside the declared range is a refresh set, which has no pnpm command.
		{name: "single caret in range",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "no_command_for_class",
				"package zz-a":         "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		{name: "single caret major",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single tilde",
			files: files{"package.json": app(`"dependencies":{"zz-a":"~1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: with(zzALater, releases{"zz-a": {release("1.1.0")}}), advise: rows{"zz-a": "<1.1.0"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single dev",
			files: files{"package.json": app(`"devDependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single optional",
			files: files{"package.json": app(`"optionalDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A range pnpm add does not write itself. The command was right on both versions.
		{name: "single open range",
			files: files{"package.json": app(`"dependencies":{"zz-a":">=1.0.0 <1.0.1","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single scoped and dotted",
			files:  files{"package.json": app(`"dependencies":{"@zz-scope/dot.js":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"@zz-scope/dot.js": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"@zz-scope/dot.js": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"@zz-scope/dot.js": "<1.0.1"},
			want: rows{
				"dependency @zz-scope/dot.js": "template_unverified",
			}},
	}
}

func pnpmWorkspaceShapes() []pnpmShape {
	return []pnpmShape{
		{name: "workspace root",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "workspace member dev major",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"devDependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "workspace two members one copy",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"devDependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "workspace root and member one copy",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":                 "template_unverified",
				"dependency zz-a in packages/one": "no_command_for_class",
			}},
		// The copy stayed on pnpm 11.
		{name: "workspace dependent in another member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-user":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":    "template_unverified",
				"dependency zz-user in packages/two": "no_command_for_class",
			}},
		{name: "workspace member links a member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-one":"workspace:*"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		// The folder is not one word for a shell. The target was not locked.
		{name: "workspace member folder with a space",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one two/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one two": "template_unverified",
			}},
		{name: "workspace catalog",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalog:\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"catalog:"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "opaque_declaration",
			}},
		// Pnpm rewrote pnpm-workspace.yaml.
		{name: "workspace catalog mode strict",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalogMode: strict\ncatalog:\n  zz-keep: ^1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		// The other member's catalog: declaration is opaque. The copy stayed.
		{name: "workspace catalog mode prefer",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalogMode: prefer\ncatalog:\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"catalog:"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "workspace override of the name",
			files: files{"package.json": app(`"dependencies":{"zz-a":"^1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "overrides:\n  zz-a: 1.0.0\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<2.0.0"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
	}
}

func pnpmWorkspacePatternShapes() []pnpmShape {
	return []pnpmShape{
		{name: "workspace file two patterns no members",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
  - 'apps/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "two patterns with dot",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - '.'
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace file one pattern no members",
			files: files{"package.json": `{"name":"zz-app","version":"1.0.0","private":true,"dependencies":{"zz-a":"1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}
