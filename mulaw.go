package main

const mulawBias = 0x84
const mulawClip = 32635

// MulawEncode converts a 16-bit linear PCM sample to μ-law.
func MulawEncode(sample int16) byte {
	sign := 0
	s := int(sample)
	if s < 0 {
		sign = 0x80
		s = -s
	}
	if s > mulawClip {
		s = mulawClip
	}
	s += mulawBias

	// Find the exponent (segment)
	exp := 7
	mask := 0x4000
	for i := 0; i < 8; i++ {
		if s&mask != 0 {
			exp = 7 - i
			break
		}
		mask >>= 1
	}

	mantissa := (s >> (uint(exp) + 3)) & 0x0F
	ulawByte := byte(sign | (exp << 4) | mantissa)
	return ^ulawByte
}

// MulawDecode converts a μ-law byte to a 16-bit linear PCM sample.
func MulawDecode(ulawByte byte) int16 {
	ulawByte = ^ulawByte
	sign := ulawByte & 0x80
	exp := int((ulawByte >> 4) & 0x07)
	mantissa := int(ulawByte & 0x0F)
	// Reconstruct the magnitude
	sample := (((2*mantissa + 1) << (uint(exp) + 3)) + mulawBias) - mulawBias
	// Simplified: sample = (2*mantissa + 1) << (exp + 3)
	sample = (2*mantissa + 1) << (uint(exp) + 3)
	if sign != 0 {
		return -int16(sample)
	}
	return int16(sample)
}

// MulawEncodeSlice encodes a slice of int16 PCM samples to μ-law bytes.
func MulawEncodeSlice(pcm []int16) []byte {
	out := make([]byte, len(pcm))
	for i, s := range pcm {
		out[i] = MulawEncode(s)
	}
	return out
}

// MulawDecodeSlice decodes a slice of μ-law bytes to int16 PCM samples.
func MulawDecodeSlice(ulaw []byte) []int16 {
	out := make([]int16, len(ulaw))
	for i, b := range ulaw {
		out[i] = MulawDecode(b)
	}
	return out
}
