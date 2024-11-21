private fun assertLength(expected: Int, actual: Int, label: String) {
    if (expected != actual) {
        error("$label expected $expected but got $actual")
    }
}

private fun testBasic() {
    assertLength(3, lengthOfLongestSubstring("abcabcbb"), "basic sliding window case")
}

private fun testRepeats() {
    assertLength(1, lengthOfLongestSubstring("bbbbb"), "all same characters")
}

private fun testMixed() {
    assertLength(3, lengthOfLongestSubstring("pwwkew"), "mixed repeating string")
}

private fun testEmpty() {
    assertLength(0, lengthOfLongestSubstring(""), "empty string")
}

fun main() {
    testBasic()
    testRepeats()
    testMixed()
    testEmpty()
    println("All Kotlin longest substring tests passed")
}
