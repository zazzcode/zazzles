package platform

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

const (
	declarationBytes = 1 << 20
	discoveryBytes   = 32 << 20
	discoveryEntries = 50_000
)

var skippedPlatformDirs = []string{".zazzles", ".git", "node_modules", "vendor", ".venv", "venv", ".next", "dist", "coverage"}

type imageSite struct {
	file, source, environment, name, role string
	line, column, occurrence              int
	candidate                             bool // a project can run on the image
}

type dockerfile struct {
	name string
	data []byte
}

type discovery struct {
	images      []model.PlatformImage
	connections []pendingConnection
	limits      []string
	sites       RuntimeSites
	dockerfiles []dockerfile
	arguments   map[string]map[string]bool // the values that Compose files pass to builds, by name
	anyArgument bool                       // a Compose file can pass an argument that was not read
}

// RuntimeSites are the runtime facts the platform walk reads for lifecycle discovery. They stay
// outside model.Platform, so platform evidence keeps its bytes.
type RuntimeSites struct {
	Steps   []RuntimeStep
	Aliases []StageAlias
	Bases   []ImageText
	// Built are the images of Compose services that a build makes. The image only names the result.
	Built []string
	// Unreadable are the Azure Pipelines files that are too large, cannot be read or are no single
	// YAML document. They are no platform limit: the walk reads such a file for a runtime version only.
	Unreadable []string
	// NotRead are the Dockerfiles, Compose files and workflows that were not read in full, or in which an
	// image or a setup step can be any. The entry is "" for a file whose name cannot be saved.
	NotRead []string
}

// RuntimeStep is a GitHub Actions setup-node, setup-python, setup-php or setup-java step, or,
// with AzureTask, a Maven or Gradle task of Azure Pipelines. Input names the
// `with` key read (node-version or node-version-file, for example) and Value its scalar text, with a
// space for each line break. Input is "" for a step that names no version Audit can read.
// Matrix holds the finite list of the matrix key Value names; Include marks a key that
// matrix.include entries also set, so the list alone, or no list, does not hold every value.
type RuntimeStep struct {
	File, Job, Runtime, Input, Value string
	Line                             int
	Matrix                           []string
	Include, AzureTask               bool
}

// StageAlias names the image of the stage a Dockerfile stage_alias stage builds from, and the
// stage name the FROM instruction declares.
type StageAlias struct{ ImageID, Named, Text string }

// ImageText is the declared text of an image reference that could not be resolved, or that a build
// argument of Compose can change.
type ImageText struct{ ImageID, Text string }

// Discover reads supported declarations without running target commands or resolving
// environment variables, Docker contexts, or remote image references.
func Discover(target string) ([]model.PlatformImage, []model.PlatformConnection, []string) {
	images, connections, limits, _ := DiscoverRuntimes(target)
	return images, connections, limits
}

// DiscoverRuntimes is Discover that also returns the runtime sites read during the same walk.
func DiscoverRuntimes(target string) ([]model.PlatformImage, []model.PlatformConnection, []string, RuntimeSites) {
	d := discovery{images: []model.PlatformImage{}}
	root, err := os.OpenRoot(target)
	if err != nil {
		return d.images, nil, []string{"platform_target_unavailable"}, d.sites
	}
	defer root.Close()
	remaining, pipelines, visited := discoveryBytes, discoveryBytes, 0
	if err := fs.WalkDir(root.FS(), ".", func(relative string, entry fs.DirEntry, err error) error {
		if err != nil {
			d.limits = append(d.limits, "platform_discovery_incomplete")
			return nil
		}
		visited++
		if visited > discoveryEntries || remaining <= 0 {
			d.limits = append(d.limits, "platform_discovery_limit")
			return fs.SkipAll
		}
		if entry.IsDir() {
			if slices.Contains(skippedPlatformDirs, entry.Name()) || relative == ".zazzles/ephemeral" || relative == ".zazz/ephemeral" {
				return fs.SkipDir
			}
			return nil
		}
		kind := declarationKind(relative)
		if kind == "" {
			return nil
		}
		if !safeSourcePath(relative) {
			d.notRead("", kind)
			return nil
		}
		if !entry.Type().IsRegular() {
			d.notRead(relative, kind)
			return nil
		}
		// A pipeline is read for its Java only. It has a budget of its own and no platform limit, so
		// it changes nothing in the report of a project without Java.
		budget, pipeline := &remaining, kind == "azure_pipelines"
		if pipeline {
			budget = &pipelines
		}
		data, err := readPlatformDeclaration(root, relative, min(*budget, declarationBytes))
		if err != nil && pipeline {
			d.sites.Unreadable = append(d.sites.Unreadable, relative)
			return nil
		}
		if err != nil {
			d.limits = append(d.limits, "platform_declaration_unavailable")
			d.notRead(relative, kind)
			return nil
		}
		*budget -= len(data)
		d.read(relative, kind, data)
		return nil
	}); err != nil {
		d.limits = append(d.limits, "platform_discovery_incomplete")
	}
	// The Compose files say which arguments they pass to a build.
	for _, file := range d.dockerfiles {
		d.readDockerfile(file.name, file.data)
	}
	slices.SortFunc(d.images, func(a, b model.PlatformImage) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.ID, b.ID))
	})
	slices.Sort(d.limits)
	return d.images, matchPlatformConnections(d.images, d.connections), slices.Compact(d.limits), d.sites
}

// notRead keeps the name of a file that can hold the image or the version of a runtime. A Compose file can
// also pass any argument to a build.
func (d *discovery) notRead(file, kind string) {
	d.anyArgument = d.anyArgument || kind == "compose"
	d.openImage(file, kind)
}

// openImage keeps the name of a file in which an image can be any.
func (d *discovery) openImage(file, kind string) {
	if kind == "dockerfile" || kind == "compose" || kind == "github_actions" {
		d.sites.NotRead = append(d.sites.NotRead, file)
	}
}

func safeSourcePath(relative string) bool {
	return len(relative) <= 512 && fs.ValidPath(relative) && !strings.ContainsAny(relative, "\\:") &&
		!strings.ContainsFunc(relative, unicode.IsControl)
}

func readPlatformDeclaration(root *os.Root, relative string, limit int) ([]byte, error) {
	info, err := root.Lstat(relative)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, fs.ErrInvalid
	}
	file, err := root.Open(relative)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return nil, fs.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if len(data) > limit {
		return nil, fs.ErrInvalid
	}
	return data, err
}

// FileKind is the kind of declaration that the walk reads from a file of this name: dockerfile,
// compose and github_actions, among others, and "" for a file that it does not read.
func FileKind(relative string) string { return declarationKind(relative) }

func declarationKind(relative string) string {
	name, extension := path.Base(relative), path.Ext(relative)
	lower, isYAML := strings.ToLower(name), extension == ".yml" || extension == ".yaml"
	switch {
	case isYAML && path.Dir(relative) == ".github/workflows":
		// The folder decides before the name: a workflow can have the name of any other file.
		return "github_actions"
	case lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile"):
		return "dockerfile"
	case name == "package.json":
		return "package_script"
	case name == ".travis.yml":
		return "travis"
	case !isYAML:
		return ""
	}
	stem := strings.TrimSuffix(name, extension)
	switch {
	case stem == "compose" || stem == "docker-compose" || strings.HasPrefix(stem, "compose.") || strings.HasPrefix(stem, "docker-compose."):
		return "compose"
	case strings.HasPrefix(stem, "azure-pipelines"):
		return "azure_pipelines"
	case stem == "doctrine_mongodb" && symfonyProject(relative) != "":
		return "symfony"
	default:
		return ""
	}
}

func (d *discovery) read(relative, kind string, data []byte) {
	switch kind {
	case "dockerfile":
		d.dockerfiles = append(d.dockerfiles, dockerfile{relative, data})
		return
	case "azure_pipelines":
		d.readAzurePipelines(relative, data)
		return
	}
	d.readConfiguration(relative, kind, data)
}

var (
	imageComponent = regexp.MustCompile(`^[a-z0-9]+(?:(?:[._]|__|-+)[a-z0-9]+)*$`)
	registryHost   = regexp.MustCompile(`^[a-z0-9]+(?:[.-][a-z0-9]+)*(?::[0-9]{1,5})?$`)
	imageTag       = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,127}$`)
	imageDigest    = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	imagePlatform  = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+(?:/[a-z0-9]+)?$`)
	imageLabel     = regexp.MustCompile(`^[a-zA-Z0-9_.:-]{1,128}$`)
)

func (s imageSite) declaration() model.PlatformImage {
	digest := sha256.Sum256([]byte(strings.Join([]string{s.file, s.source, s.environment, s.role,
		s.name, strconv.Itoa(s.line), strconv.Itoa(s.column), strconv.Itoa(s.occurrence)}, "\x00")))
	return model.PlatformImage{
		ID: "image-" + hex.EncodeToString(digest[:8]), File: s.file, Line: s.line, Source: s.source,
		Environment: s.environment, Name: s.name, Role: s.role,
	}
}

func (s imageSite) unresolved(reason string) model.PlatformImage {
	image := s.declaration()
	image.State, image.Reason = "unresolved", reason
	return image
}

func (s imageSite) image(reference, platform string, defaulted bool) model.PlatformImage {
	repository, tag, digest, reason := normalizeImage(reference)
	if reason != "" {
		return s.unresolved(reason)
	}
	image := s.declaration()
	image.Repository, image.Tag, image.Digest = repository, tag, digest
	image.State, image.Reference = "literal", repository
	if tag != "" {
		image.Reference += ":" + tag
	}
	if digest != "" {
		image.Reference += "@" + digest
	} else if tag == "" || slices.Contains([]string{"latest", "stable", "edge", "nightly", "rolling"}, strings.ToLower(tag)) {
		image.State, image.Reason = "floating", "floating_image_tag"
	} else {
		image.Reason = "mutable_image_tag"
	}
	if len(image.Reference) > 200 {
		return s.unresolved("oversized_image_reference")
	}
	if defaulted && image.State == "literal" {
		image.State = "default"
	}
	if platform != "" {
		if len(platform) <= 64 && imagePlatform.MatchString(platform) {
			image.Platform = platform
		} else if image.State != "floating" {
			image.Reason = "unresolved_platform"
		}
	}
	return image
}

// SplitImage takes an image reference apart: its name, its tag with the colon and its digest with the at sign.
// Put together, the parts are the reference. A separator inside of `${…}` belongs to the variable.
func SplitImage(reference string) (name, tag, digest string) {
	depth, colon, end := 0, -1, len(reference)
	for i := 0; i < end; i++ {
		switch ch := reference[i]; {
		case ch == '{' && (depth > 0 || i > 0 && reference[i-1] == '$'):
			depth++
		case ch == '}' && depth > 0:
			depth--
		case depth > 0:
		case ch == '/':
			colon = -1
		case ch == ':':
			colon = i
		case ch == '@':
			end = i
		}
	}
	if colon < 0 {
		colon = end
	}
	return reference[:colon], reference[colon:end], reference[end:]
}

// ImageName is the last part of the name of an image, such as node in registry.example/team/node:22. It is ""
// when that part is no plain name, because a variable there can stand for any image.
func ImageName(reference string) string {
	name, _, _ := SplitImage(reference)
	if name = strings.ToLower(path.Base(name)); imageComponent.MatchString(name) {
		return name
	}
	return ""
}

// unresolvedImage keeps the text of an image that was not resolved. When a project can run on it and the text does
// not even say which image it is, it can be the image of any runtime. Then its file counts as not read.
func (d *discovery) unresolvedImage(image model.PlatformImage, text string, candidate bool) {
	text = model.CleanTextUnbounded(text) // a run saves no local path, and a replay reads the name from what is saved
	d.sites.Bases = append(d.sites.Bases, ImageText{ImageID: image.ID, Text: text})
	if candidate && ImageName(text) == "" {
		d.openImage(image.File, image.Source)
	}
}

// normalizeImage accepts OCI-style repository names and SHA-256 manifest digests.
// It deliberately rejects URLs, credentials, expressions, and unsupported digests.
func normalizeImage(ref string) (repository, tag, digest, reason string) {
	if len(ref) > 512 || strings.ContainsAny(ref, "$%{}") {
		return "", "", "", "unresolved_image_expression"
	}
	if imageDigest.MatchString(ref) {
		return "", "", "", "local_image_identifier"
	}
	name, tag, digest := SplitImage(ref)
	if digest != "" {
		if digest = digest[1:]; !imageDigest.MatchString(digest) {
			return "", "", "", "unsupported_image_digest"
		}
	}
	if tag != "" {
		if tag = tag[1:]; !imageTag.MatchString(tag) {
			return "", "", "", "invalid_image_reference"
		}
	}
	pieces := strings.Split(name, "/")
	host := "docker.io"
	if len(pieces) > 1 && (strings.ContainsAny(pieces[0], ".:") || pieces[0] == "localhost") {
		host, pieces = strings.ToLower(pieces[0]), pieces[1:]
		if !registryHost.MatchString(host) {
			return "", "", "", "invalid_image_reference"
		}
		if domain, port, ok := strings.Cut(host, ":"); ok {
			number, err := strconv.Atoi(port)
			if err != nil || number < 1 || number > 65535 {
				return "", "", "", "invalid_image_reference"
			}
			host = domain + ":" + strconv.Itoa(number)
		}
	}
	for _, piece := range pieces {
		if !imageComponent.MatchString(piece) {
			return "", "", "", "invalid_image_reference"
		}
	}
	if host == "index.docker.io" || host == "registry-1.docker.io" {
		host = "docker.io"
	}
	if host == "docker.io" && len(pieces) == 1 {
		pieces = append([]string{"library"}, pieces...)
	}
	return host + "/" + strings.Join(pieces, "/"), tag, digest, ""
}

var shellVariable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// expandImageDefault substitutes only simple, documented ARG and Compose defaults.
// A result derived this way is a declaration, never an observation of the deployment.
func expandImageDefault(value string, defaults map[string]string) (string, bool, bool) {
	var expanded strings.Builder
	original := value
	defaulted := false
	for len(value) > 0 {
		prefix, rest, present := strings.Cut(value, "$")
		expanded.WriteString(prefix)
		if !present {
			break
		}
		defaulted = true
		replacement, tail, ok := defaultImageVariable(rest, defaults)
		if !ok {
			return "", false, false
		}
		expanded.WriteString(replacement)
		value = tail
	}
	if !defaulted {
		return original, false, true
	}
	return expanded.String(), true, expanded.Len() <= 512
}

func defaultImageVariable(rest string, defaults map[string]string) (value, tail string, ok bool) {
	var name, fallback string
	var hasFallback, useEmptyFallback bool
	if strings.HasPrefix(rest, "{") {
		expression, after, found := strings.Cut(rest[1:], "}")
		if !found {
			return "", "", false
		}
		tail = after
		name, fallback, hasFallback = strings.Cut(expression, ":-")
		useEmptyFallback = hasFallback
		if !hasFallback {
			name, fallback, hasFallback = strings.Cut(expression, "-")
		}
	} else {
		end := strings.IndexFunc(rest, func(r rune) bool {
			return r != '_' && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9')
		})
		if end < 0 {
			end = len(rest)
		}
		name, tail = rest[:end], rest[end:]
	}
	if !shellVariable.MatchString(name) {
		return "", "", false
	}
	value, ok = defaults[name]
	if hasFallback && (!ok || useEmptyFallback && value == "") {
		value, ok = fallback, true
	}
	return value, tail, ok && len(value) <= 512 && !strings.ContainsAny(value, "$%{}")
}
