# LeetCode 1 - Two Sum
**Source**: LeetCode 1 - Two Sum

## Problem
Given an integer array `nums` and an integer `target`, return indices of the two numbers such that they add up to `target`. Each input has exactly one solution, and you may not use the same element twice. Return the answer in any order.

## Examples
- Input: `[2, 7, 11, 15]`, `target = 9`
  Output: `[0, 1]`
- Input: `[3, 2, 4]`, `target = 6`
  Output: `[1, 2]`

## Goal / Invariant
Find one pair of indices whose values sum to the target. While scanning, keep track of values already seen so I can tell quickly if the needed complement was encountered before.

## Constraints
- `2 <= nums.length`
- Values can be negative or positive.
- Exactly one valid answer exists; if none, functions return `nil` / `null` / `None` in this repo.

### 3. Detailed Reasoning — how I see it

When I look at this problem, I just want a clean way to find two numbers that hit the target without reusing the same index. The first thing that comes to mind is brute force: try every pair with two loops and return when the sum matches. That works, but it is `O(n^2)` and feels too slow for big arrays. The small improvement is to remember what I have seen so far in a hash map, so every time I see a new number I can instantly check if its partner `target - num` was already there. With that, I only scan the array once and still keep the logic very simple.

For the picture in my head, I imagine I’m packing items into a box with a fixed weight limit. Each item has a certain weight (the number in the array), and I want to find two items that together fit exactly into the box (the target). When I pick up a new item, I immediately ask: “how many kilos do I still have left if I use this one?” Then I look into a small note of weights I’ve already seen. If the “remaining weight” is already on my note, I know those two items make a perfect pair. If not, I just write down the current weight and keep going.

In that box story, I also naturally think in “what if” terms:
- What if I see the same weight twice? Then the first copy is already on my note, and the second one finds it and forms a pair (this is like duplicates in the array).
- What if some items had strange negative weights? The math “target - weight” still works, so my note system doesn’t break (this is like handling negative numbers).
- What if I reach the end of the pile and never find a match? Then I simply accept there is no valid pair for this box setup (this maps to the no-solution case and related tests).

Small example, `nums = [2, 7, 11, 15]`, `target = 9`:
- Start with an empty map.
- At index `0`, value `2`, I need `7`. The map is empty, so I store `2 -> 0`.
- At index `1`, value `7`, I need `2`. This time `2` is already in the map with index `0`, so I immediately know the answer is `[0, 1]` and I can stop thinking.

High-level flow:
- Start with an empty `value -> index` map.
- For each `(index, value)` in `nums`, compute `complement = target - value`.
- If `complement` exists in the map, return `[map[complement], index]`.
- Otherwise store `value -> index` in the map and continue.
- If I finish the loop with no match, I return no result.

Edge cases I keep in mind:
- **Duplicates** matter because two equal numbers can form the sum; storing the first index lets the second one find it.
- **Negative numbers** are fine because subtraction still works the same way for complements.
- **No solution** can happen in practice, so I return `nil`/`null`/`None` to say “no pair found” in these implementations.
- The problem states there is a **single valid answer**, so I am safe to return as soon as I hit the first matching pair.

Turning it into code from this idea:
1. Create an empty map from number value to its index.
2. Loop through the array with both the index and the value.
3. For each value, compute `complement = target - value`.
4. If `complement` is already in the map, return the stored index together with the current index.
5. If not, store the current `value -> index` in the map and continue the loop.
6. If I reach the end without finding anything, return an “empty” answer (`nil`/`null`/`None`).
7. As a simpler but slower alternative, I can still fall back to the brute-force version where I run two loops over `i` and `j > i` and return `[i, j]` as soon as `nums[i] + nums[j] == target`.

## Approach 1 — Hash Map (O(n))
Intuition: Keep a map of seen numbers to know instantly if the current number’s complement was seen earlier.

Algorithm: Single pass over the array; for each element, check the complement in the map before storing the current element.

Complexity Analysis: `O(n)` time, `O(n)` extra space for the map.

## Approach 2 — Brute Force (O(n^2))
Intuition: Check every possible pair until a matching sum appears.

Algorithm: Nested loops over all `i < j` pairs; return when `nums[i] + nums[j] == target`.

Complexity Analysis: `O(n^2)` time, `O(1)` extra space.

## Tests
- Go: table-style unit tests for hash and brute-force functions, plus a no-match case.
- Kotlin: lightweight `main`-driven checks mirroring the Go cases.
- Python: `unittest` cases for the two functions and the no-match path.

## Edge cases / pitfalls
- Complement check must happen before storing the current number to avoid using the same index twice.
- Keep return types consistent (`nil`/`null`/`None`) when there is no pair.

## Notes / Lessons learned
- The hash map pass stays the cleanest for this problem; the brute-force version is still handy for clarity and quick cross-checks.
