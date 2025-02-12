class Codec:
    def encode(self, strs):
        out = []
        for s in strs:
            out.append(s)
            out.append("/")
        return "".join(out)

    def decode(self, s):
        if not s.strip():
            return []
        parts = s.split("/")
        return parts[:-1]

