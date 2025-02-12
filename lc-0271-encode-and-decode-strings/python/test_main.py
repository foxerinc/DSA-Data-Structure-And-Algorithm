import unittest

from main import Codec


class EncodeDecodeTest(unittest.TestCase):
    def test_basic_encode_decode(self):
        codec = Codec()
        data = ["hello", "world"]
        encoded = codec.encode(data)
        decoded = codec.decode(encoded)
        self.assertEqual(data, decoded)

    def test_empty_list(self):
        codec = Codec()
        encoded = codec.encode([])
        decoded = codec.decode(encoded)
        self.assertEqual([], decoded)


if __name__ == "__main__":
    unittest.main()

