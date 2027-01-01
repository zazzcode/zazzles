package langpy

import (
	"slices"
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
)

func classNamed(t testing.TB, s *pythonSet, name string) pythonDefinition {
	t.Helper()
	m := s.modules["app.py"]
	var found *sitter.Node
	pyWalk(m.tree.RootNode(), func(n *sitter.Node) {
		if n.Kind() == "class_definition" && pyText(m, n.ChildByFieldName("name")) == name {
			if found != nil {
				t.Fatalf("more than one class %s", name)
			}
			found = n
		}
	})
	if found == nil {
		t.Fatalf("missing class %s", name)
	}
	return pythonDefinition{m, found}
}

// The same decorator can let the reader follow a method, keep a function
// local or leave its definition unchanged. These decisions differ.
func TestPythonClassMarks(t *testing.T) {
	for _, tc := range []struct {
		name, imports, mark, qualified string
		keep, language, written        bool
	}{
		{"static", "", "staticmethod", "", true, true, true},
		{"class", "", "classmethod", "", true, true, true},
		{"shadow", "from other import staticmethod", "staticmethod", "other.staticmethod", true, true, true},
		{"raw", "", "functools.cache", "", true, false, false},
		{"foreign", "import other as functools", "functools.cache", "other.cache", true, false, false},
		{"cache", "from functools import cache as store", "store", "functools.cache", true, true, true},
		{"lru", "import functools as ft", "ft.lru_cache(3)", "functools.lru_cache", true, true, true},
		{"aliasShadow", "import functools as f", "f.lru_cache(3)", "", false, false, false},
		{"order", "import functools", "functools.total_ordering", "functools.total_ordering", true, true, true},
		{"prefix", "import functools", "functools.cached_property", "functools.cached_property", false, true, true},
		{"partial", "import functools", "functools.partial(cache)", "functools.partial", false, true, true},
		{"dispatch", "import functools", "functools.singledispatch", "functools.singledispatch", false, true, false},
		{"other", "from other import cache", "cache", "other.cache", false, false, false},
		{"abc", "from abc import abstractmethod as am", "am", "abc.abstractmethod", true, true, true},
		{"typing", "import typing as ty", "ty.sub.final", "typing.sub.final", true, true, true},
		{"contextlib", "import contextlib", "contextlib.contextmanager", "contextlib.contextmanager", true, true, true},
		{"dataclasses", "from dataclasses import dataclass", "dataclass()", "dataclasses.dataclass", true, false, true},
		{"enum", "import enum", "enum.unique", "enum.unique", false, false, false},
		{"unbound", "", "typing.final", "", false, false, false},
		{"similar", "import typingx", "typingx.final", "typingx.final", false, false, false},
		{"case", "", "StaticMethod", "", false, false, false},
		{"property", "", "property", "", false, true, false},
		{"setter", "", "item.setter", "", false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, tc.imports+"\n@"+tc.mark+"\ndef f(x): return x\n")
			m := s.modules["app.py"]
			d := pythonDefinition{m, m.funcs["f"]}
			marks, names := decorators(d.node), decoratorNames(m, d.node)
			if len(marks) != 1 || len(names) != 1 || pyText(m, marks[0]) != tc.mark || s.qualified(m, names[0]) != tc.qualified {
				t.Fatalf("mark %q, names %q, want qualification %q", tc.mark, names, tc.qualified)
			}
			keep, language, written := s.keepsCode(d), s.languageDecorator(m, marks[0]), s.runsAsWritten(d)
			if keep != tc.keep || language != tc.language || written != tc.written {
				t.Fatalf("keep, language, written = %t %t %t, want %t %t %t", keep, language, written, tc.keep, tc.language, tc.written)
			}
		})
	}
}

// baseOf can strip a subscript or call where owner uses the entire text.
func TestPythonClassBases(t *testing.T) {
	for _, tc := range []struct {
		name, imports, base, leaf string
		kind                      baseKind
		outside                   bool
	}{
		{"object", "", "object", "", harmlessBase, false},
		{"abc", "import abc as a", "a.ABC", "ABC", harmlessBase, false},
		{"typing", "import typing as t", "t.inner.Protocol", "Protocol", harmlessBase, false},
		{"enum", "from enum import Enum as E", "E", "Enum", harmlessBase, false},
		{"dataclasses", "import dataclasses", "dataclasses.Record", "Record", harmlessBase, false},
		{"subscript", "from typing import Generic as G", "G[T]", "Generic", harmlessBase, true},
		{"abcCall", "import abc", "abc.ABC()", "ABC", packageBase, false},
		{"typingCall", "import typing", "typing.NamedTuple('X')", "NamedTuple", packageBase, false},
		{"enumCall", "from enum import Enum as E", "E('X')", "Enum", packageBase, true},
		{"dataCall", "import dataclasses as dc", "dc.make_dataclass('X', [])", "make_dataclass", packageBase, false},
		{"tuple", "import collections", "collections.namedtuple('X', [])", "namedtuple", packageBase, true},
		{"contextlib", "import contextlib", "contextlib.Other", "Other", packageBase, true},
		{"case", "import ABC", "ABC.Base", "Base", packageBase, true},
		{"similar", "import enumx", "enumx.Enum", "Enum", packageBase, true},
		{"unbound", "", "abc.ABC", "", unknownBase, true},
		{"unknown", "import other", "other.make()", "make", unknownBase, true},
		{"project", "class Local: pass", "Local", "Local", projectBase, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := pythonHTTPVerbSet(t, tc.imports+"\nclass Child("+tc.base+", metaclass=Meta): pass\n")
			c := classNamed(t, s, "Child")
			bases := s.basesOf(c)
			if len(bases) != 1 {
				t.Fatalf("got %d bases", len(bases))
			}
			b := bases[0]
			if b.kind != tc.kind || b.name != tc.leaf || b.certain != (tc.kind == projectBase) {
				t.Fatalf("base %q = %+v, want kind %d name %q", tc.base, b, tc.kind, tc.leaf)
			}
			facts := s.classes()
			contains := func(list []pythonDefinition) bool {
				return slices.ContainsFunc(list, func(d pythonDefinition) bool { return d.key() == c.key() })
			}
			if contains(facts.named[tc.leaf]) != (tc.kind == packageBase) || contains(facts.loose) != (tc.kind == unknownBase) {
				t.Fatalf("wrong class index for %q", tc.base)
			}
			if tc.kind == projectBase {
				local := classNamed(t, s, "Local")
				if b.class.key() != local.key() || !contains(facts.extends[local.key()]) {
					t.Fatal("lost local class")
				}
			}
			if o := s.owner(c); o.outside != tc.outside || o.doubt != nil {
				t.Fatalf("owner outside = %t, doubt = %v", o.outside, o.doubt)
			}
		})
	}
}

func TestPythonStandardClassModules(t *testing.T) {
	for _, name := range []string{"abc", "typing", "dataclasses", "enum", "contextlib"} {
		if !standardName(name+".Item") || standardName(name+"x.Item") {
			t.Errorf("standard module boundary %q", name)
		}
	}
	if standardName("http.client.HTTPConnection") || standardName("urllib.request.Request") {
		t.Error("client exception lost")
	}
}
