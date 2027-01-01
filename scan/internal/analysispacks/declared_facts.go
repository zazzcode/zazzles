package analysispacks

import (
	"maps"
	"reflect"
	"slices"

	"github.com/zazzcode/zazzles/scan/internal/lang"
)

// Declared facts: the names of libraries, frameworks and builtins that a reader matches are
// rows of one file for each language, declared_facts_<language>.go, with javascript for
// JavaScript and TypeScript, because Go leaves a file named _js.go out of the build. A
// reader asks its table where it would have compared strings. A row is the known answer for
// a name; it is never needed to find a weakness (.zazz/standards/general-detection.md).

// Tag names a family or a category shared across families.
type Tag string

// TagCommand marks the process calls that make a record of the family "command".
const TagCommand Tag = "command"

// TagPath marks the file calls that make a record of the family "path".
const TagPath Tag = "path"

// These path member spellings are shared by language rows and the syntax
// parser. Each consumer retains its own rules for matching a receiver.
const (
	// PathResolveName is the resolve member shared by path expressions and method rows.
	PathResolveName = "resolve"
	// PathRelativeToName is the relative path operation in the shared pattern.
	PathRelativeToName = "relative_to"
	// PathIsRelativeToName is the boolean method distinguished within that pattern.
	PathIsRelativeToName = "is_relative_to"
)

// TagXSS marks what an output library, a template engine and a class of markup do to a
// value that a page shows: the family "xss".
const TagXSS Tag = "xss"

// TagCode marks the calls that make a record of the family "code".
const TagCode Tag = "code"

// A content effect describes how a call retains argument dependencies
// and whether it changes an argument.
const tagContentEffect Tag = "content_effect"

// An independent result means the call reads no request source of its own.
const tagIndependentResult Tag = "independent_result"

// TagValidation marks predicates of the validation family.
const TagValidation Tag = "validation"

// tagAuthorization marks model operations in the authorization family.
const tagAuthorization Tag = "authorization"

// tagSQL marks calls matched by the SQL reader.
const tagSQL Tag = "sql"

// tagNoSQL marks database clients in the NoSQL family.
const tagNoSQL Tag = "nosql"

// tagCallback marks operations the reader treats as able to invoke a supplied callable.
const tagCallback Tag = "callback"

// tagControlFlow marks names a reader uses to decide whether execution can continue.
const tagControlFlow Tag = "control_flow"

// tagReceiverRead marks methods a reader ignores when counting writes to the receiver.
const tagReceiverRead Tag = "receiver_read"

// tagReceiverWrite marks methods a reader treats as changing a collection's contents.
const tagReceiverWrite Tag = "receiver_write"

// tagInput marks how a framework exposes request data to an application.
const tagInput Tag = "input"

// tagClientModule marks module roots treated as HTTP client libraries.
const tagClientModule Tag = "client_module"

// tagLanguageRoot marks builtin and standard library roots that rule out a framework interpretation.
const tagLanguageRoot Tag = "language_root"

// tagEntry marks names a framework uses to register or expose a handler.
const tagEntry Tag = "entry"

// tagNameResolution marks names that affect which definition a reference can select.
const tagNameResolution Tag = "name_resolution"

// A language global is a name the language or runtime supplies without an import.
const tagLanguageGlobal Tag = "language_global"

// tagSetting marks a name that identifies a configuration option.
const tagSetting Tag = "setting"

// tagOutbound marks calls in the outbound observation family.
const tagOutbound Tag = "outbound"

// tagLogging groups names used to bind a logger and select calls on it.
const tagLogging Tag = "logging"

// tagDeserialization marks calls in the deserialization family.
const tagDeserialization Tag = "deserialization"

// tagSSRF marks client calls with a network destination.
const tagSSRF Tag = "ssrf"

// tagRedirect marks calls that specify a redirect destination.
const tagRedirect Tag = "redirect"

// TagNumericResult marks calls that return a number through conversion,
// counting or measurement. This describes a result across families.
const TagNumericResult Tag = "numeric_result"

// Table holds the rows of one category of one language: the name as the reader matches it,
// and what the reader holds beside it.
type Table[T any] struct {
	rows map[string]T
}

// Get returns the row of name. It is one map read and allocates nothing.
func (t *Table[T]) Get(name string) (T, bool) {
	row, ok := t.rows[name]
	return row, ok
}

// Names returns the names of the table, sorted. It makes a new list: use it to build an
// index once, not in a loop over scanned code.
func (t *Table[T]) Names() []string { return slices.Sorted(maps.Keys(t.rows)) }

// TableInfo is what the package list holds of a table. It has no row type, so tables of
// every row type are in one list. The count and the names test read it; no reader does.
type TableInfo struct {
	Language lang.Language
	Tag      Tag
	Row      string // the name of the row type, one of its own for each table
	Names    []string
}

var tables []TableInfo

// DeclaredTables lists every table, in the order of declaration.
func DeclaredTables() []TableInfo { return slices.Clone(tables) }

// declare makes a table and enters it in the package list.
func declare[T any](language lang.Language, tag Tag, rows map[string]T) *Table[T] {
	t := &Table[T]{rows: rows}
	tables = append(tables, TableInfo{Language: language, Tag: tag, Row: reflect.TypeFor[T]().Name(), Names: t.Names()})
	return t
}
