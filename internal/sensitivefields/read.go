package sensitivefields

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"

	"gopkg.in/yaml.v3"
)

const maxFileBytes = 64 << 10

// problem is why a file was not used. The texts are fixed: a file of the target
// is not trusted, so no text holds a part of it.
type problem string

func (p problem) Error() string { return string(p) }

const (
	notReadable  problem = "it cannot be read"
	tooLarge     problem = "it is larger than 64 KiB or has more than 1,000 names"
	notPlainFile problem = "it is not a plain file, or a part of its path is a symbolic link"
	notYAML      problem = "it is not valid YAML of the expected form, or it uses an anchor, an alias or a tag"
	needsQuotes  problem = "put the name in quotes: a name that starts with a star needs them"
	unknownKey   problem = "it has an unknown key"
	wrongVersion problem = "its version is not 1"
	invalidName  problem = "it has an invalid name"
	doubleName   problem = "it has the same name twice"
)

// Observer receives each file that was read, with its state before and after.
type Observer func(name string, data []byte, before, after fs.FileInfo)

// Decode reads a small YAML policy file below root into dst. It refuses the same
// files as the list: a link or special file, a large one, an unknown key, and
// YAML with anchors, aliases, tags or values other than strings. A key in numbers takes a whole number.
func Decode(root *os.Root, name string, dst any, numbers ...string) error {
	raw, err := read(root, name, nil)
	if err != nil {
		return err
	}
	doc, err := document(raw)
	if err != nil {
		return err
	}
	if !plainValues(doc, numbers, false) {
		return notYAML
	}
	strict := yaml.NewDecoder(bytes.NewReader(raw))
	strict.KnownFields(true)
	if strict.Decode(dst) != nil {
		return notYAML
	}
	return nil
}

func checkParents(root *os.Root, name string) error {
	for i, c := range name {
		if c == '/' {
			info, err := root.Lstat(name[:i])
			if err != nil {
				return missingOr(err)
			}
			if !info.IsDir() {
				return notPlainFile
			}
		}
	}
	return nil
}

// read returns a plain file inside root. No part of its path may be a symbolic
// link. The error is fs.ErrNotExist when there is no such file.
func read(root *os.Root, name string, observe Observer) ([]byte, error) {
	if err := checkParents(root, name); err != nil {
		return nil, err
	}
	before, err := root.Lstat(name)
	switch {
	case err != nil:
		return nil, missingOr(err)
	case !before.Mode().IsRegular():
		return nil, notPlainFile
	case before.Size() > maxFileBytes:
		return nil, tooLarge
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, notReadable
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(before, opened) {
		return nil, notReadable
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxFileBytes+1))
	if err != nil {
		return nil, notReadable
	}
	after, err := f.Stat()
	if err != nil {
		return nil, notReadable
	}
	if observe != nil {
		observe(name, raw, before, after)
	}
	if len(raw) > maxFileBytes {
		return nil, tooLarge
	}
	return raw, nil
}

func missingOr(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fs.ErrNotExist
	}
	return notReadable
}

// unquotedStar finds a list item that starts with a star. YAML reads it as an alias.
var unquotedStar = regexp.MustCompile(`(?m)^[ \t]*(?:-[ \t]+)?\*|^[^#\n]*[\[,][ \t]*\*`)

// document parses exactly one YAML document without anchors, aliases and tags.
func document(raw []byte) (*yaml.Node, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	if dec.Decode(&doc) == nil && plainNodes(&doc, 0) && dec.Decode(&yaml.Node{}) == io.EOF {
		return &doc, nil
	}
	if unquotedStar.Match(raw) {
		return nil, needsQuotes
	}
	return nil, notYAML
}

func plainNodes(n *yaml.Node, depth int) bool {
	if depth > 5 || n.Anchor != "" || n.Kind == yaml.AliasNode || n.Style&yaml.TaggedStyle != 0 {
		return false
	}
	for _, child := range n.Content {
		if !plainNodes(child, depth+1) {
			return false
		}
	}
	return true
}

// wholeNumber is a number in plain digits. YAML also reads 0x6, 06 and 1_2 as numbers.
var wholeNumber = regexp.MustCompile(`^(?:0|[1-9][0-9]*)$`)

func plainValues(n *yaml.Node, numbers []string, number bool) bool {
	if n.Kind == yaml.ScalarNode {
		return n.Tag == "!!str" || number && n.Tag == "!!int" && wholeNumber.MatchString(n.Value)
	}
	for i, child := range n.Content {
		value := n.Kind == yaml.MappingNode && i%2 == 1
		if !plainValues(child, numbers, value && slices.Contains(numbers, n.Content[i-1].Value)) {
			return false
		}
	}
	return true
}

func isOne(n *yaml.Node) bool { return n.Tag == "!!int" && n.Value == "1" }

// parse checks a list file and returns its entries in file order.
func parse(raw []byte) ([]entry, error) {
	doc, err := document(raw)
	if err != nil {
		return nil, err
	}
	top := doc.Content[0]
	if top.Kind != yaml.MappingNode {
		return nil, notYAML
	}
	var entries []entry
	keys, names, version := map[string]bool{}, map[string]bool{}, false
	for i := 0; i < len(top.Content); i += 2 {
		key, value := top.Content[i].Value, top.Content[i+1]
		if keys[key] {
			return nil, notYAML
		}
		keys[key] = true
		switch group := Group(key); group {
		case "version":
			version = isOne(value)
		case Credentials, Identifiers, TaxIDs:
			if value.Kind != yaml.SequenceNode && value.Tag != "!!null" {
				return nil, notYAML
			}
			for _, item := range value.Content {
				p, ok := parseEntry(item.Value)
				switch {
				case item.Kind != yaml.ScalarNode || item.Tag != "!!str" || !ok:
					return nil, invalidName
				case names[item.Value]:
					return nil, doubleName
				case len(entries) == maxEntries:
					return nil, tooLarge
				}
				names[item.Value] = true
				entries = append(entries, entry{item.Value, group, p})
			}
		default:
			return nil, unknownKey
		}
	}
	if !version {
		return nil, wrongVersion
	}
	return entries, nil
}
