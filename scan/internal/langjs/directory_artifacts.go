package langjs

import (
	"bytes"
	"encoding/pem"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

const maxDirectoryArtifacts = 48
const maxDisclosureArtifactBytes = 64 << 10

var keyFileToken = regexp.MustCompile(`^[A-Za-z0-9+/=_.-]{32,512}$`)

func (s *moduleSet) directoryArtifacts(m *sourceModule, arg, opts *sitter.Node) []analysis.Evidence {
	_, clean, ok := listedRelativeDirectory(m, arg)
	inventory := m.evidence(analysis.DirectoryInventoryEvidence, arg)
	inventory.ModelText = "The directory inventory or its visibility could not be verified."
	if !ok {
		return []analysis.Evidence{inventory}
	}
	filter, hidden, known := directoryVisibility(m, opts)
	if !known {
		return []analysis.Evidence{inventory}
	}
	dir := path.Clean(clean)
	var facts []analysis.Evidence
	count, candidates := 0, 0
	root, err := os.OpenRoot(s.root)
	if err == nil {
		// WalkDir exposes a visit stream, including selected cuts, rather
		// than the directory children already read at each step.
		s.inputs.Limit("directory_inventory_unrecorded")
		defer root.Close()
		err = fs.WalkDir(root.FS(), dir, func(file string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				s.inputs.ObserveError(file, "directory", walkErr)
				return walkErr
			}
			if file == dir {
				return nil
			}
			name := entry.Name()
			if (!hidden && strings.HasPrefix(name, ".")) || !filter(name) {
				if entry.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			count++
			if count > maxDirectoryArtifacts {
				return fs.SkipAll
			}
			if entry.IsDir() || !entry.Type().IsRegular() {
				return nil
			}
			e, ok := s.texts().ReadBounded(file, maxDisclosureArtifactBytes)
			if !ok || len(e.Text) > maxDisclosureArtifactBytes {
				return nil
			}
			kind, detail := directoryArtifactType(file, e.Text)
			if kind != "" {
				e.Kind, e.Text, e.ModelText = kind, "", file+": "+detail
				facts = append(facts, e)
				candidates++
			}
			return nil
		})
	} else {
		s.inputs.ObserveError(dir, "directory", err)
	}
	switch {
	case err != nil:
		inventory.ModelText = "The source inventory is absent or unreadable. Runtime contents are unknown unless a verified writer supplies them."
	case count > maxDirectoryArtifacts:
		inventory.ModelText = fmt.Sprintf("The inventory was limited to %d visible entries. Unread entries and runtime contents are unknown.", maxDirectoryArtifacts)
	default:
		inventory.ModelText = fmt.Sprintf("The scanner inspected a bounded inventory of %d visible entries and derived %d structural artifact facts. Runtime additions are unknown.", count, candidates)
	}
	facts = append(facts, s.directoryWriteEvidence(m, dir, filter, hidden)...)
	return append([]analysis.Evidence{inventory}, facts...)
}

// Supported literal options determine which entries the middleware can list.
// A dynamic filter must not let a static file become an exposure witness.
func directoryVisibility(m *sourceModule, options *sitter.Node) (func(string) bool, bool, bool) {
	show := func(string) bool { return true }
	if options == nil {
		return show, false, true
	}
	if options.Kind() != "object" {
		return nil, false, false
	}
	props, ok := jsOptions(m, options)
	hidden := false
	if props["template"] != nil {
		return nil, false, false
	}
	if h := props["hidden"]; h != nil {
		hidden = h.Kind() == "true"
		if !hidden && h.Kind() != "false" {
			return nil, false, false
		}
	}
	filter := props["filter"]
	if filter == nil || !ok {
		return show, hidden, ok
	}
	params, ok := functionParameters(filter, m.src)
	body := unwrapTS(filter.ChildByFieldName("body"))
	if !ok || len(params) != 1 || body == nil || body.Kind() != "binary_expression" {
		return nil, false, false
	}
	op, left, right := body.ChildByFieldName("operator"), body.ChildByFieldName("left"), body.ChildByFieldName("right")
	if op == nil || left == nil || right == nil || left.Kind() != "identifier" || left.Utf8Text(m.src) != params[0].name {
		return nil, false, false
	}
	name, literal := stringLiteral(right, m.src)
	if !literal {
		return nil, false, false
	}
	switch op.Utf8Text(m.src) {
	case "!==":
		return func(entry string) bool { return entry != name }, hidden, true
	case "===":
		return func(entry string) bool { return entry == name }, hidden, true
	default:
		return nil, false, false
	}
}

func directoryArtifactType(file, text string) (string, string) {
	data := []byte(text)
	if bytes.HasPrefix(data, []byte{0x03, 0xd9, 0xa2, 0x9a, 0x67, 0xfb, 0x4b, 0xb5}) {
		return analysis.DirectorySensitiveEvidence, "binary password vault signature; the listing reveals the vault's identity."
	}
	if block, _ := pem.Decode(data); block != nil && strings.HasSuffix(block.Type, "PRIVATE KEY") {
		return analysis.DirectorySensitiveEvidence, "private-key material format; contents omitted."
	}
	ext := strings.ToLower(path.Ext(file))
	if ext == ".key" && keyFileToken.MatchString(strings.TrimSpace(text)) && distinctBytes(strings.TrimSpace(text)) >= 12 {
		return analysis.DirectorySensitiveEvidence, "key-file metadata paired with a long, nontrivial token value; contents omitted. Its publication policy requires judgment."
	}
	if ext == ".bak" || ext == ".json" || ext == ".yml" || ext == ".yaml" {
		doc := artifactMapping(text)
		if ext == ".bak" && artifactField(doc, "name") != nil && artifactField(doc, "dependencies") != nil {
			return analysis.DirectorySensitiveEvidence, "backup copy of a structured application dependency manifest."
		}
		if services := artifactField(doc, "services"); services != nil {
			for i := 1; i < len(services.Content); i += 2 {
				service := services.Content[i]
				if artifactField(service, "environment") != nil || artifactField(service, "networks") != nil ||
					artifactField(service, "volumes") != nil {
					return analysis.DirectorySensitiveEvidence, "deployment manifest with service wiring, environment, networks or volumes. Values omitted; assess whether this operational metadata is intended for this audience."
				}
			}
		}
		if document := artifactField(doc, "document"); artifactField(document, "csaf_version") != nil &&
			artifactField(document, "tracking") != nil && artifactField(document, "publisher") != nil {
			return analysis.DirectoryPublicationEvidence, "structured security advisory with declared publisher and tracking metadata; check distribution context."
		}
		if artifactField(doc, "canonical_url") != nil && artifactField(doc, "publisher") != nil && artifactField(doc, "distributions") != nil {
			return analysis.DirectoryPublicationEvidence, "security advisory publication metadata with a canonical URL and declared distributions."
		}
	}
	if strings.HasPrefix(text, "Contact:") && strings.Contains(text, "\nExpires:") {
		return analysis.DirectoryPublicationEvidence, "security contact and expiry fields in a published contact document."
	}
	return "", ""
}

func distinctBytes(value string) int {
	seen := [256]bool{}
	count := 0
	for i := 0; i < len(value); i++ {
		if !seen[value[i]] {
			seen[value[i]] = true
			count++
		}
	}
	return count
}

// directoryWriteEvidence recognizes the actual stream used by HTTP access
// logging. A bare filename reference or an ordinary write is insufficient.
func (s *moduleSet) directoryWriteEvidence(root *sourceModule, dir string, filter func(string) bool, hidden bool) []analysis.Evidence {
	var out []analysis.Evidence
	for _, m := range s.reachableModules(root) {
		walkCalls(m.tree.RootNode(), func(call *sitter.Node) {
			if !libraryCall(m, call, "morgan", "") || !mountedAccessLogger(m, call) {
				return
			}
			opts := argumentObject(m, call, 1)
			if opts == nil || opts.Kind() != "object" {
				return
			}
			stream := property(opts, "stream", m.src)
			if stream == nil || (stream.Kind() != "identifier" && stream.Kind() != "shorthand_property_identifier") {
				return
			}
			name := stream.Utf8Text(m.src)
			init := localConstBefore(m, stream)
			if init == nil && !shadowed(stream, name, m.src) && contractBindingStable(m, name, stream) {
				init = topVariable(m, name)
			}
			if !rotatingFileStream(m, unwrapTS(init)) {
				return
			}
			init = unwrapTS(init)
			settings := argumentObject(m, init, 0)
			if settings == nil || settings.Kind() != "object" {
				return
			}
			filename := property(settings, "filename", m.src)
			if filename == nil {
				return
			}
			file, ok := completeArtifactPath(m, filename)
			if !ok || !listedArtifactPath(file, dir, filter, hidden) {
				return
			}
			e := m.evidence(analysis.DirectorySensitiveEvidence, filename)
			e.ModelText = "Verified file-stream-rotator filename for the stream passed to Morgan HTTP access logging, inside the listed directory. This writer creates request log artifacts at runtime."
			out = append(out, e)
		})
	}
	return out
}

func mountedAccessLogger(m *sourceModule, call *sitter.Node) bool {
	args := call.Parent()
	if args == nil || args.Kind() != "arguments" {
		return false
	}
	mount := args.Parent()
	if mount == nil || mount.Kind() != "call_expression" {
		return false
	}
	fn := mount.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "member_expression" || memberName(m, fn) != "use" {
		return false
	}
	obj := fn.ChildByFieldName("object")
	return obj != nil && obj.Kind() == "identifier" && receiverUsable(m, mount, obj.Utf8Text(m.src))
}

func rotatingFileStream(m *sourceModule, call *sitter.Node) bool {
	if call == nil || call.Kind() != "call_expression" {
		return false
	}
	if libraryCall(m, call, "file-stream-rotator", "getStream") {
		return true
	}
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Kind() != "identifier" {
		return false
	}
	name := fn.Utf8Text(m.src)
	imp, ok := m.imports[name]
	return ok && imp.module == "file-stream-rotator" && imp.name == "getStream" &&
		!shadowed(call, name, m.src) && contractBindingStable(m, name)
}

func completeArtifactPath(m *sourceModule, node *sitter.Node) (string, bool) {
	if node == nil {
		return "", false
	}
	if node.Kind() == "string" || node.Kind() == "template_string" {
		return plainLiteral(m, node)
	}
	if !isPathCall(m, node) {
		return "", false
	}
	for _, arg := range namedArgs(node.ChildByFieldName("arguments")) {
		if _, ok := plainLiteral(m, arg); !ok {
			return "", false
		}
	}
	return literalPathCall(m, node)
}

func listedArtifactPath(file, dir string, filter func(string) bool, hidden bool) bool {
	if !withinDirectory(file, dir) || path.Clean(file) == dir {
		return false
	}
	rel := strings.TrimPrefix(path.Clean(file), dir+"/")
	for _, part := range strings.Split(rel, "/") {
		if (!hidden && strings.HasPrefix(part, ".")) || !filter(part) {
			return false
		}
	}
	return true
}
