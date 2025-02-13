# LeetCode 347 - Top K Frequent Elements
**Source**: LeetCode 347 - Top K Frequent Elements

## Problem
Given an integer array `nums` and an integer `k`, return the `k` most frequent elements. Order of the result does not matter, but all returned elements must be among the `k` most common values in the input.

## Examples
- Input: `nums = [1,1,1,2,2,3]`, `k = 2` → Output: `[1,2]`
- Input: `nums = [4,4]`, `k = 1` → Output: `[4]`

## Goal / Invariant
Count how often each number appears, then pull out the `k` numbers with the highest counts. I keep a frequency map as the core invariant and use buckets to group numbers by frequency.

## Constraints
- Usually `1 <= nums.length <= 10^5`
- `k` is at least `1` and at most the number of unique elements.

### 3. Detailed Reasoning — how I see it

The direct but slow way would be to count frequencies and then sort the distinct numbers by how many times they appear; that costs `O(n log n)`. Instead, I realize that the maximum frequency any number can have is `len(nums)`, so I can create buckets where index `i` holds all numbers that appear exactly `i` times. After filling the buckets, I walk them from the highest index down, collecting numbers until I have `k` of them. This turns the problem into linear time.

In my head, I treat each number like a customer visiting a cafe. Every time a customer shows up, I drop a pebble into their personal jar (the frequency map). When I’m done counting visits, I pour the jars into shelves: shelf 1 holds customers who came once, shelf 2 holds customers who came twice, and so on. The question “who are my top `k` regulars?” becomes “start from the highest shelf and pick customers until I have `k` names.” I never need to sort the customers, only to group them by how often they came.

A few “what if” checks keep me grounded:
- What if all numbers are the same? Then one bucket holds that number at a high frequency, and I just return it.
- What if there’s only one element in the array? Then it appears once, lands in bucket 1, and I return it if `k = 1`.
- What if `k` equals the number of unique elements? Then I eventually collect everything from the buckets, just in frequency order from high to low.

Tiny walk-through with `nums = [1,1,1,2,2,3]`, `k = 2`:
- First count: `1` appears 3 times, `2` appears 2 times, `3` appears 1 time.
- Make buckets of size `len(nums) + 1 = 7`; put `1` into bucket 3, `2` into bucket 2, `3` into bucket 1.
- Walk buckets from index 6 down: skip empty until 3, take `1`; then from 2 take `2`. I now have `[1,2]` and stop.

Bird’s-eye flow:
- Use a frequency map to count each number’s occurrences.
- Allocate an array of lists (`buckets`) where index is frequency.
- For each `(num, freq)` pair, append `num` into `buckets[freq]`.
- Walk from the end of `buckets` down to index 0, adding numbers to the result until its size reaches `k`.
- Return the first `k` elements of the result.

Edge cases I keep in mind:
- **Single element array** → still handled correctly, because the only number lands in bucket 1.
- **All same numbers** → they gather into one high-frequency bucket, so they are always picked first.
- **k equal to unique count** → I end up returning all unique numbers.

Steps from thought to code:
1. Initialize an empty map `freq` from number to count.
2. Loop over `nums` and increment `freq[num]` for each element.
3. Create a `buckets` list of empty lists of size `len(nums) + 1`.
4. For each `(num, count)` in `freq`, append `num` into `buckets[count]`.
5. Walk `buckets` from the end to the start, appending contents into a result list.
6. Stop once the result size is at least `k`, then return the first `k` values.

## Approach — Frequency buckets (O(n))
Intuition: instead of sorting by frequency, bucket numbers by how often they appear and scan buckets from high to low.

Algorithm: frequency map → buckets by frequency → collect from highest buckets until `k` elements are gathered.

Complexity Analysis: `O(n)` time and `O(n)` space for counts and buckets.

## Tests
- Go: basic multi-frequency case, single element, and all-same tests.
- Kotlin: mirrors the Go cases via a `main` runner.
- Python: `unittest` version tests the same scenarios.

## Edge cases / pitfalls
- Buckets must be `len(nums) + 1` long so the frequency index is always valid.
- The order of elements within the result doesn’t matter, so tests sort before comparing.

## Notes / Lessons learned
- Thinking in terms of “frequency shelves” makes it obvious I only need to walk shelves from top to bottom instead of sorting every customer.

