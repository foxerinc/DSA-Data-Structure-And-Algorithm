import unittest

from main import group_anagrams


def canonical(groups):
    return {tuple(sorted(group)) for group in groups}


class GroupAnagramsTest(unittest.TestCase):
    def test_basic_case(self):
        result = canonical(group_anagrams(["eat", "tea", "tan", "ate", "nat", "bat"]))
        expected = {
            ("ate", "eat", "tea"),
            ("nat", "tan"),
            ("bat",),
        }
        self.assertEqual(expected, result)

    def test_single_word(self):
        self.assertEqual(
            {("abc",)}, canonical(group_anagrams(["abc"]))
        )

    def test_empty_strings(self):
        self.assertEqual(
            {("", "")}, canonical(group_anagrams(["", ""]))
        )


if __name__ == "__main__":
    unittest.main()
