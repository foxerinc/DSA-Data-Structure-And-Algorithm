fun twoSumHashSolution(nums: IntArray, target: Int): IntArray? {
    val seen = HashMap<Int, Int>()
    for ((index, num) in nums.withIndex()) {
        val complement = target - num
        if (seen.containsKey(complement)) {
            return intArrayOf(seen[complement]!!, index)
        }
        seen[num] = index
    }
    return null
}

fun twoSumBruteForceSolution(nums: IntArray, target: Int): IntArray? {
    for (i in nums.indices) {
        for (j in i + 1 until nums.size) {
            if (nums[i] + nums[j] == target) {
                return intArrayOf(i, j)
            }
        }
    }
    return null
}
