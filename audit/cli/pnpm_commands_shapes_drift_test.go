//go:build pmintegration

package cli

func pnpmLockfileDriftShapes() []pnpmShape {
	return []pnpmShape{
		{name: "drift override added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-u": "1.0.0"
  }
}
`},
			edit: files{"pnpm-workspace.yaml": `overrides:
  zz-x: 1.0.1
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift override dropped",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-u": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `overrides:
  zz-x: 1.0.0
`},
			edit: files{"pnpm-workspace.yaml": `allowBuilds:
  zz-x: true
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.1.0"}}}, "zz-x": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift member added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "^1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-x": "^1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "drift member added root row",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-x": "^1.0.0",
    "zz-a": "1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift peer added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`},
			edit: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  },
  "peerDependencies": {
    "zz-x": "^1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift peer range changed",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  },
  "peerDependencies": {
    "zz-x": "^1.0.0"
  }
}
`},
			edit: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  },
  "peerDependencies": {
    "zz-x": "^2.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "2.0.0"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "drift member no longer matched",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-keep": "^1.0.0"
  }
}
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"pnpm-workspace.yaml": `packages:
  - 'apps/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "drift scoped override added",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-u": "1.0.0"
  }
}
`},
			edit: files{"pnpm-workspace.yaml": `overrides:
  zz-u>zz-x: 1.0.1
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Deps: map[string]string{"zz-x": "^1.0.0"}}}, "zz-x": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}, "zz-x": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}

func pnpmProjectEditShapes() []pnpmShape {
	return []pnpmShape{
		{name: "member with package.yaml declares the copy",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit: files{"packages/two/package.yaml": `name: zz-two
version: 1.0.0
dependencies:
  zz-a: ^1.0.0
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "member with package.json5",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/two/package.json5": `{name:'zz-two',version:'1.0.0',dependencies:{'zz-keep':'^1.0.0'}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "injected added",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}, "dependenciesMeta": {"zz-one": {"injected": true}}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "publish directory added",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}, "publishConfig": {"directory": "dist", "linkDirectory": true}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "member renamed",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:*"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/one/package.json": `{"name": "zz-uno", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "member version raised",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/two/package.json": `{"name": "zz-two", "version": "1.0.0", "private": true, "dependencies": {"zz-one": "workspace:^1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			edit:   files{"packages/one/package.json": `{"name": "zz-one", "version": "2.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":   "template_unverified",
				"dependency zz-one in packages/two": "no_command_for_class",
			}},
		{name: "lockfile range under an override pnpm 11",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-ab": "~1.0.0", "@zz-a/b": "1.0.0"}}`, "pnpm-workspace.yaml": `overrides:
  'zz1': ^1.0.0
`},
			first:  releases{"@zz-a/b": {{Version: "1.0.0"}}, "@zz/a": {{Version: "1.0.0"}}, "zz-a": {{Version: "1.0.0"}, {Version: "1.2.0-rc.1"}}, "zz-a_b": {{Version: "1.0.0", Deps: map[string]string{"@zz/a": "^1.0.0", "zz-a": "^1.0.0", "zz-ab": "*", "zz.a": "~1.0.0"}}}, "zz-ab": {{Version: "1.0.0"}}, "zz.a": {{Version: "1.0.0", Deps: map[string]string{"@zz/a": "~1.0.0", "zz-ab": "~1.0.0"}}}, "zz1": {{Version: "1.0.0", Deps: map[string]string{"@zz/a": "^1.0.0"}}}},
			mid:    releases{"zz-ab": {{Version: "1.1.1", Deps: map[string]string{"zz-new-x": "^1.0.0"}, Deprecated: "old"}}, "zz-n": {{Version: "1.0.1"}}, "zz-new-x": {{Version: "1.0.0", Scripts: map[string]string{"postinstall": "touch \"$INIT_CWD/zz-script-ran\""}}}, "zz.a": {{Version: "1.0.1", Deps: map[string]string{"@zz-a/b": "1.0.0"}, Optional: map[string]string{"zz-n": "^1.0.1"}}}, "zz1": {{Version: "1.1.1", Optional: map[string]string{"zz-new-x": "~1.0.0"}}}},
			steps:  []string{"pnpm add --ignore-scripts 'zz1@1.1.1'"},
			later:  releases{"@zz-a/b": {{Version: "1.0.1"}, {Version: "1.1.1"}, {Version: "2.0.0", Deps: map[string]string{"zz-n": "1.x", "zz-new-x": "1.0.0"}}, {Version: "2.0.1", Deps: map[string]string{"zz-new-x": "^1.0.0"}, Optional: map[string]string{"zz-a": "2.0.1"}, Deprecated: "old"}}, "@zz/a": {{Version: "1.3.0-rc.1", Deps: map[string]string{"zz-new-x": "^1.0.0"}}, {Version: "2.0.0", Deps: map[string]string{"zz-new-x": "^1.0.0 || ^9.0.0", "zz1": "2.0.0"}, Optional: map[string]string{"zz-a": "^1.2.0-rc.1"}}, {Version: "2.0.1", Deps: map[string]string{"zz-new-x": "~1.0.0"}, Optional: map[string]string{"zz-a": "1.2.0-rc.1"}}}, "zz-a": {{Version: "2.0.1"}}, "zz-a_b": {{Version: "1.0.1", Deps: map[string]string{"@zz-a/b": "~1.1.1", "@zz/a": "^1.3.0-rc.1", "zz-a": "1.2.0-rc.1", "zz-new-x": "^1.0.0", "zz1": "^1.0.0"}}, {Version: "1.1.1", Deps: map[string]string{"zz-ab": "^1.0.0", "zz-n": "~1.0.1", "zz-new-x": "1.0.0", "zz1": "1.x"}, Optional: map[string]string{"@zz-a/b": "~1.1.1"}}, {Version: "2.0.1", Deps: map[string]string{"zz-new-x": "*", "zz.a": ">=1.1.1"}, Optional: map[string]string{"zz1": "2.0.1"}}}, "zz-ab": {}, "zz.a": {{Version: "1.1.1", Deps: map[string]string{"zz-n": "1.x", "zz1": "~1.0.0"}}, {Version: "2.0.0", Deps: map[string]string{"zz-a": "1.2.0-rc.1", "zz-n": "~1.0.1"}, Optional: map[string]string{"zz-ab": "^1.1.1"}}}, "zz1": {{Version: "2.0.0", Deps: map[string]string{"zz-new-x": "1.0.0"}}, {Version: "2.0.1", Deps: map[string]string{"zz-a": "1.2.0-rc.1", "zz-new-x": "~1.0.0"}}}},
			advise: rows{"@zz-a/b": "<1.0.1"},
			want: rows{
				"dependency @zz-a/b": "template_unverified",
			}},
		{name: "release age policy raised", age: true,
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0", "zz-a": "1.0.0", "zz-y": "^1.0.0"}}`, "pnpm-workspace.yaml": `minimumReleaseAge: 0
`},
			edit: files{"pnpm-workspace.yaml": `minimumReleaseAge: 1440
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-y": {{Version: "1.0.0", Hours: 2}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}
