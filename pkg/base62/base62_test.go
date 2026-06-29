package base62

import (
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	tests := []struct {
		num uint64
		str string
	}{
		{0, "a"},
		{1, "b"},
		{61, "9"},
		{62, "ba"},
		{123456789, "iwaUH"},
	}

	for _, tt := range tests {
		encoded := Encode(tt.num)
		if encoded != tt.str {
			t.Errorf("Encode(%d) = %s; want %s", tt.num, encoded, tt.str)
		}

		decoded, err := Decode(tt.str)
		if err != nil {
			t.Errorf("Decode(%s) returned error: %v", tt.str, err)
		}
		if decoded != tt.num {
			t.Errorf("Decode(%s) = %d; want %d", tt.str, decoded, tt.num)
		}
	}
}

func TestRoundtrip(t *testing.T) {
	for i := uint64(0); i < 100000; i++ {
		enc := Encode(i)
		dec, err := Decode(enc)
		if err != nil {
			t.Fatalf("Decode(%s) returned error on index %d: %v", enc, i, err)
		}
		if dec != i {
			t.Fatalf("Roundtrip failed for index %d: got %d after encoding to %s", i, dec, enc)
		}
	}
}

func TestDecodeInvalid(t *testing.T) {
	_, err := Decode("abc-123")
	if err == nil {
		t.Error("Decode(\"abc-123\") expected error, got nil")
	}

	_, err = Decode("")
	if err == nil {
		t.Error("Decode(\"\") expected error, got nil")
	}
}
