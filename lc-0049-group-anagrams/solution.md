# LeetCode 49 - Group Anagrams
**Source**: LeetCode 49 - Group Anagrams

## Problem
Given an array of strings, group the anagrams together. Two strings are anagrams if they contain the same characters with the same counts, just arranged differently. Return the grouped strings in any order.

## Examples
- Input: `["eat","tea","tan","ate","nat","bat"]`
  Output: `[["bat"],["nat","tan"],["ate","eat","tea"]]`
- Input: `[""]`
  Output: `[[""]]`

## Goal / Invariant
Build a bucket for each character signature. Strings that share the exact frequency of each letter belong in the same bucket, so counting letters becomes the invariant I check.

## Constraints
- `1 <= strs.length <= 10^4`
- Strings contain lowercase English letters.
- Output order within and across groups does not matter.

### 3. Detailed Reasoning — how I see it

If I try a brute-force comparison, I’d have to sort every string or compare it to every other string, which quickly turns into `O(n * m log m)` or worse. The idea I want is simpler: for each word, I compute a signature that represents how many times each letter appears. Anagrams share the same signature, so I can use that as a map key. Once every word lands in its bucket, each bucket becomes one group of anagrams.

To picture it, I imagine sorting socks into cubbies. Each sock has a pattern of stripes and dots (its letters). Instead of comparing every sock with every other sock, I write a quick barcode describing how many stripes of each color it has. Socks with the same barcode go into the same cubby instantly. If two socks look different but their barcodes match, I toss them together without overthinking. If a sock is blank (empty string), its barcode is all zeros so it ends up with its blank twin.

While sorting socks I keep asking:
- What if two socks are identical? Then their barcodes match exactly, so they land in the same cubby.
- What if a sock has letters out of order? The barcode ignores order, so it still matches; that’s the main point of the signature.
- What if I see an empty sock (empty string)? Its barcode is all zeros, so every empty sock shares the same cubby.
- What if there are many socks? I never compare sock-to-sock directly; I only touch each sock once to build its barcode, so the process stays linear in the input size.

Tiny walk-through with `["eat","tea","tan","ate","nat","bat"]`:
- `"eat"` → counts `a:1, e:1, t:1` → bucket `#1#0#1#...` → group starts with `["eat"]`.
+- `"tea"` has the same counts, so it joins the same bucket.
- `"tan"` → counts `a:1, n:1, t:1` → new bucket.
- `"ate"` matches the first bucket and gets appended.
- `"nat"` joins the second bucket.
- `"bat"` creates a third bucket by itself.
- When done, I read out the bucket values as the grouped anagrams.

Bird’s-eye flow:
- Prepare a map from signature to list of strings.
- For each word, count its letters into a 26-length array.
- Turn that array into a string/tuple key and append the word to the map entry.
- After processing all words, return the map values as the result list.

Edge cases I keep in mind:
- **Single string** → just returns `[["word"]]`.
- **Empty string entries** → signature of all zeros groups them properly.
- **Large inputs** → the signature-building stays `O(m)` per word, so the total remains `O(total characters)`.
- **Highly repeated letters** → counts can exceed 9, so the signature must be unambiguous (I use separators between counts).

Steps from thought to code:
1. Initialize an empty dictionary/map keyed by letter-count signature.
2. Loop through each string in the input.
3. For each string, create an array of 26 zeros.
4. Increment counts for every character in the string.
5. Convert the count array into a hashable key (string/tuple).
6. Append the original string to the list stored under that key.
7. After the loop, collect all the map values and return them.

## Approach — Letter-count signature buckets (O(n * m))
Intuition: Anagrams share identical character counts, so I bucket strings by their 26-count signature.

Algorithm: Count letters for each word, use the counts as a map key, append the word to that bucket.

Complexity Analysis: `O(total characters)` time, `O(total characters)` space for storing the groups and their signatures.

## Tests
- Go: canonicalized group comparisons for a basic set, single word, and empty strings.
- Kotlin: same cases executed through a small `main` runner.
- Python: `unittest` verifies the canonicalized group sets.

## Edge cases / pitfalls
- Use a signature that uniquely encodes counts to avoid collisions (`#count` pattern or tuple).
- Do not rely on output order; canonicalize in tests.
- Handle empty strings explicitly—they still produce valid signatures.

## Notes / Lessons learned
- Once I think of an anagram as just “same multiset of letters,” counting letters becomes the natural and minimal approach.
