import unittest

from main import top_k_frequent


class TopKFrequentTest(unittest.TestCase):
    def test_basic_case(self):
        result = sorted(top_k_frequent([1, 1, 1, 2, 2, 3], 2))
        self.assertEqual([1, 2], result)

    def test_single_element(self):
        self.assertEqual([4], top_k_frequent([4], 1))

    def test_all_same(self):
        self.assertEqual([4], top_k_frequent([4, 4, 4], 1))


if __name__ == "__main__":
    unittest.main()

