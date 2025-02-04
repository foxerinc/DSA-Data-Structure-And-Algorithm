# LeetCode 2 - Add Two Numbers
**Source**: LeetCode 2 - Add Two Numbers

## Problem
Two non-empty linked lists store two non-negative integers in reverse order (each node is a digit). Add the two numbers and return the result as a linked list in the same reverse-order format. Each linked list node contains a single digit, and the digits are stored such that the 1's digit is at the head of the list.

## Examples
- Input: `l1 = [2, 4, 3]`, `l2 = [5, 6, 4]`
  Output: `[7, 0, 8]`
- Input: `l1 = [0]`, `l2 = [0]`
  Output: `[0]`

## Goal / Invariant
Walk through both lists simultaneously, add digit by digit, and carry extra tens across nodes. At every step I only keep the ones digit in the new node and the carry for the next nodes.

## Constraints
- `1 <= l1.length, l2.length`
- Each node stores digits `0-9`.
- Numbers do not have leading zero unless the number is zero itself.

### 3. Detailed Reasoning — how I see it

When I face this problem, I read it as a manual column-addition exercise but stretched across two linked lists. I could convert each list to an integer, sum them, then convert back, but that risks overflow and ignores the nice property that the digits already come in reverse order. Instead, I walk the lists at the same time, add the digits plus the carry, drop the ones digit into the result, and move the carry forward. That single pass stays linear, keeps the logic grounded in the linked-list format, and never needs big-int tricks.

I picture myself running a relay race with two friends. Each friend hands me a card containing one digit (the current node). I look at both cards and add them together with the extra “energy” I might still be holding from the previous lap (the carry). Whatever sum I get, I place the ones digit into a bucket that represents the answer list, and I keep the tens digit as the new carry. Then I pass along to the next pair of friends (next nodes). If one friend runs out of cards, I treat their card as zero and keep going until both lists run dry. What if both friends finish but I still have leftover “energy”? Then I just create one more card with that carry value and drop it into the bucket—this matches the extra node when the final carry is non-zero.

In that mental race I keep asking “what if” to stay honest:
- What if one list is longer than the other? Then one friend still hands me cards while the other doesn’t, so I treat the missing card as zero; the loop condition already allows that.
- What if the addition keeps creating carries for many steps (like lots of 9s)? I just keep holding on to the carry each lap; the code stores it in `carry` and uses it in the next addition.
- What if both numbers are just zero? Then each lap I add `0 + 0 + carry`, so I get a single zero node, matching the simplest test.
- What if there is still carry after both lists end? That means I still have energy left, so I create a final node with that carry. The tests cover the long carry chain to ensure I don’t forget it.

Tiny walk-through with `l1 = [2, 4, 3]` and `l2 = [5, 6, 4]`:
- Start `carry = 0`. Add `2 + 5 + 0 = 7`, push `7`, carry `0`.
- Move to next: `4 + 6 + 0 = 10`, push `0`, carry `1`.
- Next: `3 + 4 + 1 = 8`, push `8`, carry `0`.
- No nodes left and carry is `0`, so I’m done with `[7, 0, 8]`.

Bird’s-eye flow:
- Keep a dummy head so building the result stays easy.
- Iterate while either list still has nodes.
- For each step: take the current values (using `0` when a list is empty), add them with the carry, push `sum % 10` to the result, and set `carry = sum / 10`.
- After the loop, append one last node if `carry > 0`.

Edge cases I keep in mind:
- **Different lengths** — important because many test cases have uneven lists; treating missing nodes as zero keeps the math correct.
- **All 9s / long carry chains** — ensures I push a final node when carry remains.
- **Both numbers equal zero** — ensures I still return a single node, not `nil`.
- **Leading zeros** — problem guarantees they only happen for the value zero, so I don’t need extra cleanup.

Steps from thought to code:
1. Create a dummy head and a `current` pointer so I can append nodes easily.
2. Keep two pointers (`p`, `q`) for the two lists and a `carry` variable starting at zero.
3. Loop while either pointer is not `nil`.
4. Pull their digit values (use zero when a pointer is `nil`).
5. Add the digits plus `carry`, set `carry = sum / 10`, and create a node with `sum % 10`.
6. Move `current` forward and advance `p` and `q` when they exist.
7. After the loop, append a node with the remaining carry if it’s greater than zero.
8. Return `dummy.next` so the head node is the actual start of the sum list.

## Approach — Iterative digit addition (O(n))
Intuition: simulate elementary-school column addition directly on the linked lists, one digit at a time, passing carry along.

Algorithm: Traverse both lists simultaneously, create new nodes for each `sum % 10`, and propagate carry as `sum / 10`.

Complexity Analysis: `O(n)` time because each node is processed exactly once; `O(1)` extra space besides the output list.

## Tests
- Go: unit tests covering the example, a long carry chain, and the zero case.
- Kotlin: main-driven tests mirroring the Go cases.
- Python: `unittest` module ensures the same scenarios pass.

## Edge cases / pitfalls
- Always check both lists in the loop condition; otherwise the longer list would be truncated.
- Store and reuse `carry` after every addition, including the final leftover.
- Using a dummy head keeps pointer handling simple; skipping it typically causes off-by-one bugs.

## Notes / Lessons learned
- Thinking about the relay race (or manual addition) keeps the implementation honest: never skip the carry and always treat missing digits as zero.
