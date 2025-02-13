fun topKFrequent(nums: IntArray, k: Int): IntArray {
    val freq = HashMap<Int, Int>()
    for (num in nums) {
        freq[num] = (freq[num] ?: 0) + 1
    }

    val buckets: Array<MutableList<Int>> = Array(nums.size + 1) { mutableListOf() }
    for ((num, count) in freq) {
        buckets[count].add(num)
    }

    val result = mutableListOf<Int>()
    for (i in buckets.size - 1 downTo 0) {
        if (buckets[i].isNotEmpty()) {
            result.addAll(buckets[i])
        }
        if (result.size >= k) break
    }

    return result.take(k).toIntArray()
}

