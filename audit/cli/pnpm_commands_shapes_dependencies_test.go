//go:build pmintegration

package cli

func pnpmParentAndPeerShapes() []pnpmShape {
	return []pnpmShape{
		{name: "parent replaces child",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "1.0.1")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "template_unverified",
			}},
		// The parent's new release admits the locked child, so pnpm keeps it and the row does not count it.
		{name: "parent admits locked child",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "^1.0.0")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "template_unverified",
				"package zz-child":     "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		// Both versions handled this single project. In "workspace dependent in
		// another member" pnpm 11 retained the copy. Compare "workspace dependent
		// in the same member", where both versions removed it.
		{name: "single with a dependent of the copy",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-user": "no_command_for_class",
			}},
		{name: "single with another version of the name",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`)},
			first:  releases{"zz-a": {release("0.9.0"), release("1.0.0")}, "zz-user": {release("1.0.0", "zz-a", "^0.9.0")}},
			later:  releases{"zz-a": {release("0.9.1"), release("1.0.1")}},
			advise: rows{"zz-a": ">=1.0.0 <1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single peer of another dependency",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "template_unverified",
				"dependency zz-plugin": "no_command_for_class",
			}},
		// Declared as a peer only. pnpm 11 added a second declaration, pnpm 12 locked nothing.
		{name: "single peer only",
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A peer and a development dependency. The command was right on both versions.
		{name: "single peer and dev",
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"devDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// An npm: alias. The command installed the unrelated package that has the alias's name.
		{name: "single alias",
			files: files{"package.json": app(`"dependencies":{"zz-alias":"npm:zz-a@1.0.0","zz-keep":"^1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-alias": {release("1.0.0")}}),
			later: with(zzALater, releases{"zz-alias": {release("1.0.1")}}), advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-alias": "template_unverified",
			}},
	}
}

func pnpmWorkspaceDependencyShapes() []pnpmShape {
	return []pnpmShape{
		{name: "single deep peer",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-host": {release("1.0.0", "zz-plugin", "1.0.0")}, "zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "no_command_for_class",
			}},
		// A member that does not declare the copy reaches the peer's owner. The copy stayed on pnpm 12.
		{name: "workspace peer dependent in a member without the declaration",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "workspace peer dependent in the same member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-keep":"^1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-plugin in packages/one": "no_command_for_class",
			}},
		// The command was right on both versions.
		{name: "workspace dependent in the same member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":    "template_unverified",
				"dependency zz-user in packages/one": "no_command_for_class",
			}},
		// The other member's range admits the target, and pnpm keeps its copy unless it is edited too.
		{name: "workspace two members other range admits",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		// A catalog entry for the package that no member uses. The target was not locked on pnpm 11.
		{name: "workspace catalog entry for another package",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"catalog:"}`),
				"pnpm-workspace.yaml":       workspaceFile + "catalog:\n  zz-keep: ^1.0.0\n  zz-a: 1.0.0\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "workspace override of another package",
			files: files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "overrides:\n  zz-keep: 1.0.0\n"},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "1.0.0")}, "zz-child": {release("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "1.0.1", "zz-keep", "^1.0.0")}, "zz-child": {release("1.0.1")}, "zz-keep": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-parent": "template_unverified",
			}},
	}
}

func pnpmUpgradeAndRemovalShapes() []pnpmShape {
	return []pnpmShape{
		// The release of zz-host starts to depend on zz-a. Right on both versions in a single project.
		{name: "two rows the first installs a dependent of the second",
			files:  files{"package.json": app(`"dependencies":{"zz-host":"1.0.0","zz-a":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "template_unverified",
			}},
		// With zz-host applied first, the copy of zz-a stayed on pnpm 11.
		{name: "workspace two rows the first installs a dependent of the second",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-host":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/two":    "template_unverified",
				"dependency zz-host in packages/one": "template_unverified",
			}},
		{name: "parent shares a child with another dependency",
			files:  files{"package.json": app(`"dependencies":{"zz-parent":"1.0.0","zz-other":"1.0.0"}`)},
			first:  releases{"zz-parent": {release("1.0.0", "zz-child", "^1.0.0")}, "zz-other": {release("1.0.0", "zz-child", "^1.0.0")}, "zz-child": {release("1.0.0")}},
			later:  releases{"zz-parent": {release("1.0.1", "zz-child", "^1.0.1")}, "zz-child": {release("1.0.1")}},
			advise: rows{"zz-child": "<1.0.1"},
			want: rows{
				"dependency zz-other":  "no_command_for_class",
				"dependency zz-parent": "no_command_for_class",
				"package zz-child":     "template_unverified",
				"set refresh-in-range": "template_unverified",
			}},
		{name: "workspace unused in two members", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile, "index.js": "require('zz-keep')\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"devDependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "no_command_for_class",
				"dependency zz-a in packages/two": "no_command_for_class",
			}},
		{name: "single unused with a dependent", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-user":"1.0.0"}`), "index.js": "require('zz-user')\n"},
			first: with(zzAFirst, releases{"zz-user": {release("1.0.0", "zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-user": "no_command_for_class",
			}},
		{name: "single unused peer and dev", run: true,
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"devDependencies":{"zz-a":"1.0.0"},"dependencies":{"zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
	}
}

func pnpmSharedDependencyShapes() []pnpmShape {
	return []pnpmShape{
		{name: "workspace two members declare and both have the peer owner",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-a":"^1.0.0","zz-plugin":"1.0.0"}`)},
			first: with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-a in packages/two":      "no_command_for_class",
				"dependency zz-plugin in packages/one": "no_command_for_class",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "two rows the release of one has the other as a peer",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-plugin":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-plugin": {release("1.0.0", "peer:zz-a", "^1.0.0")}}),
			later:  with(zzALater, releases{"zz-plugin": {release("1.0.1", "peer:zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-plugin": "<1.0.1"},
			want: rows{
				"dependency zz-a":      "template_unverified",
				"dependency zz-plugin": "template_unverified",
			}},
		{name: "workspace two rows the release of one has the other as a peer in another member",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile,
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`),
				"packages/two/package.json": member("zz-two", `"dependencies":{"zz-plugin":"1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-plugin": {release("1.0.0")}}),
			later:  with(zzALater, releases{"zz-plugin": {release("1.0.1", "peer:zz-a", "^1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-plugin": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one":      "template_unverified",
				"dependency zz-plugin in packages/two": "no_command_for_class",
			}},
		{name: "two rows apart",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-host":"1.0.0"},"devDependencies":{"zz-keep":"^1.0.0"}`)},
			first:  with(zzAFirst, releases{"zz-host": {release("1.0.0", "zz-keep", "^1.0.0")}}),
			later:  with(zzALater, releases{"zz-host": {release("1.0.1", "zz-keep", "^1.0.0", "zz-new", "^1.0.0")}, "zz-new": {release("1.0.0")}}),
			advise: rows{"zz-a": "<1.0.1", "zz-host": "<1.0.1"},
			want: rows{
				"dependency zz-a":    "template_unverified",
				"dependency zz-host": "template_unverified",
			}},
		// The lock graph has an edge Audit does not resolve, and what the folder requires is not in it.
		{name: "single with a folder dependency",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-local":"file:./local"}`),
				"local/package.json": member("zz-local", `"dependencies":{"zz-a":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single unused peer and production", run: true,
			files: files{"package.json": app(`"peerDependencies":{"zz-a":"^1.0.0"},"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "no_command_for_class",
			}},
		{name: "workspace unused in a member", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": workspaceFile, "index.js": "require('zz-keep')\n",
				"packages/one/package.json": member("zz-one", `"devDependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
	}
}

func pnpmRowInteractionAndRemovalShapes() []pnpmShape {
	return []pnpmShape{
		{name: "two rows move a peer",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-b": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-b": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-b": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.0.0"}}}, "zz-m": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}}}, "zz-n": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-b": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
				"dependency zz-b": "template_unverified",
			}},
		{name: "two rows move a peer up",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-b": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-b": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-b": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.1.0"}}}, "zz-m": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}}}, "zz-n": {{Version: "1.0.0"}, {Version: "1.1.0", Deprecated: "x"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-b": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
				"dependency zz-b": "template_unverified",
			}},
		{name: "two rows link an optional peer",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-b": "1.0.0", "zz-keep": "^1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-b": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}, "zz-b": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.0.0"}}}, "zz-n": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-b": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
				"dependency zz-b": "template_unverified",
			}},
		{name: "empty section",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0", "zz-a": "1.0.0"}, "devDependencies": {}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "the counted copy stays on pnpm 11",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0", "zz-u": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-u": {{Version: "1.0.0", Optional: map[string]string{"zz-o": "^2.0.0"}}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}}, "zz-o": {{Version: "2.0.0", Deps: map[string]string{"zz-a": "1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single unused", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "index.js": "require('zz-keep')\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}
