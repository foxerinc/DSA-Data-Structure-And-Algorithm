fun groupAnagrams(strs: Array<String>): List<List<String>> {
    val buckets = HashMap<String, MutableList<String>>()
    for (word in strs) {
        val count = IntArray(26)
        for (ch in word) {
            count[ch - 'a']++
        }
        val key = buildString {
            for (i in 0 until 26) {
                append('#')
                append(count[i])
            }
        }
        val list = buckets.getOrPut(key) { mutableListOf() }
        list.add(word)
    }
    return buckets.values.toList()
}
