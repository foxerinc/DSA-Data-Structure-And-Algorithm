private fun assertResult(expected: IntArray?, actual: IntArray?, label: String) {
    if (expected == null && actual == null) return
    if (expected == null || actual == null) {
        error("$label expected ${expected?.toList()} but got ${actual?.toList()}")
    }
    if (!expected.contentEquals(actual)) {
        error("$label expected ${expected.toList()} but got ${actual.toList()}")
    }
}

private fun testHashSolution() {
    val nums = intArrayOf(2, 7, 11, 15)
    val result = twoSumHashSolution(nums, 9)
    assertResult(intArrayOf(0, 1), result, "twoSumHashSolution basic case")
}

private fun testBruteForceSolution() {
    val nums = intArrayOf(3, 2, 4)
    val result = twoSumBruteForceSolution(nums, 6)
    assertResult(intArrayOf(1, 2), result, "twoSumBruteForceSolution basic case")
}

private fun testNoMatch() {
    val nums = intArrayOf(1, 2, 3)
    assertResult(null, twoSumHashSolution(nums, 10), "twoSumHashSolution no match")
    assertResult(null, twoSumBruteForceSolution(nums, 10), "twoSumBruteForceSolution no match")
}

fun main() {
    testHashSolution()
    testBruteForceSolution()
    testNoMatch()
    println("All Kotlin two-sum tests passed")
}
