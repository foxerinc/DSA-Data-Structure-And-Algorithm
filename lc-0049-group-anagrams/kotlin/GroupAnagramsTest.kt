private fun canonical(groups: List<List<String>>): Set<List<String>> {
    return groups.map { it.sorted() }.toSet()
}

private fun assertGroups(expected: List<List<String>>, actual: List<List<String>>, label: String) {
    val expectedSet = canonical(expected)
    val actualSet = canonical(actual)
    if (expectedSet != actualSet) {
        error("$label expected $expectedSet but got $actualSet")
    }
}

private fun testBasicCase() {
    val input = arrayOf("eat", "tea", "tan", "ate", "nat", "bat")
    val expected = listOf(
        listOf("eat", "tea", "ate"),
        listOf("tan", "nat"),
        listOf("bat")
    )
    assertGroups(expected, groupAnagrams(input), "basic case")
}

private fun testSingleWord() {
    val input = arrayOf("abc")
    assertGroups(listOf(listOf("abc")), groupAnagrams(input), "single word")
}

private fun testEmptyStrings() {
    val input = arrayOf("", "")
    assertGroups(listOf(listOf("", "")), groupAnagrams(input), "empty strings")
}

fun main() {
    testBasicCase()
    testSingleWord()
    testEmptyStrings()
    println("All Kotlin group-anagrams tests passed")
}
