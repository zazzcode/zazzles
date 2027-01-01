package parse

import (
	"path/filepath"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
	"github.com/zazzcode/zazzles/scan/internal/lang"
	"github.com/zazzcode/zazzles/scan/internal/walk"
)

// Inventory is the single walk result shared by every language runner. Runners
// filter its files by language; none walks the target again.
type Inventory struct {
	Inputs *analysis.InputRecorder
	// SensitiveFields is the list that counts for the target. Nil is the
	// foundation list.
	SensitiveFields *sensitivefields.List
	Root            string
	Files           []walk.File
	Config          []string
	Templates       []string
	Deploy          []string
	Unread          []string
	// Truncated names each allow-list that passed its file limit.
	Truncated []string
	// PackageFolders are the relative folders that contain a package file,
	// sorted and unique, with "." for Root itself.
	PackageFolders []string
}

// WalkInventory preserves every inventory list from a single repository walk.
func WalkInventory(result *walk.Result) Inventory {
	return Inventory{Root: result.Root, Files: result.Files, Config: result.Config, Templates: result.Templates, Deploy: result.Deploy, Unread: result.Unread, Truncated: result.Truncated, PackageFolders: result.PackageFolders}
}

// Options controls optional acquisition discovery without changing Python adapters.
type Options struct{ DiscoverRoutes bool }

// Languages names the runners one analysis needs; Assemble merges them in
// this field order.
type Languages struct{ JavaScript, Python, PHP, Java bool }

// NormalizeEntry cleans an --entry path to the slash form runners select by;
// an empty or "." entry means a full scan.
func NormalizeEntry(entry string) string {
	entry = filepath.ToSlash(filepath.Clean(entry))
	if entry == "." {
		return ""
	}
	return entry
}

// Runners keeps the entry modes: a Python, PHP or Java entry runs only that language
// and any other entry runs only JS/TS. A full scan always runs JS/TS, which
// owns the base report, plus each other language the inventory contains.
// The entry must already be normalized.
func (inv Inventory) Runners(entry string) Languages {
	if entry != "" {
		language, _ := lang.Detect(entry)
		switch language {
		case lang.Python:
			return Languages{Python: true}
		case lang.PHP:
			return Languages{PHP: true}
		case lang.Java:
			return Languages{Java: true}
		default:
			return Languages{JavaScript: true}
		}
	}
	selected := Languages{JavaScript: true}
	for _, file := range inv.Files {
		switch file.Language {
		case lang.Python:
			selected.Python = true
		case lang.PHP:
			selected.PHP = true
		case lang.Java:
			selected.Java = true
		}
		if selected.Python && selected.PHP && selected.Java {
			break
		}
	}
	return selected
}

func (inv Inventory) HasLanguage(languages ...lang.Language) bool {
	for _, f := range inv.Files {
		for _, l := range languages {
			if f.Language == l {
				return true
			}
		}
	}
	return false
}
