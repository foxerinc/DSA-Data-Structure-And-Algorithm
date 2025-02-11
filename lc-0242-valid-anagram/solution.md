# LeetCode 242 - Valid Anagram
**Source**: LeetCode 242 - Valid Anagram

## Problem
Given two strings `s` and `t`, return `true` if `t` is an anagram of `s`, and `false` otherwise. Both strings contain lowercase letters and have no constraints beyond length.

## Examples
- Input: `s = "anagram"`, `t = "nagaram"` → Output: `true`
- Input: `s = "rat"`, `t = "car"` → Output: `false`

## Goal / Invariant
Count each character’s frequency in one string and make sure the other string uses exactly the same counts. If the counts line up perfectly, they are anagrams.

## Constraints
- Typically `1 <= s.length, t.length <= 5 * 10^4`
- Characters are lowercase English letters.

### 3. Detailed Reasoning — how I see it

The lazy approach would be to sort both strings and compare them, but sorting is `O(n log n)` and feels heavier than needed. Instead I keep a frequency map: add counts for the first string and subtract counts for the second. If everything balances to zero, the two strings are the same multiset of characters, so they must be anagrams. This avoids sorting and sticks to one pass per string.

I picture handing out colored beads to two kids. Kid A hands me beads from string `s`, and I toss them into labeled jars (`a`-jar, `b`-jar, etc.). Kid B hands me beads from string `t`, and for every bead I remove one from the matching jar. If any jar empties too early (goes negative), I know kid B used a character more times than kid A, so it cannot be an anagram. If all jars end exactly at zero, both kids handed me the same bead multiset.

While managing jars I keep asking:
- What if the lengths differ? Kid B hands out more beads overall, so we fail fast before counting anything.
- What if there is a character in `t` that never appeared in `s`? Its jar starts at zero, goes negative immediately, so I return false.
- What if both strings are empty? No kids, no beads, and everything balances at zero—return true.
- What if counts are huge? I still just increment/decrement integers; the total work stays linear.

Tiny walk-through with `s = "anagram"`, `t = "nagaram"`:
- Fill jars with `s`: `a:3, n:1, g:1, r:1, m:1`.
- Process `t`: remove one `n` (count goes 0), remove `a` twice (down to 1), remove `g`, `a` (down to 0), `r`, `a` (down to -1? no, because the counts matched), `m`.
- Every jar ends at zero, so the strings are anagrams.

Bird’s-eye flow:
- If lengths differ, return `false`.
- Create a map/array for character counts.
- Loop over `s` and increment counts.
- Loop over `t` and decrement counts; if any count goes negative, return `false`.
- If the loop ends without negatives, return `true`.

Edge cases I keep in mind:
- **Different lengths** → immediate false to save work.
- **Empty strings** → both zero-length strings are valid anagrams.
- **Characters outside `a-z`** → not in this problem, but a map works even if inputs widen later.
- **Large strings** → still linear time and memory.

Steps from thought to code:
1. Compare lengths; if they differ, return `false`.
2. Allocate a frequency map (hash map or fixed array of size 26).
3. For every char in `s`, increment its slot.
4. For every char in `t`, decrement its slot; if it dips below zero, return `false`.
5. If the loop finishes, return `true` (all counts balanced).

## Approach — Hash map frequency balance (O(n))
Intuition: two strings are anagrams exactly when they use each character the same number of times.

Algorithm: Count characters in the first string, subtract using the second, fail on any negative count.

Complexity Analysis: `O(n)` time to touch each character once; `O(1)` extra space since the alphabet is fixed.

## Tests
- Go: true cases (`anagram`, empty strings) and false cases (different letters, different lengths).
- Kotlin: mirrors the Go assertions via a simple `main`.
- Python: `unittest` checks the same scenarios.

## Edge cases / pitfalls
- Always guard on length mismatch first.
- Stop early if a count goes negative; no need to finish.
- Stick to simple data structures; this algorithm is minimal already.

## Notes / Lessons learned
- Thinking in terms of beads/jars helps me remember that it’s all about balancing counts—no sorting or extra loops needed.
