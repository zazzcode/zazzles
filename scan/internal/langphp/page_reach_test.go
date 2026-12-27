package langphp

import (
	"testing"

	sitter "github.com/tree-sitter/go-tree-sitter"
	php "github.com/tree-sitter/tree-sitter-php/bindings/go"
	"github.com/zazzcode/zazzles/scan/internal/parse"
	"github.com/zazzcode/zazzles/scan/internal/parse/reachtest"
)

// TestPageReach compares with programs that really run; see .zazz/evaluation/page-reach/README.md.
func TestPageReach(t *testing.T) {
	reachtest.Run(t, reachtest.Language{
		Name: "php", Grammar: php.LanguagePHP(), Before: "<?php function f($v, $a) { ", After: " }", Call: "member_call_expression",
		Code: func(source []byte, tree *sitter.Tree) parse.MapCode {
			return (&phpFlow{module: &phpModule{file: "f", src: source, tree: tree}}).mapCode()
		},
	})
}
