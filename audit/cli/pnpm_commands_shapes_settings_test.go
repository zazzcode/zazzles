//go:build pmintegration

package cli

func pnpmProjectSettingsShapes() []pnpmShape {
	return []pnpmShape{
		// A hook can change what any package requires.
		{name: "single pnpmfile",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`),
				".pnpmfile.cjs": "module.exports = { hooks: { readPackage(pkg) { return pkg } } }\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// A setting in .npmrc.
		{name: "single npmrc save prefix",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), ".npmrc": "save-prefix=~\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		// No script of the project or of a package runs (also the two shapes with an allowed build script).
		{name: "single root script",
			files: files{"package.json": app(`"scripts":{"preinstall":"touch zz-script-ran","postinstall":"touch zz-script-ran","prepare":"touch zz-script-ran"},"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single settings file only",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "onlyBuiltDependencies:\n  - zz-keep\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}

func pnpmPinnedVersionAndBuildShapes() []pnpmShape {
	return []pnpmShape{
		// Pnpm 12 writes a second lockfile document for its own pinned version.
		{name: "single pinned package manager", pin: true,
			files: files{"package.json": app(`"packageManager":"pnpm@{pnpm}","dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single allowed build script",
			files:  files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "allowBuilds:\n  zz-a: true\n"},
			first:  releases{"zz-a": {scripted("1.0.0")}, "zz-keep": {release("1.0.0")}},
			later:  releases{"zz-a": {scripted("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "single unused beside an allowed build script", run: true,
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`), "pnpm-workspace.yaml": "allowBuilds:\n  zz-keep: true\n",
				"index.js": "require('zz-keep')\n"},
			first:  releases{"zz-a": {release("1.0.0")}, "zz-keep": {scripted("1.0.0")}},
			later:  releases{"zz-a": {release("1.0.1")}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "workspace with every setting the check covers",
			files: files{"package.json": app(`"dependencies":{"zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml":       workspaceFile + "overrides:\n  zz-keep: 1.0.0\nallowBuilds:\n  zz-keep: true\nminimumReleaseAge: 1440\nminimumReleaseAgeExclude:\n  - zz-keep\n",
				".npmrc":                    "# no setting\n",
				"packages/one/package.json": member("zz-one", `"dependencies":{"zz-a":"1.0.0"}`)},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "single older build settings",
			files: files{"package.json": app(`"dependencies":{"zz-a":"1.0.0","zz-keep":"^1.0.0"}`),
				"pnpm-workspace.yaml": "onlyBuiltDependencies:\n  - zz-keep\nignoredBuiltDependencies:\n  - zz-a\n"},
			first: zzAFirst, later: zzALater, advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}
