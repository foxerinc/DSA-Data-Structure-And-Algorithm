from collections import defaultdict


def group_anagrams(strs):
    buckets = defaultdict(list)
    for word in strs:
        count = [0] * 26
        for ch in word:
            count[ord(ch) - ord("a")] += 1
        key = tuple(count)
        buckets[key].append(word)
    return list(buckets.values())
