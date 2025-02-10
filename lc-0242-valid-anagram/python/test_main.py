import unittest

from main import is_anagram


class ValidAnagramTest(unittest.TestCase):
    def test_true_cases(self):
        self.assertTrue(is_anagram("anagram", "nagaram"))
        self.assertTrue(is_anagram("", ""))

    def test_false_cases(self):
        self.assertFalse(is_anagram("rat", "car"))
        self.assertFalse(is_anagram("a", "aa"))


if __name__ == "__main__":
    unittest.main()
