private fun listFromDigits(vararg digits: Int): ListNode? {
    val dummy = ListNode(0)
    var current: ListNode = dummy
    for (digit in digits) {
        val node = ListNode(digit)
        current.next = node
        current = node
    }
    return dummy.next
}

private fun digitsFromList(node: ListNode?): List<Int> {
    val digits = mutableListOf<Int>()
    var current = node
    while (current != null) {
        digits.add(current.`val`)
        current = current.next
    }
    return digits
}

private fun assertDigits(expected: List<Int>, actual: List<Int>, label: String) {
    if (expected != actual) {
        error("$label expected $expected but got $actual")
    }
}

private fun testBasicCase() {
    val l1 = listFromDigits(2, 4, 3)
    val l2 = listFromDigits(5, 6, 4)
    assertDigits(listOf(7, 0, 8), digitsFromList(addTwoNumbers(l1, l2)), "basic case")
}

private fun testCarryChain() {
    val l1 = listFromDigits(9, 9, 9, 9, 9, 9, 9)
    val l2 = listFromDigits(9, 9, 9, 9)
    assertDigits(listOf(8, 9, 9, 9, 0, 0, 0, 1), digitsFromList(addTwoNumbers(l1, l2)), "carry chain")
}

private fun testSingleZero() {
    val l1 = listFromDigits(0)
    val l2 = listFromDigits(0)
    assertDigits(listOf(0), digitsFromList(addTwoNumbers(l1, l2)), "single zero")
}

fun main() {
    testBasicCase()
    testCarryChain()
    testSingleZero()
    println("All Kotlin add-two-numbers tests passed")
}
