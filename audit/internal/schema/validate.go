package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Mode selects how strictly a document is checked.
type Mode int

const (
	// Current applies every rule of the schema.
	Current Mode = iota
	// Legacy treats additionalProperties as true on every object and requires only the
	// top-level schema identifier; types, enums, constants and patterns of known properties
	// still apply.
	Legacy
)

func (m Mode) String() string {
	if m == Legacy {
		return "legacy"
	}
	return "current"
}

// Error is the first rule a document breaks, located by its JSON pointer.
type Error struct {
	Pointer string
	Message string
}

const unknownProperty, missingProperty = "unknown property", "missing required property "

// OtherFields says that the document has other fields than this build writes, and not a wrong value.
func (e *Error) OtherFields() bool {
	return e.Message == unknownProperty || strings.HasPrefix(e.Message, missingProperty)
}

func (e *Error) Error() string {
	pointer := e.Pointer
	if pointer == "" {
		pointer = "/"
	}
	return pointer + ": " + e.Message
}

// keywords is the closed subset a schema may use; any other keyword fails compilation.
var keywords = []string{"$schema", "$id", "$defs", "$ref", "type", "properties", "required",
	"additionalProperties", "items", "enum", "const", "oneOf", "minimum", "minItems", "maxItems", "pattern", "description"}

var typeNames = []string{"object", "array", "string", "number", "integer", "boolean", "null"}

type node struct {
	ref        string
	types      []string
	properties map[string]*node
	required   []string
	// additional is nil when additionalProperties is absent or true.
	closed     bool
	additional *node
	items      *node
	enum       []string
	constant   *string
	oneOf      []*node
	// key is the property whose const selects the oneOf branch.
	key      string
	minimum  *big.Float
	maxItems int
	minItems int
	pattern  *regexp.Regexp
}

// Schema is a compiled schema document.
type Schema struct {
	root *node
	defs map[string]*node
}

// Compile parses a schema document and rejects any keyword outside the supported subset.
func Compile(data []byte) (*Schema, error) {
	var raw map[string]any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return nil, fmt.Errorf("schema is not a JSON object: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("schema has trailing data")
	}
	s := &Schema{defs: map[string]*node{}}
	if defs, ok := raw["$defs"]; ok {
		table, ok := defs.(map[string]any)
		if !ok {
			return nil, errors.New("$defs must be an object")
		}
		for _, name := range slices.Sorted(maps.Keys(table)) {
			def, err := compileNode(table[name], "/$defs/"+name, false)
			if err != nil {
				return nil, err
			}
			s.defs[name] = def
		}
	}
	root, err := compileNode(raw, "", true)
	if err != nil {
		return nil, err
	}
	s.root = root
	for _, n := range s.all() {
		if n.ref != "" && s.defs[strings.TrimPrefix(n.ref, "#/$defs/")] == nil {
			return nil, fmt.Errorf("unresolved $ref %q", n.ref)
		}
	}
	for _, n := range s.all() {
		if n.oneOf != nil {
			if n.key = s.discriminator(n.oneOf); n.key == "" {
				return nil, errors.New("oneOf branches must be discriminated by a const property")
			}
		}
	}
	return s, nil
}

func (s *Schema) all() []*node {
	var out []*node
	var walk func(*node)
	walk = func(n *node) {
		if n == nil {
			return
		}
		out = append(out, n)
		for _, name := range slices.Sorted(maps.Keys(n.properties)) {
			walk(n.properties[name])
		}
		walk(n.additional)
		walk(n.items)
		for _, branch := range n.oneOf {
			walk(branch)
		}
	}
	walk(s.root)
	for _, name := range slices.Sorted(maps.Keys(s.defs)) {
		walk(s.defs[name])
	}
	return out
}

// Keywords lists every keyword a schema document uses, at any depth.
func Keywords(data []byte) ([]string, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var walk func(v any)
	walk = func(v any) {
		object, ok := v.(map[string]any)
		if !ok {
			return
		}
		for key, value := range object {
			seen[key] = true
			switch key {
			case "properties", "$defs":
				if table, ok := value.(map[string]any); ok {
					for _, child := range table {
						walk(child)
					}
				}
			case "items", "additionalProperties":
				walk(value)
			case "oneOf":
				if list, ok := value.([]any); ok {
					for _, child := range list {
						walk(child)
					}
				}
			}
		}
	}
	walk(raw)
	return slices.Sorted(maps.Keys(seen)), nil
}

func compileNode(v any, at string, root bool) (*node, error) {
	object, ok := v.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: schema must be an object", at)
	}
	n := &node{}
	for _, key := range slices.Sorted(maps.Keys(object)) {
		value := object[key]
		bad := func(what string) error { return fmt.Errorf("%s/%s: %s", at, key, what) }
		if !slices.Contains(keywords, key) {
			return nil, bad("unsupported keyword")
		}
		switch key {
		case "$schema", "$id":
			if _, isText := value.(string); !isText || !root {
				return nil, bad("must be a string at the document root")
			}
		case "$defs":
			if !root {
				return nil, bad("allowed only at the document root")
			}
		case "description":
			if _, isText := value.(string); !isText {
				return nil, bad("must be a string")
			}
		case "$ref":
			ref, isText := value.(string)
			if !isText || !strings.HasPrefix(ref, "#/$defs/") || strings.Contains(strings.TrimPrefix(ref, "#/$defs/"), "/") {
				return nil, bad("only local #/$defs/<name> references are supported")
			}
			n.ref = ref
		case "type":
			switch t := value.(type) {
			case string:
				n.types = []string{t}
			case []any:
				for _, item := range t {
					name, isText := item.(string)
					if !isText {
						return nil, bad("must list type names")
					}
					n.types = append(n.types, name)
				}
			default:
				return nil, bad("must be a type name or a list of them")
			}
			for _, name := range n.types {
				if !slices.Contains(typeNames, name) {
					return nil, bad("unknown type " + name)
				}
			}
		case "properties":
			table, isObject := value.(map[string]any)
			if !isObject {
				return nil, bad("must be an object")
			}
			n.properties = map[string]*node{}
			for _, name := range slices.Sorted(maps.Keys(table)) {
				child, err := compileNode(table[name], at+"/properties/"+name, false)
				if err != nil {
					return nil, err
				}
				n.properties[name] = child
			}
		case "required":
			list, isList := value.([]any)
			if !isList {
				return nil, bad("must be a list of names")
			}
			for _, item := range list {
				name, isText := item.(string)
				if !isText {
					return nil, bad("must be a list of names")
				}
				n.required = append(n.required, name)
			}
		case "additionalProperties":
			switch a := value.(type) {
			case bool:
				n.closed = !a
			default:
				child, err := compileNode(a, at+"/additionalProperties", false)
				if err != nil {
					return nil, err
				}
				n.additional = child
			}
		case "items":
			child, err := compileNode(value, at+"/items", false)
			if err != nil {
				return nil, err
			}
			n.items = child
		case "enum":
			list, isList := value.([]any)
			if !isList || len(list) == 0 {
				return nil, bad("must be a non-empty list")
			}
			for _, item := range list {
				n.enum = append(n.enum, canonical(item))
			}
		case "const":
			c := canonical(value)
			n.constant = &c
		case "oneOf":
			list, isList := value.([]any)
			if !isList || len(list) < 2 {
				return nil, bad("must list at least two schemas")
			}
			for i, item := range list {
				child, err := compileNode(item, at+"/oneOf/"+strconv.Itoa(i), false)
				if err != nil {
					return nil, err
				}
				n.oneOf = append(n.oneOf, child)
			}
		case "minimum":
			number, isNumber := value.(json.Number)
			f, valid := new(big.Float).SetString(string(number))
			if !isNumber || !valid {
				return nil, bad("must be a number")
			}
			n.minimum = f
		case "minItems", "maxItems":
			number, isNumber := value.(json.Number)
			count, err := strconv.Atoi(string(number))
			if !isNumber || err != nil || count < 0 {
				return nil, bad("must be a non-negative integer")
			}
			if key == "minItems" {
				n.minItems = count
			} else {
				n.maxItems = count + 1
			}
		case "pattern":
			text, isText := value.(string)
			if !isText {
				return nil, bad("must be a string")
			}
			re, err := regexp.Compile(text)
			if err != nil {
				return nil, bad("invalid pattern")
			}
			n.pattern = re
		}
	}
	return n, nil
}

// branchProperty returns a branch's property schema, looking through a $ref.
func (s *Schema) branchProperty(branch *node, name string) *node {
	if property := branch.properties[name]; property != nil {
		return property
	}
	if branch.ref != "" {
		if def := s.defs[strings.TrimPrefix(branch.ref, "#/$defs/")]; def != nil {
			return def.properties[name]
		}
	}
	return nil
}

// discriminator names the property whose const differs in every branch, or "".
func (s *Schema) discriminator(branches []*node) string {
	names := map[string]bool{}
	for _, branch := range branches {
		for name := range branch.properties {
			names[name] = true
		}
		if branch.ref != "" {
			if def := s.defs[strings.TrimPrefix(branch.ref, "#/$defs/")]; def != nil {
				for name := range def.properties {
					names[name] = true
				}
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		seen := map[string]bool{}
		valid := true
		for _, branch := range branches {
			property := s.branchProperty(branch, name)
			if property == nil || property.constant == nil || seen[*property.constant] {
				valid = false
				break
			}
			seen[*property.constant] = true
		}
		if valid {
			return name
		}
	}
	return ""
}

func canonical(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// Validate checks one JSON document against the schema.
func (s *Schema) Validate(document []byte, mode Mode) error {
	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return &Error{Message: "document is not valid JSON"}
	}
	if decoder.Decode(new(any)) != io.EOF {
		return &Error{Message: "document has trailing data"}
	}
	return s.check(s.root, value, "", mode, true)
}

func (s *Schema) check(n *node, value any, at string, mode Mode, top bool) error {
	if n.ref != "" {
		if err := s.check(s.defs[strings.TrimPrefix(n.ref, "#/$defs/")], value, at, mode, top); err != nil {
			return err
		}
	}
	if len(n.types) > 0 && !slices.ContainsFunc(n.types, func(name string) bool { return hasType(value, name) }) {
		return &Error{at, "expected " + strings.Join(n.types, " or ") + ", found " + typeOf(value)}
	}
	if n.constant != nil && canonical(value) != *n.constant {
		return &Error{at, "expected the constant " + *n.constant}
	}
	if n.enum != nil && !slices.Contains(n.enum, canonical(value)) {
		return &Error{at, "value " + canonical(value) + " is not one of " + strings.Join(n.enum, ", ")}
	}
	switch v := value.(type) {
	case string:
		if n.pattern != nil && !n.pattern.MatchString(v) {
			return &Error{at, "value does not match " + n.pattern.String()}
		}
	case json.Number:
		if n.minimum != nil {
			f, _ := new(big.Float).SetString(string(v))
			if f == nil || f.Cmp(n.minimum) < 0 {
				return &Error{at, "value is below the minimum " + n.minimum.String()}
			}
		}
	case []any:
		if len(v) < n.minItems {
			return &Error{at, "list has fewer than " + strconv.Itoa(n.minItems) + " items"}
		}
		if n.maxItems > 0 && len(v) > n.maxItems-1 {
			return &Error{at, "list has more than " + strconv.Itoa(n.maxItems-1) + " items"}
		}
		if n.items != nil {
			for i, item := range v {
				if err := s.check(n.items, item, at+"/"+strconv.Itoa(i), mode, false); err != nil {
					return err
				}
			}
		}
	case map[string]any:
		for _, name := range n.required {
			if mode == Legacy && (!top || name != "schema") {
				continue
			}
			if _, present := v[name]; !present {
				return &Error{at, missingProperty + strconv.Quote(name)}
			}
		}
		for _, name := range slices.Sorted(maps.Keys(v)) {
			child := at + "/" + escape(name)
			if property, known := n.properties[name]; known {
				if err := s.check(property, v[name], child, mode, false); err != nil {
					return err
				}
				continue
			}
			if mode == Legacy {
				continue
			}
			if n.closed {
				return &Error{child, unknownProperty}
			}
			if n.additional != nil {
				if err := s.check(n.additional, v[name], child, mode, false); err != nil {
					return err
				}
			}
		}
	}
	if n.oneOf != nil {
		return s.checkOneOf(n, value, at, mode)
	}
	return nil
}

func (s *Schema) checkOneOf(n *node, value any, at string, mode Mode) error {
	key := n.key
	object, _ := value.(map[string]any)
	for _, branch := range n.oneOf {
		if object != nil && canonical(object[key]) == *s.branchProperty(branch, key).constant {
			return s.check(branch, value, at, mode, false)
		}
	}
	return &Error{at, "no schema matches the " + strconv.Quote(key) + " value"}
}

func hasType(value any, name string) bool {
	switch name {
	case "integer":
		number, ok := value.(json.Number)
		if !ok {
			return false
		}
		f, valid := new(big.Float).SetString(string(number))
		return valid && f.IsInt()
	default:
		return typeOf(value) == name || name == "number" && typeOf(value) == "integer"
	}
}

func typeOf(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case string:
		return "string"
	case json.Number:
		if f, ok := new(big.Float).SetString(string(v)); ok && f.IsInt() {
			return "integer"
		}
		return "number"
	case []any:
		return "array"
	default:
		return "object"
	}
}

func escape(name string) string {
	return strings.ReplaceAll(strings.ReplaceAll(name, "~", "~0"), "/", "~1")
}
