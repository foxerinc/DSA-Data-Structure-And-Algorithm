fun isAnagram(s: String, t: String): Boolean {
    if (s.length != t.length) return false

    val counts = HashMap<Char, Int>()
    for (ch in s) {
        counts[ch] = (counts[ch] ?: 0) + 1
    }
    for (ch in t) {
        val current = (counts[ch] ?: 0) - 1
        if (current < 0) return false
        counts[ch] = current
    }
    return true
}
