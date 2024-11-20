import unittest

from main import ListNode, add_two_numbers


def list_from_digits(digits):
    dummy = ListNode(0)
    current = dummy
    for digit in digits:
        current.next = ListNode(digit)
        current = current.next
    return dummy.next


def digits_from_list(node):
    digits = []
    while node:
        digits.append(node.val)
        node = node.next
    return digits


class AddTwoNumbersTest(unittest.TestCase):
    def test_basic_case(self):
        l1 = list_from_digits([2, 4, 3])
        l2 = list_from_digits([5, 6, 4])
        self.assertEqual([7, 0, 8], digits_from_list(add_two_numbers(l1, l2)))

    def test_carry_chain(self):
        l1 = list_from_digits([9, 9, 9, 9, 9, 9, 9])
        l2 = list_from_digits([9, 9, 9, 9])
        self.assertEqual(
            [8, 9, 9, 9, 0, 0, 0, 1], digits_from_list(add_two_numbers(l1, l2))
        )

    def test_single_zero(self):
        l1 = list_from_digits([0])
        l2 = list_from_digits([0])
        self.assertEqual([0], digits_from_list(add_two_numbers(l1, l2)))


if __name__ == "__main__":
    unittest.main()
