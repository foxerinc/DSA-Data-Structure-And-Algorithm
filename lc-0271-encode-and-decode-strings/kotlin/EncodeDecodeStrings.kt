class Codec {
    fun encode(strs: List<String>): String {
        val builder = StringBuilder()
        for (s in strs) {
            builder.append(s).append("/")
        }
        return builder.toString()
    }

    fun decode(s: String): List<String> {
        if (s.isBlank()) return emptyList()
        val parts = s.split("/")
        if (parts.isEmpty()) return emptyList()
        return parts.dropLast(1)
    }
}

