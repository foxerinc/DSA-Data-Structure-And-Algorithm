import unittest

from main import length_of_longest_substring


class LengthOfLongestSubstringTest(unittest.TestCase):
    def test_basic_case(self):
        self.assertEqual(3, length_of_longest_substring("abcabcbb"))

    def test_repeating_characters(self):
        self.assertEqual(1, length_of_longest_substring("bbbbb"))

    def test_mixed_string(self):
        self.assertEqual(3, length_of_longest_substring("pwwkew"))

    def test_empty_string(self):
        self.assertEqual(0, length_of_longest_substring(""))


if __name__ == "__main__":
    unittest.main()
