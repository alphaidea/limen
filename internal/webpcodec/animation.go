package webpcodec

import (
	"encoding/binary"
	"image"
	"iter"
)

// EncodeAnimation wraps verified lossless full-canvas frames in an animation.
// The frame iterator may reuse its canvas after each yield.
func EncodeAnimation(size image.Point, loops int, frames iter.Seq2[image.Image, int], limit int) []byte {
	var dimensions [6]byte
	putUint24(dimensions[:3], size.X-1)
	putUint24(dimensions[3:], size.Y-1)
	var features [10]byte
	features[0] = 0x02
	copy(features[4:], dimensions[:])
	var control [6]byte
	binary.LittleEndian.PutUint16(control[4:], uint16(loops))
	out := appendChunk([]byte("RIFF\x00\x00\x00\x00WEBP"), "VP8X", features[:], nil)
	out = appendChunk(out, "ANIM", control[:], nil)
	var header [16]byte
	copy(header[6:], dimensions[:])
	header[15] = 0x02 // Replace the whole canvas, including transparent pixels.
	for frame, duration := range frames {
		// A standalone frame has a 12-byte RIFF header. ANMF adds 24 bytes.
		encoded, err := Encode(frame, limit-len(out)-12)
		if err != nil || encoded == nil {
			return nil
		}
		chunk, rest := nextChunk(encoded[12:])
		if chunkKind(chunk) != "VP8L" || len(chunk) < 13 || len(rest) != 0 {
			return nil
		}
		if chunk[12]&0x10 != 0 { // VP8L alpha flag.
			out[20] |= 0x10
		}
		putUint24(header[12:15], duration)
		out = appendChunk(out, "ANMF", header[:], chunk)
	}
	return finishRIFF(out)
}

func putUint24(p []byte, value int) {
	p[0], p[1], p[2] = byte(value), byte(value>>8), byte(value>>16)
}
