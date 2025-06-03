from unittest import TestCase

import tree_sitter
import tree_sitter_luau_comments


class TestLanguage(TestCase):
    def test_can_load_grammar(self):
        try:
            tree_sitter.Language(tree_sitter_luau_comments.language())
        except Exception:
            self.fail("Error loading LuauComments grammar")
