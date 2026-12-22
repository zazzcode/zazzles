package usage

import (
	"bytes"
	"encoding/binary"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
)

// lockfileNames are never scanned.
var lockfileNames = []string{"package-lock.json", "npm-shrinkwrap.json", "pnpm-lock.yaml", "yarn.lock", "bun.lockb", "bun.lock"}

// pnpFileNames are the files Yarn Plug'n'Play generates on install (.pnp.js before Yarn 3);
// none is hand-written. The .pnp.cjs or .pnp.js loader and .pnp.data.json name every installed
// package, as a lockfile does (.pnp.loader.mjs has no package table), so none is scanned, at
// any level: a nested Yarn project writes its own.
var pnpFileNames = []string{".pnp.cjs", ".pnp.js", ".pnp.loader.mjs", ".pnp.data.json"}

// installLogNames are the logs a failed install or command leaves in the project directory.
// Yarn 1's yarn-error.log copies the whole package.json and yarn.lock. npm before 4.2 wrote
// npm-debug.log there; pnpm 4 and earlier wrote pnpm-debug.log, and later pnpm writes
// .pnpm-debug.log there when node_modules is missing; Lerna writes lerna-debug.log in the
// directory it ran in. These debug logs name packages and their node_modules paths. They
// are never scanned.
var installLogNames = []string{"yarn-error.log", "yarn-debug.log", "npm-debug.log", "pnpm-debug.log", ".pnpm-debug.log", "lerna-debug.log"}

// generatedInstallFile reports a lockfile, Plug'n'Play file or install log name.
func generatedInstallFile(name string) bool {
	return slices.Contains(lockfileNames, name) || slices.Contains(pnpFileNames, name) || slices.Contains(installLogNames, name)
}

// binaryExtensions are files over the size limit that are skipped without making the scan
// incomplete, because they cannot hold a text reference.
var binaryExtensions = []string{"png", "jpg", "jpeg", "gif", "ico", "bmp", "webp", "avif", "tif", "tiff", "psd", "woff", "woff2",
	"ttf", "otf", "eot", "zip", "gz", "tgz", "bz2", "xz", "7z", "rar", "tar", "jar", "pdf", "mp3", "mp4", "m4a", "wav",
	"ogg", "webm", "mov", "avi", "mkv", "wasm", "exe", "dll", "so", "dylib", "node", "bin", "sqlite", "db"}

// Scan walks the scan root of fsys, reads each considered file once and matches every
// dependency against it, then decides each dependency's status. fsys is rooted at the
// repository root; only regular files are read, so no symlink is followed.
func Scan(fsys fs.FS, req Request) Result {
	s := newScanner(req)
	root := req.Root
	if root == "" {
		root = "."
	}
	s.root = root
	s.walk(fsys, root, func(string) bool { return true })
	if root != "." && s.limit != LimitFiles && s.limit != LimitBytes {
		s.walkRootCI(fsys)
	}
	return s.result()
}

// walk reads every regular file under dir that keep accepts.
func (s *scanner) walk(fsys fs.FS, dir string, keep func(string) bool) {
	err := fs.WalkDir(fsys, dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			s.incomplete(LimitUnreadable)
			s.skipped++
			if entry != nil && entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if name != dir && (s.skipDir(entry.Name()) || agentToolDir(name) || s.excluded(name)) {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 && !s.excluded(name) {
			s.symlink(fsys, name)
			return nil
		}
		if !entry.Type().IsRegular() || generatedInstallFile(entry.Name()) || s.excluded(name) || !keep(name) {
			return nil
		}
		return s.read(fsys, name, entry)
	})
	if err != nil && err != fs.SkipAll {
		s.incomplete(LimitUnreadable)
	}
}

// walkRootCI reads the repository-root ci files of a project in a subdirectory, so a tool
// such a project uses only from a root workflow is seen.
func (s *scanner) walkRootCI(fsys fs.FS) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		s.incomplete(LimitUnreadable)
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case entry.IsDir() && name == ".github":
			if info, err := fs.Stat(fsys, ".github/workflows"); err == nil && info.IsDir() {
				s.walk(fsys, ".github/workflows", func(string) bool { return true })
			}
		case entry.IsDir() && name == ".circleci":
			s.walk(fsys, ".circleci", func(string) bool { return true })
		case entry.Type().IsRegular() && ciName(name) && !s.excluded(name):
			if s.read(fsys, name, entry) == fs.SkipAll {
				return
			}
		}
	}
}

// alwaysSkipped are the directories the usage walk never enters: install directories,
// version-control metadata, Zazzles' own folder, the agent tool folders at the repository root,
// virtual environments, and tool caches and
// outputs that never hold hand-written source. Directories with an ambiguous name (build,
// out, dist, vendor, bin, target, tmp) are walked: the file and byte limits keep a large
// bundle from making the scan wrong, only incomplete. It is not the discovery skip list.
var alwaysSkipped = []string{"node_modules", ".git", ".hg", ".svn", ".zazzles", ".venv", "venv", "site-packages",
	"__pycache__", ".next", ".nuxt", ".svelte-kit", ".turbo", ".cache", ".parcel-cache", "coverage", ".nyc_output",
	".pnpm-store", ".yarn"}

// agentToolDirs are the folders at the repository root where the agent harnesses' installers
// write skills and rules (agent/install/harnesses.conf); they hold tooling, not application code.
var agentToolDirs = []string{".agents", ".claude", ".codex", ".cursor"}

// agentToolDir reports a repository-root agent tool folder. The same name deeper in the tree is
// an ordinary directory.
func agentToolDir(name string) bool { return slices.Contains(agentToolDirs, name) }

// SkippedDir reports whether the usage walk never enters a directory of this name.
func SkippedDir(name string) bool { return slices.Contains(alwaysSkipped, name) }

func (s *scanner) skipDir(name string) bool { return SkippedDir(name) }

// symlink checks a link the walk does not follow. One whose target lies inside the scan root,
// outside any always-skipped directory, is skipped: the target is walked on its own path. Any
// other (target outside the scan root, in a skipped directory, dangling or unresolvable)
// makes the scan incomplete. No link is ever followed out of the repository.
func (s *scanner) symlink(fsys fs.FS, name string) {
	target, err := fs.ReadLink(fsys, name)
	if err != nil || target == "" || path.IsAbs(target) || strings.HasPrefix(target, `\`) {
		s.incomplete(LimitSymlink)
		return
	}
	resolved := path.Join(path.Dir(name), target)
	inside := s.root == "." || resolved == s.root || strings.HasPrefix(resolved, s.root+"/")
	if resolved == ".." || strings.HasPrefix(resolved, "../") || !inside || skippedPath(resolved) {
		s.incomplete(LimitSymlink)
		return
	}
	if _, err := fs.Stat(fsys, name); err != nil {
		s.incomplete(LimitSymlink)
	}
}

// skippedPath reports a path with an always-skipped directory among its segments.
func skippedPath(name string) bool {
	parts := strings.Split(name, "/")
	if agentToolDir(parts[0]) {
		return true
	}
	for _, part := range parts {
		if SkippedDir(part) {
			return true
		}
	}
	return false
}

func (s *scanner) excluded(name string) bool {
	for _, e := range s.req.Exclude {
		if name == e || strings.HasPrefix(name, e+"/") {
			return true
		}
	}
	return name == ".zazzles/ephemeral" || strings.HasPrefix(name, ".zazzles/ephemeral/")
}

func (s *scanner) incomplete(limit string) {
	s.complete = false
	if s.limit == "" {
		s.limit = limit
	}
}

// read opens one considered file once, reads it once within the limits, and matches it.
func (s *scanner) read(fsys fs.FS, name string, entry fs.DirEntry) error {
	s.considered++
	if s.considered > s.limits.Files {
		s.complete, s.limit = false, LimitFiles
		return fs.SkipAll
	}
	info, err := entry.Info()
	if err != nil {
		s.incomplete(LimitUnreadable)
		s.skipped++
		return nil
	}
	if info.Size() > s.limits.FileBytes {
		if !slices.Contains(binaryExtensions, extension(name)) {
			s.incomplete(LimitFileSize)
			s.skipped++
		}
		return nil
	}
	if s.total+info.Size() > s.limits.TotalBytes {
		s.complete, s.limit = false, LimitBytes
		return fs.SkipAll
	}
	f, err := fsys.Open(name)
	if err != nil {
		s.incomplete(LimitUnreadable)
		s.skipped++
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, s.limits.FileBytes+1))
	f.Close()
	if err != nil || int64(len(data)) > s.limits.FileBytes {
		s.incomplete(LimitUnreadable)
		s.skipped++
		return nil
	}
	s.total += int64(len(data))
	if bytes.IndexByte(data, 0) >= 0 {
		// A NUL byte marks a binary file, unless the extension is one the scan reads as text:
		// then UTF-16 with a byte-order mark is decoded, and anything else leaves a category
		// unscanned rather than dropping the file silently.
		if !textExtension(extension(name)) {
			return nil
		}
		decoded, ok := decodeUTF16(data)
		if !ok {
			s.undecodable = true
			s.skipped++
			return nil
		}
		data = decoded
	}
	s.files++
	s.scanFile(name, classify(name, data), data)
	return nil
}

func extension(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(path.Base(name)), "."))
}

var (
	codeExtensions   = []string{"js", "cjs", "mjs", "jsx", "ts", "cts", "mts", "tsx", "vue", "svelte", "astro", "coffee"}
	markupExtensions = []string{"html", "htm", "ejs", "pug", "jade", "hbs", "handlebars", "mustache", "njk", "swig", "twig",
		"css", "scss", "sass", "less", "styl"}
	shellExtensions  = []string{"sh", "bash", "zsh", "ksh", "fish"}
	scriptExtensions = []string{"js", "cjs", "mjs", "ts", "cts", "mts"}
	configExtensions = []string{"json", "json5", "yml", "yaml", "toml"}
)

// ciName reports a ci file by base name.
func ciName(base string) bool {
	switch {
	case base == ".gitlab-ci.yml", base == "azure-pipelines.yml", base == "Jenkinsfile", base == "Procfile",
		base == "Makefile", strings.HasSuffix(base, ".mk"), strings.HasPrefix(base, "Dockerfile"):
		return true
	}
	ext := extension(base)
	yml := ext == "yml" || ext == "yaml"
	return yml && (strings.HasPrefix(base, "docker-compose") || strings.HasPrefix(base, "compose"))
}

func ciPath(name string) bool {
	dir := path.Dir(name)
	return ciName(path.Base(name)) || dir == ".github/workflows" || strings.HasSuffix(dir, "/.github/workflows") ||
		dir == ".circleci" || strings.HasPrefix(dir, ".circleci/") || strings.Contains(dir, "/.circleci")
}

// configName reports a config file by base name and extension.
func configName(base, ext string) bool {
	switch {
	case strings.Contains(base, ".config."),
		strings.Contains(base, ".conf.") && slices.Contains([]string{"js", "cjs", "mjs", "ts"}, ext),
		strings.HasPrefix(base, ".") && (strings.HasSuffix(base, "rc") || strings.Contains(base, "rc.")),
		strings.HasPrefix(base, "Gruntfile."), strings.HasPrefix(base, "gulpfile."),
		strings.HasPrefix(base, "tsconfig") && ext == "json", strings.HasPrefix(base, "jsconfig") && ext == "json":
		return true
	}
	return slices.Contains(configExtensions, ext)
}

func underScripts(name string) bool {
	for _, part := range strings.Split(path.Dir(name), "/") {
		if part == "scripts" || part == "bin" {
			return true
		}
	}
	return false
}

// shellShebang is a #! line that runs a shell.
var shellShebang = regexp.MustCompile(`^#![ \t]*\S*/(?:env[ \t]+(?:-\S+[ \t]+)*)?(?:sh|bash|zsh|ksh|dash|fish)\b`)

// shellFile reports a file in shell syntax wherever it lies: a shell extension, a hook under
// .husky/, or an extensionless file with a shell shebang. Every line is a command line.
func shellFile(name string, data []byte) bool {
	ext := extension(name)
	return slices.Contains(shellExtensions, ext) || strings.HasPrefix(name, ".husky/") || strings.Contains(name, "/.husky/") ||
		ext == "" && shellShebang.Match(data)
}

// classify assigns a file to exactly one surface, first match wins.
func classify(name string, data []byte) string {
	base, ext := path.Base(name), extension(name)
	switch {
	case ciPath(name):
		return SurfaceCI
	case base == "package.json":
		return SurfaceConfig
	case shellFile(name, data):
		return SurfaceScripts
	case underScripts(name) && (slices.Contains(scriptExtensions, ext) || bytes.HasPrefix(data, []byte("#!"))):
		return SurfaceScripts
	case configName(base, ext):
		return SurfaceConfig
	case slices.Contains(codeExtensions, ext):
		return SurfaceCode
	case slices.Contains(markupExtensions, ext):
		return SurfaceMarkup
	}
	return SurfaceOther
}

// syntax names how a file's comments are written.
type syntax int

const (
	syntaxPlain syntax = iota
	syntaxJS
	syntaxYAML
	syntaxHash
	syntaxHTML
	syntaxCSS
	syntaxSass
)

func syntaxOf(name string, data []byte) syntax {
	base, ext := path.Base(name), extension(name)
	switch {
	case ext == "coffee":
		return syntaxHash
	case slices.Contains(codeExtensions, ext) || ext == "json" || ext == "json5" || base == "Jenkinsfile":
		return syntaxJS
	case ext == "yml" || ext == "yaml":
		return syntaxYAML
	case strings.HasPrefix(base, ".") && (strings.HasSuffix(base, "rc") || strings.Contains(base, "rc.")):
		trimmed := bytes.TrimSpace(data)
		if bytes.HasPrefix(trimmed, []byte("{")) || bytes.HasPrefix(trimmed, []byte("[")) {
			return syntaxJS
		}
		return syntaxYAML
	case slices.Contains([]string{"html", "htm", "ejs", "hbs", "handlebars", "mustache", "njk", "swig", "twig"}, ext):
		return syntaxHTML
	case ext == "css":
		return syntaxCSS
	case slices.Contains([]string{"scss", "sass", "less", "styl"}, ext):
		return syntaxSass
	case ext == "toml" || shellFile(name, data) || ciName(base) ||
		bytes.HasPrefix(data, []byte("#!")) || ext == "ini" || ext == "cfg" || ext == "env":
		return syntaxHash
	}
	return syntaxPlain
}

func lex(kind syntax, data []byte) *lexed {
	switch kind {
	case syntaxJS:
		return lexJS(data)
	case syntaxYAML, syntaxHash:
		return lexHash(data)
	case syntaxHTML:
		return lexHTML(data)
	case syntaxCSS:
		return lexCSS(data, false)
	case syntaxSass:
		return lexCSS(data, true)
	}
	return lexPlain(data)
}

// textExtension reports an extension the scan reads as text on a named surface.
func textExtension(ext string) bool {
	return slices.Contains(codeExtensions, ext) || slices.Contains(markupExtensions, ext) || slices.Contains(shellExtensions, ext) ||
		slices.Contains(configExtensions, ext)
}

// decodeUTF16 decodes UTF-16 text that starts with a byte-order mark.
func decodeUTF16(data []byte) ([]byte, bool) {
	var order binary.ByteOrder
	switch {
	case len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE:
		order = binary.LittleEndian
	case len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF:
		order = binary.BigEndian
	default:
		return nil, false
	}
	units := make([]uint16, 0, len(data)/2)
	for i := 2; i+1 < len(data); i += 2 {
		units = append(units, order.Uint16(data[i:]))
	}
	text := []byte(string(utf16.Decode(units)))
	return text, bytes.IndexByte(text, 0) < 0
}
