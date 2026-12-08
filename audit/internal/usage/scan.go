package usage

import (
	"bytes"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// lockfileNames are never scanned.
var lockfileNames = []string{"package-lock.json", "npm-shrinkwrap.json", "pnpm-lock.yaml", "yarn.lock", "bun.lockb", "bun.lock"}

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
			if name != dir && (s.skipDir(entry.Name()) || s.excluded(name)) {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || slices.Contains(lockfileNames, entry.Name()) || s.excluded(name) || !keep(name) {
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

func (s *scanner) skipDir(name string) bool {
	return s.req.SkipDir != nil && s.req.SkipDir(name)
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
		return nil
	}
	s.files++
	s.scanFile(name, classify(name, data), data)
	return nil
}

func extension(name string) string {
	return strings.ToLower(strings.TrimPrefix(path.Ext(path.Base(name)), "."))
}

var (
	codeExtensions   = []string{"js", "cjs", "mjs", "jsx", "ts", "cts", "mts", "tsx", "vue", "svelte", "coffee"}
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

// classify assigns a file to exactly one surface, first match wins.
func classify(name string, data []byte) string {
	base, ext := path.Base(name), extension(name)
	switch {
	case ciPath(name):
		return SurfaceCI
	case base == "package.json":
		return SurfaceConfig
	case underScripts(name) && (slices.Contains(shellExtensions, ext) || slices.Contains(scriptExtensions, ext) || bytes.HasPrefix(data, []byte("#!"))):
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
	case ext == "toml" || slices.Contains(shellExtensions, ext) || ciName(base) ||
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
