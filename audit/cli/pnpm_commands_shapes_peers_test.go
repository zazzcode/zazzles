//go:build pmintegration

package cli

func pnpmPeerResolutionShapes() []pnpmShape {
	return []pnpmShape{
		// The shapes of review pass 2: peers that pnpm resolves again at any install, project files
		// that differ from the lockfile, and a workspace file with patterns and no member.
		{name: "packages peer higher copy elsewhere",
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
    "zz-o": "1.0.0"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-p": "1.1.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-a:
        specifier: 1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0(zz-p@1.0.0)

  packages/two:
    dependencies:
      zz-p:
        specifier: 1.1.0
        version: 1.1.0

packages:

  zz-a@1.0.0:
    resolution: {integrity: sha512-ottfoD6uKoelOT6aI3JgQZHFGqp78LQEzLcBoA9xM+o8tnJVqwfk7NEoB41CYdtd2PPE/9DIr/o7SsbZxn0lAA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-EPixl0vnUK+aDdNwiiUZZ2mbNT497O4yxZgkRoQItdl2kNMJV8AP9hFNTLyWwNHmWd1b/8sHza/Sf+o/aqJdLw==}
    peerDependencies:
      zz-p: ^1.0.0

  zz-p@1.0.0:
    resolution: {integrity: sha512-/FbGmbZ9EEKJIo+79Jmu0gNCsAqZ49N3tjEq6/xJIM4Y2XGgBz9/hH2Ao7b3yglZt1AGetwZaS9HxR2CFb33gA==}

  zz-p@1.1.0:
    resolution: {integrity: sha512-DiCRieEqRgt7xWUG2hUgDPx7Sq6NsdhTJgztKDI2RdLOk1TKuyQ/x+Y4+e3OtAyMbMbueWrDVJGJhz4EgxoqAA==}

snapshots:

  zz-a@1.0.0: {}

  zz-o@1.0.0(zz-p@1.0.0):
    dependencies:
      zz-p: 1.0.0

  zz-p@1.0.0: {}

  zz-p@1.1.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-p": "^1.0.0"}}}, "zz-p": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "packages peer higher copy elsewhere removal", run: true,
			files: files{"index.js": `
`, "package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0"
  }
}
`, "packages/one/index.js": `require('zz-o')
`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "packages/two/index.js": `require('zz-p')
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-p": "1.1.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-a:
        specifier: 1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0(zz-p@1.0.0)

  packages/two:
    dependencies:
      zz-p:
        specifier: 1.1.0
        version: 1.1.0

packages:

  zz-a@1.0.0:
    resolution: {integrity: sha512-ottfoD6uKoelOT6aI3JgQZHFGqp78LQEzLcBoA9xM+o8tnJVqwfk7NEoB41CYdtd2PPE/9DIr/o7SsbZxn0lAA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-EPixl0vnUK+aDdNwiiUZZ2mbNT497O4yxZgkRoQItdl2kNMJV8AP9hFNTLyWwNHmWd1b/8sHza/Sf+o/aqJdLw==}
    peerDependencies:
      zz-p: ^1.0.0

  zz-p@1.0.0:
    resolution: {integrity: sha512-/FbGmbZ9EEKJIo+79Jmu0gNCsAqZ49N3tjEq6/xJIM4Y2XGgBz9/hH2Ao7b3yglZt1AGetwZaS9HxR2CFb33gA==}

  zz-p@1.1.0:
    resolution: {integrity: sha512-DiCRieEqRgt7xWUG2hUgDPx7Sq6NsdhTJgztKDI2RdLOk1TKuyQ/x+Y4+e3OtAyMbMbueWrDVJGJhz4EgxoqAA==}

snapshots:

  zz-a@1.0.0: {}

  zz-o@1.0.0(zz-p@1.0.0):
    dependencies:
      zz-p: 1.0.0

  zz-p@1.0.0: {}

  zz-p@1.1.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-p": "^1.0.0"}}}, "zz-p": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "members own peer higher copy elsewhere",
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
  "peerDependencies": {
    "zz-p": "*"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-p": "1.1.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-a:
        specifier: 1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-p:
        specifier: '*'
        version: 1.0.0

  packages/two:
    dependencies:
      zz-p:
        specifier: 1.1.0
        version: 1.1.0

packages:

  zz-a@1.0.0:
    resolution: {integrity: sha512-ottfoD6uKoelOT6aI3JgQZHFGqp78LQEzLcBoA9xM+o8tnJVqwfk7NEoB41CYdtd2PPE/9DIr/o7SsbZxn0lAA==}

  zz-p@1.0.0:
    resolution: {integrity: sha512-/FbGmbZ9EEKJIo+79Jmu0gNCsAqZ49N3tjEq6/xJIM4Y2XGgBz9/hH2Ao7b3yglZt1AGetwZaS9HxR2CFb33gA==}

  zz-p@1.1.0:
    resolution: {integrity: sha512-DiCRieEqRgt7xWUG2hUgDPx7Sq6NsdhTJgztKDI2RdLOk1TKuyQ/x+Y4+e3OtAyMbMbueWrDVJGJhz4EgxoqAA==}

snapshots:

  zz-a@1.0.0: {}

  zz-p@1.0.0: {}

  zz-p@1.1.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-p": {{Version: "1.0.0"}, {Version: "1.1.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1"}, {Version: "2.0.0"}}, "zz-keep": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
	}
}

func pnpmOptionalPeerShapes() []pnpmShape {
	return []pnpmShape{
		{name: "optpeer fresh of target",
			files: files{"package.json": `{
  "name": "zz-app",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.0",
    "zz-o": "1.0.0"
  }
}
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a": "template_unverified",
			}},
		{name: "optpeer fresh holder in another member",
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
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-keep": {{Version: "1.0.0"}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-a": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}, "zz-m": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-m": "1.0.0"}}}},
			advise: rows{"zz-a": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "stale optional peer target drops child",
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
    "zz-a": "1.0.1"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-keep:
        specifier: ^1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-a:
        specifier: 1.0.1
        version: 1.0.1

  packages/two:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0

packages:

  zz-a@1.0.1:
    resolution: {integrity: sha512-tOOoXsyz9ukLK9wiVpy/FSiUo8hdk023+p/wtv8FqWpL8pB6BJc81mozPtLnM/jZqPJCXa2MydkE7Q24a/ifIw==}

  zz-keep@1.0.0:
    resolution: {integrity: sha512-gqnTAO9W1kwNPlBtC9ZGyEfsUzC9AOb1eKq/j+3UgjvoKmB13XQ/HE2X20lBt1wJPXojmG3Yem2bCLmRSYmznQ==}

  zz-m@1.0.0:
    resolution: {integrity: sha512-yCNp1K4hmzYgtwLxhc4QYtf07SidyIexoIUcMP0iGAmc5Znyim4+SLjx1ek6OeQ2JCHQZ6zsTWNCVQ47B2AtVw==}

  zz-n@1.0.0:
    resolution: {integrity: sha512-BiZ9wKzyNh0GdfC09/ldNlQJ8weypoYwFOuabA3p7ripJYkq8SrgvzJjF/3dvSWw/qXICohJFI5u1i0BU43SyA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-2DRuyZpRhJbNFTJblOyTUvcI11NTiASZdf3ThJT6U+6PLV9N0CaVnUCqVxqPc2lQOJ8l2BLtDqBEj4wwiyfrgA==}
    peerDependencies:
      zz-n: ^1.0.0
    peerDependenciesMeta:
      zz-n:
        optional: true

snapshots:

  zz-a@1.0.1:
    dependencies:
      zz-n: 1.0.0

  zz-keep@1.0.0: {}

  zz-m@1.0.0: {}

  zz-n@1.0.0:
    dependencies:
      zz-m: 1.0.0

  zz-o@1.0.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}, {Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}, "zz-m": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-a": {{Version: "1.0.2"}}, "zz-n": {{Version: "1.0.1", Deps: map[string]string{"zz-m": "1.0.0"}}}},
			advise: rows{"zz-n": "<1.0.1"},
			want: rows{
				"dependency zz-a in packages/one": "template_unverified",
			}},
		{name: "stale optional peer unrelated row",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-keep": "^1.0.0"}}`, "packages/one/package.json": `{
  "name": "zz-one",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-a": "1.0.1"
  }
}
`, "packages/two/package.json": `{
  "name": "zz-two",
  "version": "1.0.0",
  "private": true,
  "dependencies": {
    "zz-o": "1.0.0"
  }
}
`, "pnpm-lock.yaml": `lockfileVersion: '9.0'

settings:
  autoInstallPeers: true
  excludeLinksFromLockfile: false

importers:

  .:
    dependencies:
      zz-keep:
        specifier: ^1.0.0
        version: 1.0.0

  packages/one:
    dependencies:
      zz-a:
        specifier: 1.0.1
        version: 1.0.1

  packages/two:
    dependencies:
      zz-o:
        specifier: 1.0.0
        version: 1.0.0

packages:

  zz-a@1.0.1:
    resolution: {integrity: sha512-tOOoXsyz9ukLK9wiVpy/FSiUo8hdk023+p/wtv8FqWpL8pB6BJc81mozPtLnM/jZqPJCXa2MydkE7Q24a/ifIw==}

  zz-keep@1.0.0:
    resolution: {integrity: sha512-gqnTAO9W1kwNPlBtC9ZGyEfsUzC9AOb1eKq/j+3UgjvoKmB13XQ/HE2X20lBt1wJPXojmG3Yem2bCLmRSYmznQ==}

  zz-m@1.0.0:
    resolution: {integrity: sha512-yCNp1K4hmzYgtwLxhc4QYtf07SidyIexoIUcMP0iGAmc5Znyim4+SLjx1ek6OeQ2JCHQZ6zsTWNCVQ47B2AtVw==}

  zz-n@1.0.0:
    resolution: {integrity: sha512-BiZ9wKzyNh0GdfC09/ldNlQJ8weypoYwFOuabA3p7ripJYkq8SrgvzJjF/3dvSWw/qXICohJFI5u1i0BU43SyA==}

  zz-o@1.0.0:
    resolution: {integrity: sha512-2DRuyZpRhJbNFTJblOyTUvcI11NTiASZdf3ThJT6U+6PLV9N0CaVnUCqVxqPc2lQOJ8l2BLtDqBEj4wwiyfrgA==}
    peerDependencies:
      zz-n: ^1.0.0
    peerDependenciesMeta:
      zz-n:
        optional: true

snapshots:

  zz-a@1.0.1:
    dependencies:
      zz-n: 1.0.0

  zz-keep@1.0.0: {}

  zz-m@1.0.0: {}

  zz-n@1.0.0:
    dependencies:
      zz-m: 1.0.0

  zz-o@1.0.0: {}
`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}, {Version: "1.0.1", Deps: map[string]string{"zz-n": "^1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}, "zz-m": {{Version: "1.0.0"}}, "zz-n": {{Version: "1.0.0", Deps: map[string]string{"zz-m": "1.0.0"}}}, "zz-o": {{Version: "1.0.0", Peers: map[string]string{"zz-n": "^1.0.0"}, OptionalPeers: []string{"zz-n"}}}},
			later:  releases{"zz-keep": {{Version: "2.0.0"}}},
			advise: rows{"zz-keep": "<2.0.0"},
			want: rows{
				"dependency zz-keep": "template_unverified",
			}},
	}
}

func pnpmPeerMetadataShapes() []pnpmShape {
	return []pnpmShape{
		// The shapes of review pass 3: a peer that a release names only in peerDependenciesMeta, project
		// files the capture did not compare with the lockfile, two rows that are each right alone, the
		// empty section pnpm 11 deletes, and an optional dependency that had no matching version when
		// the lockfile was written (on pnpm 11 a later command installs it and a counted copy can stay).
		{name: "target has a peer only in peerDependenciesMeta",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-h": "1.0.0", "zz-keep": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-c": {{Version: "1.0.0"}}, "zz-h": {{Version: "1.0.0", Deps: map[string]string{"zz-c": "1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-h": {{Version: "1.0.1", OptionalPeers: []string{"zz-c"}}}},
			advise: rows{"zz-c": "<9.0.0"},
			want: rows{
				"dependency zz-h": "template_unverified",
			}},
		{name: "new child has such a peer",
			files:  files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-h": "1.0.0", "zz-keep": "1.0.0"}}`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-c": {{Version: "1.0.0"}}, "zz-h": {{Version: "1.0.0", Deps: map[string]string{"zz-c": "1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-h": {{Version: "1.0.1", Deps: map[string]string{"zz-n": "1.0.0"}}}, "zz-n": {{Version: "1.0.0", OptionalPeers: []string{"zz-c"}}}},
			advise: rows{"zz-c": "<9.0.0"},
			want: rows{
				"dependency zz-h": "template_unverified",
			}},
		{name: "another row in another member has such a peer",
			files: files{"package.json": `{"name": "zz-app", "version": "1.0.0", "private": true, "dependencies": {"zz-a": "1.0.0"}}`, "packages/one/package.json": `{"name": "zz-one", "version": "1.0.0", "private": true, "dependencies": {"zz-h": "1.0.0"}}`, "pnpm-workspace.yaml": `packages:
  - 'packages/*'
`},
			first:  releases{"zz-a": {{Version: "1.0.0"}}, "zz-c": {{Version: "1.0.0"}}, "zz-h": {{Version: "1.0.0", Deps: map[string]string{"zz-c": "1.0.0"}}}, "zz-keep": {{Version: "1.0.0"}}},
			later:  releases{"zz-a": {{Version: "1.0.1", OptionalPeers: []string{"zz-c"}}}, "zz-h": {{Version: "1.0.1"}}},
			advise: rows{"zz-a": "<1.0.1", "zz-c": "<9.0.0"},
			want: rows{
				"dependency zz-a":                 "template_unverified",
				"dependency zz-h in packages/one": "template_unverified",
			}},
	}
}
