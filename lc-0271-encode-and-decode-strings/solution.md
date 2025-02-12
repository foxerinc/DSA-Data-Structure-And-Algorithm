# LeetCode 271 - Encode and Decode Strings
**Source**: LeetCode 271 - Encode and Decode Strings

## Problem
Design an algorithm to encode a list of strings into a single string, and a decode algorithm to get the original list back. The encoded string should be a single blob that the decoder can fully reverse back into the exact same list of strings.

## Examples
- Input: `["hello", "world"]`
  Output: `"hello/world/"`
- Input: `[]`
  Output: `""` (empty string encodes an empty list)

## Goal / Invariant
Keep the encoder and decoder in sync using a simple, shared rule. I decided to separate strings using a `/` marker and always end the final string with a trailing `/`, so decoding can safely split and drop the last empty piece.

## Constraints
- Strings can be empty.
- This simple version assumes `/` itself is not part of the original strings, or I’m okay with losing that distinction.

### 3. Detailed Reasoning — how I see it

I wanted a very simple encode/decode pair, not a fully general binary protocol. The naive idea is: just join with a delimiter, and split on that delimiter. That works as long as the delimiter never appears inside the original strings. So I pick a character (`/`) that I’m fine treating as special and decide that every encoded list ends in `/`. On decode, I can then split by `/` and drop the last empty element.

In my head, it feels like writing words on a strip of paper and placing a small divider between them. Each original string is a word, and `/` is the divider. The encoder simply writes `word + divider` for each entry. The decoder reads the strip, cuts it at each divider, and discards the final empty piece after the last divider. If the paper is blank, the decoder returns an empty list.

I also run a few “what if” checks in this picture:
- What if the list is empty? Then the encoder writes nothing, and the decoder sees an empty strip and returns an empty list.
- What if one of the strings is empty? Then the encoder still writes just `/`, and the decoder sees a zero-length piece between two dividers—if I want to support true empty strings, I would need a slightly richer scheme.
- What if a string contains `/`? Then the strip becomes ambiguous because the decoder can’t tell divider from content; in this simple version I accept that limitation and document it.

Tiny walk-through with `["hello", "world"]`:
- Encoder starts with an empty result.
- Adds `"hello"` then `/` → `"hello/"`.
- Adds `"world"` then `/` → final `"hello/world/"`.
- Decoder splits on `/` → `["hello", "world", ""]` and drops the last empty one → `["hello", "world"]`.

Bird’s-eye flow:
- Encode:
  - Start with an empty builder.
  - For each string, append it and then append `/`.
  - Return the final concatenated string.
- Decode:
  - If the string is blank/whitespace, return an empty list.
  - Split the string by `/`.
  - Drop the last element (it is empty because of the trailing `/`) and return the rest.

Edge cases I keep in mind:
- **Empty list** → encodes to `""`, decodes back to `[]`.
- **Whitespace-only encoded string** → treated as empty.
- **Delimiter inside string** → not supported by this simple approach; the more robust length-prefixed version in comments would handle it.

Steps from thought to code:
1. In `Encode`, iterate over the slice/list and build a string by appending each value plus `/`.
2. Return that combined string.
3. In `Decode`, handle the case where the input is empty or only whitespace by returning an empty list.
4. Otherwise, split the string on `/`.
5. Return all parts except the last one.

## Approach — Simple delimiter-based codec (O(total chars))
Intuition: Use a special character plus a trailing marker as a cheap, shared contract between encoder and decoder.

Algorithm: Join all strings with `/` as a separator and trailing marker; split by `/` and drop the last piece.

Complexity Analysis: `O(total characters)` time and space due to building and splitting one big string.

## Tests
- Go: basic encode/decode and empty-slice tests (plus a note about `/` inside strings).
- Kotlin: same basic and empty-list cases using a `Codec` class.
- Python: mirror of the Kotlin tests via `unittest`.

## Edge cases / pitfalls
- The delimiter cannot safely appear in the original data without a richer encoding.
- Forgetting the trailing `/` would break the simple “drop last empty element” trick.

## Notes / Lessons learned
- This is intentionally a minimal, easy-to-read codec; for production-level robustness I’d switch to the length-prefixed variant kept in comments.

