package usage

import (
	"slices"
	"strings"
)

// convention is a host that loads other packages by a name pattern, without naming them.
type convention struct {
	hosts    []string
	patterns []string
}

// conventions is the convention_loaded table: a dependency matching a pattern is inconclusive
// when one of the hosts is declared. The view-engine row of express and koa is applied
// separately, from the names app.set("view engine", ...) gives.
var conventions = []convention{
	{[]string{"load-grunt-tasks", "matchdep", "jit-grunt"}, []string{"grunt-*", "@*/grunt-*"}},
	{[]string{"gulp-load-plugins"}, []string{"gulp-*"}},
	{[]string{"eslint"}, []string{"eslint-plugin-*", "eslint-config-*", "@*/eslint-plugin*", "@*/eslint-config*", "*eslint-parser*"}},
	{[]string{"@babel/core", "babel-core"}, []string{"@babel/preset-*", "@babel/plugin-*", "babel-plugin-*", "babel-preset-*"}},
	{[]string{"prettier"}, []string{"prettier-plugin-*", "@*/prettier-plugin-*"}},
	{[]string{"jest"}, []string{"jest-environment-*", "jest-*", "ts-jest", "babel-jest"}},
	{[]string{"mocha"}, []string{"mocha-*"}},
	{[]string{"karma"}, []string{"karma-*"}},
	{[]string{"postcss"}, []string{"postcss-*"}},
	{[]string{"webpack"}, []string{"*-loader", "*-webpack-plugin"}},
	{[]string{"rollup"}, []string{"rollup-plugin-*", "@rollup/plugin-*"}},
	{[]string{"vite"}, []string{"vite-plugin-*", "@vitejs/*", "sass", "less", "terser"}},
	{[]string{"next"}, []string{"typescript", "sass", "sharp", "eslint-config-next"}},
	{[]string{"stylelint"}, []string{"stylelint-*"}},
	{[]string{"typescript"}, []string{"tslib", "@tsconfig/*"}},
	{[]string{"nyc"}, []string{"@istanbuljs/*"}},
}

// viewEngineHosts load the view engine app.set("view engine", ...) names.
var viewEngineHosts = []string{"express", "koa"}

// glob matches a pattern whose only wildcard is *, which matches any run of characters.
func glob(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	if !strings.HasPrefix(name, parts[0]) {
		return false
	}
	rest := name[len(parts[0]):]
	for _, part := range parts[1 : len(parts)-1] {
		i := strings.Index(rest, part)
		if i < 0 {
			return false
		}
		rest = rest[i+len(part):]
	}
	last := parts[len(parts)-1]
	return len(rest) >= len(last) && strings.HasSuffix(rest, last)
}

// conventionLoaded reports whether a declared host loads the dependency by convention.
func (s *scanner) conventionLoaded(name string) bool {
	for _, c := range conventions {
		if !slices.ContainsFunc(c.hosts, func(h string) bool { return h != name && s.declared[h] }) {
			continue
		}
		if slices.ContainsFunc(c.patterns, func(p string) bool { return glob(p, name) }) {
			return true
		}
	}
	if slices.ContainsFunc(viewEngineHosts, func(h string) bool { return s.declared[h] }) {
		return slices.Contains(s.viewEngines, name)
	}
	return false
}

// guards lists the codes that make a dependency with no category 1 to 6 match inconclusive.
func (s *scanner) guards(d Dependency, i int, allCategories bool) []string {
	var out []string
	add := func(on bool, code string) {
		if on {
			out = append(out, code)
		}
	}
	add(!s.complete, GuardScanIncomplete)
	add(len(s.mentions[i]) > 0, GuardMentionOnly)
	add((d.HasBin || len(d.Bins) > 0) && !d.BinsKnown, GuardBinUnknown)
	add(s.dynamic, GuardDynamicLoad)
	add(d.Peer, GuardPeerProvider)
	add(s.conventionLoaded(d.Name), GuardConventionLoaded)
	add(strings.HasPrefix(d.Name, "@types/"), GuardTypesPackage)
	add(d.InstallScript, GuardInstallScript)
	add(s.localNames[d.Name] || s.declaredIn[d.Name] > 1, GuardWorkspaceSibling)
	add(s.opaque[d.Name], GuardOpaqueDeclaration)
	add(!allCategories, GuardCategoryUnscanned)
	return out
}

// strippedPrefixes are the prefixes a host strips from a package name when a configuration
// names it, for example eslint's plugins: ["react"] for eslint-plugin-react.
var strippedPrefixes = []string{"eslint-plugin-", "eslint-config-", "babel-plugin-", "babel-preset-", "prettier-plugin-",
	"karma-", "jest-environment-", "stylelint-config-", "remark-", "rehype-"}

// aliasesOf lists the shorter names a host may write for a dependency: the name minus a
// conventional prefix, a scoped plugin or config written as its scope, @babel/preset-x as
// @babel/x, and @types/x (or @types/scope__x) as the package it types.
func aliasesOf(name string) []string {
	var out []string
	scope, base, scoped := "", name, false
	if strings.HasPrefix(name, "@") {
		if i := strings.IndexByte(name, '/'); i > 0 {
			scope, base, scoped = name[:i], name[i+1:], true
		}
	}
	for _, prefix := range strippedPrefixes {
		if short, ok := strings.CutPrefix(base, prefix); ok && short != "" {
			if scoped {
				out = append(out, scope+"/"+short)
			} else {
				out = append(out, short)
			}
		}
	}
	if scoped {
		switch base {
		case "eslint-plugin", "eslint-config", "prettier-plugin", "stylelint-config":
			out = append(out, scope)
		}
		if scope == "@babel" {
			for _, prefix := range []string{"preset-", "plugin-"} {
				if short, ok := strings.CutPrefix(base, prefix); ok && short != "" {
					out = append(out, "@babel/"+short)
				}
			}
		}
		if scope == "@types" {
			if s, n, ok := strings.Cut(base, "__"); ok {
				out = append(out, "@"+s+"/"+n)
			} else {
				out = append(out, base)
			}
		}
	}
	return out
}
