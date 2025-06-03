package tree_sitter_luau_comments_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_luau_comments "github.com/4teapo/tree-sitter-luau-comments/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_luau_comments.Language())
	if language == nil {
		t.Errorf("Error loading LuauComments grammar")
	}
}
