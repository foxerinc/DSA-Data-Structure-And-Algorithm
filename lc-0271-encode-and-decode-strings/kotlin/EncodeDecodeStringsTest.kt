private fun testBasicEncodeDecode() {
    val codec = Codec()
    val input = listOf("hello", "world")
    val encoded = codec.encode(input)
    val decoded = codec.decode(encoded)
    if (decoded != input) {
        error("basic encode/decode expected $input but got $decoded")
    }
}

private fun testEmptyList() {
    val codec = Codec()
    val input = emptyList<String>()
    val encoded = codec.encode(input)
    val decoded = codec.decode(encoded)
    if (decoded.isNotEmpty()) {
        error("empty list should decode to empty list, got $decoded")
    }
}

fun main() {
    testBasicEncodeDecode()
    testEmptyList()
    println("All Kotlin encode/decode tests passed")
}

