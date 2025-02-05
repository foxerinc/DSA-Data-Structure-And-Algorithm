# LeetCode 3 - Longest Substring Without Repeating Characters
**Source**: LeetCode 3 - Longest Substring Without Repeating Characters

## Problem
Given a string `s`, find the length of the longest substring without repeating characters. A substring is a contiguous block of characters; once a letter repeats within the current window, I need to adjust the window to keep everything unique.

## Examples
- Input: `"abcabcbb"` → Output: `3` (`"abc"`)
- Input: `"bbbbb"` → Output: `1` (`"b"`)

## Goal / Invariant
Maintain a sliding window of unique characters. As I extend the window from the right, I keep a map of the last index seen for each character so I can quickly move the left boundary whenever I see a repeat.

## Constraints
- `0 <= s.length`
- ASCII letters, digits, symbols (not just lowercase).
- Answer fits in a standard 32-bit integer since it is at most the string length.

### 3. Detailed Reasoning — how I see it

This problem screams “sliding window” because I only care about contiguous substrings. The brute-force idea is to check every substring, but that is `O(n^2)` or worse and wastes work re-counting characters. Instead, I focus on one window at a time: expand to the right, and whenever a repeat appears I shrink from the left just enough to drop the previous occurrence. I keep a hash map from character to its last index so I can jump the left pointer forward in constant time.

My mental picture is walking down a hallway hanging paintings. Each painting represents a character. I carry a stretchy frame that highlights a row of paintings (the current substring). As I slide the frame along the hallway, I call out the paintings by letter. If I ever call a letter I already called while it’s still inside the frame, I yank the left edge forward just past the previous copy so the frame only holds unique pieces again. All the while I remember the widest frame I managed to keep without duplicates.

In that hallway story I keep asking:
- What if the same painting appears again outside my current frame? Then nothing changes; I only react if the last index recorded is still inside the frame (`>= left`).
- What if the hallway has repeated sections of the same painting (like `"aaaa"`)? I move the frame’s left edge forward each time, so the max stays at 1.
- What if the hallway is empty? The frame never expands, so the result stays 0, which is fine.
- What if the repeated letters are far apart? The map lets me jump the left edge directly to the right place, so the window never shrinks too much.

Tiny walk-through with `"pwwkew"`:
- Start `left = 0`, max = 0.
- Read `'p'` at index 0: no repeat, max becomes 1.
- Read `'w'` at index 1: still unique, max becomes 2.
- Read `'w'` at index 2: repeat inside window (last `'w'` at 1), so move `left` to `1 + 1 = 2`. Current window length is `1`.
- Read `'k'` at index 3: window expands to `"wk"`, max becomes 2 again.
- Read `'e'` at index 4: window `"wke"` → max becomes 3.
- Read `'w'` at index 5: last `'w'` at index 2 but that is left of the current window start (2), so left stays; window `"kew"` keeps length 3, which is the answer.

Bird’s-eye flow:
- Keep `left = 0`, `maxLen = 0`, and a `lastIndex` map.
- For each `right` index:
  - If `s[right]` exists in `lastIndex` and the stored index is `>= left`, set `left = lastIndex[ch] + 1`.
  - Update `lastIndex[ch] = right`.
  - Update `maxLen = max(maxLen, right - left + 1)`.
- Return `maxLen` at the end.

Edge cases I keep in mind:
- **Empty string** → returns 0 because the loop never runs.
- **All identical characters** → window length never grows beyond 1.
- **Full ASCII set / symbols** → using a map keyed by rune/char handles everything.
- **Very long strings** → the sliding window only moves forward, so it stays `O(n)` time and `O(k)` space where `k` is unique characters in the window.

Steps from thought to code:
1. Initialize an empty map `lastIndex` and integers `left = 0`, `maxLen = 0`.
2. Loop through the string with index `right`.
3. For each `ch = s[right]`, check if it exists in `lastIndex` with value `idx`.
4. If `idx >= left`, move `left` to `idx + 1` to drop the repeated char from the window.
5. Set `lastIndex[ch] = right`.
6. Compute current length `right - left + 1` and update `maxLen`.
7. After the loop, return `maxLen`.

## Approach — Sliding window with last-seen map (O(n))
Intuition: Keep a moving window of unique characters; when a repeat appears, jump the left edge just past the previous occurrence.

Algorithm: Track last-seen index of each character, adjust `left` pointer, update `maxLen` every step.

Complexity Analysis: `O(n)` time because each character is processed once; `O(min(n, alphabet))` extra space for the map.

## Tests
- Go: unit tests for repeating strings, mixed cases, and empty input.
- Kotlin: `main`-driven checks mirror the Go tests.
- Python: `unittest` module covers the same cases.

## Edge cases / pitfalls
- Guard for empty strings before indexing.
- Only move `left` forward; never move it backward even if you see an earlier index.
- Store indexes, not counts, so you can jump directly to the right boundary.

## Notes / Lessons learned
- Thinking about the sliding frame makes it obvious that each character prompts either an expand or a shrink, never both, which keeps the complexity clean.
