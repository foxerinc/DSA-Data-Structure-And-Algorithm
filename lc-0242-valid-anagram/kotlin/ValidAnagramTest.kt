private fun assertAnagram(expected: Boolean, actual: Boolean, label: String) {
    if (expected != actual) {
        error("$label expected $expected but got $actual")
    }
}

private fun testTrueCases() {
    assertAnagram(true, isAnagram("anagram", "nagaram"), "basic true case")
    assertAnagram(true, isAnagram("", ""), "empty strings")
}

private fun testFalseCases() {
    assertAnagram(false, isAnagram("rat", "car"), "different letters")
    assertAnagram(false, isAnagram("a", "aa"), "different lengths")
}

fun main() {
    testTrueCases()
    testFalseCases()
    println("All Kotlin valid-anagram tests passed")
}
