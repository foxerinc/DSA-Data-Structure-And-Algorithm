fun lengthOfLongestSubstring(s: String): Int {
    val lastIndex = HashMap<Char, Int>()
    var left = 0
    var maxLen = 0

    for (right in s.indices) {
        val ch = s[right]
        val prevIndex = lastIndex[ch]
        if (prevIndex != null && prevIndex >= left) {
            left = prevIndex + 1
        }
        lastIndex[ch] = right
        val current = right - left + 1
        if (current > maxLen) {
            maxLen = current
        }
    }

    return maxLen
}
