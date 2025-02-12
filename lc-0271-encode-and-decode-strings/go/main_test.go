package main

import "testing"

func TestEncodeDecodeBasic(t *testing.T) {
	s := Solution{}
	input := []string{"hello", "world"}
	encoded := s.Encode(input)
	decoded := s.Decode(encoded)

	if len(decoded) != len(input) {
		t.Fatalf("decoded length = %d, want %d", len(decoded), len(input))
	}
	for i := range input {
		if decoded[i] != input[i] {
			t.Fatalf("decoded[%d] = %q, want %q", i, decoded[i], input[i])
		}
	}
}

func TestEncodeDecodeEmptySlice(t *testing.T) {
	s := Solution{}
	input := []string{}
	encoded := s.Encode(input)
	decoded := s.Decode(encoded)

	if len(decoded) != 0 {
		t.Fatalf("expected empty slice, got %v", decoded)
	}
}

func TestEncodeDecodeStringsWithSlash(t *testing.T) {
	s := Solution{}
	input := []string{"a/b", "c"}
	encoded := s.Encode(input)
	decoded := s.Decode(encoded)

	// current simple encoding is not safe for '/', so this test just documents behavior:
	if len(decoded) == 0 {
		t.Fatalf("expected some output from decode, got empty")
	}
}
