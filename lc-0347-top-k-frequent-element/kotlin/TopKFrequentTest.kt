private fun sorted(nums: IntArray): List<Int> {
    return nums.sorted()
}

private fun assertTopK(expected: IntArray, actual: IntArray, label: String) {
    if (sorted(expected) != sorted(actual)) {
        error("$label expected ${sorted(expected)} but got ${sorted(actual)}")
    }
}

private fun testBasicCase() {
    val nums = intArrayOf(1, 1, 1, 2, 2, 3)
    assertTopK(intArrayOf(1, 2), topKFrequent(nums, 2), "basic case")
}

private fun testSingleElement() {
    val nums = intArrayOf(4)
    assertTopK(intArrayOf(4), topKFrequent(nums, 1), "single element")
}

private fun testAllSame() {
    val nums = intArrayOf(4, 4, 4)
    assertTopK(intArrayOf(4), topKFrequent(nums, 1), "all same")
}

fun main() {
    testBasicCase()
    testSingleElement()
    testAllSame()
    println("All Kotlin top-k-frequent tests passed")
}

