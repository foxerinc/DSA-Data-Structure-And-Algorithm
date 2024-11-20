class ListNode:
    def __init__(self, val=0, next=None):
        self.val = val
        self.next = next


def add_two_numbers(l1, l2):
    dummy = ListNode(0)
    current = dummy
    carry = 0
    p, q = l1, l2

    while p is not None or q is not None:
        x = p.val if p else 0
        y = q.val if q else 0
        total = x + y + carry
        carry = total // 10
        current.next = ListNode(total % 10)
        current = current.next

        p = p.next if p else None
        q = q.next if q else None

    if carry > 0:
        current.next = ListNode(carry)

    return dummy.next
