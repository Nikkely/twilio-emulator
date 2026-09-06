package main

import (
	"math"
	"testing"
)

func TestMulawRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		sample int16
	}{
		{"zero", 0},
		{"positive small", 100},
		{"negative small", -100},
		{"positive large", 16000},
		{"negative large", -16000},
		{"max", math.MaxInt16},
		{"min", math.MinInt16 + 1},
		{"silence", 0},
		{"mid positive", 8000},
		{"mid negative", -8000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded := MulawEncode(tt.sample)
			decoded := MulawDecode(encoded)
			// μ-law is lossy; check that the round-trip error is within tolerance
			diff := math.Abs(float64(tt.sample) - float64(decoded))
			tolerance := math.Abs(float64(tt.sample))*0.1 + 40
			if diff > tolerance {
				t.Errorf("sample=%d encoded=0x%02x decoded=%d diff=%.0f tolerance=%.0f",
					tt.sample, encoded, decoded, diff, tolerance)
			}
		})
	}
}

func TestMulawSlice(t *testing.T) {
	pcm := []int16{0, 1000, -1000, 16000, -16000}
	encoded := MulawEncodeSlice(pcm)
	if len(encoded) != len(pcm) {
		t.Fatalf("encoded length %d != %d", len(encoded), len(pcm))
	}
	decoded := MulawDecodeSlice(encoded)
	if len(decoded) != len(pcm) {
		t.Fatalf("decoded length %d != %d", len(decoded), len(pcm))
	}
	for i, orig := range pcm {
		diff := math.Abs(float64(orig) - float64(decoded[i]))
		tolerance := math.Abs(float64(orig))*0.1 + 40
		if diff > tolerance {
			t.Errorf("index %d: orig=%d decoded=%d diff=%.0f", i, orig, decoded[i], diff)
		}
	}
}

func TestMulawEncodeKnownValues(t *testing.T) {
	// Silence (0) should encode to 0xFF in standard μ-law
	encoded := MulawEncode(0)
	if encoded != 0xFF {
		t.Errorf("silence: got 0x%02x, want 0xFF", encoded)
	}
}
