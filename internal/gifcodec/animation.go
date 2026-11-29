package gifcodec

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/gif"

	"github.com/alphaidea/limen/internal/webpcodec"
)

// AnimatedWebP returns a smaller lossless animation for supported GIF inputs.
func AnimatedWebP(input []byte, limit int) []byte {
	disposals := animationDisposals(input)
	if len(disposals) < 2 {
		return nil
	}
	animation, err := gif.DecodeAll(bytes.NewReader(input))
	if err != nil || len(animation.Image) != len(disposals) || animation.LoopCount == 65535 {
		return nil
	}
	loops := 0
	if animation.LoopCount != 0 {
		// GIF stores repeats after the first play. WebP stores total plays.
		loops = max(1, animation.LoopCount+1)
	}
	bounds := image.Rect(0, 0, animation.Config.Width, animation.Config.Height)
	frames := func(yield func(image.Image, int) bool) {
		canvas := image.NewNRGBA(bounds)
		for i, frame := range animation.Image {
			rect := frame.Bounds()
			var previous *image.NRGBA
			if disposals[i] == gif.DisposalPrevious {
				previous = image.NewNRGBA(rect)
				draw.Draw(previous, rect, canvas, rect.Min, draw.Src)
			}
			draw.Draw(canvas, rect, frame, rect.Min, draw.Over)
			if !yield(canvas, animation.Delay[i]*10) {
				return
			}
			switch disposals[i] {
			case gif.DisposalBackground:
				// Browser GIF decoders clear the disposed rectangle to transparency.
				draw.Draw(canvas, rect, image.Transparent, image.Point{}, draw.Src)
			case gif.DisposalPrevious:
				draw.Draw(canvas, rect, previous, rect.Min, draw.Src)
			}
		}
	}
	return webpcodec.EncodeAnimation(bounds.Size(), loops, frames, limit)
}

// animationDisposals checks the block layout and bounds the total area to
// composite before DecodeAll allocates any frames.
// Disposal applies only to the frame after its graphic control extension.
func animationDisposals(input []byte) []byte {
	if len(input) < 13 || len(input) > 64<<20 || input[12] != 0 {
		return nil
	}
	width := int(binary.LittleEndian.Uint16(input[6:]))
	height := int(binary.LittleEndian.Uint16(input[8:]))
	if width == 0 || height == 0 || width > 16383 || height > 16383 || width > 4_000_000/height {
		return nil
	}
	frameLimit := min(256, 16_000_000/(width*height))
	pos := 13
	if input[10]&128 != 0 {
		pos += 3 * (2 << (input[10] & 7))
	}
	var disposals []byte
	var disposal byte
	var hasControl, hasLoop bool
	for pos < len(input) {
		switch input[pos] {
		case 0x3b:
			if pos == len(input)-1 && !hasControl {
				return disposals
			}
			return nil
		case 0x21:
			if pos+2 > len(input) {
				return nil
			}
			label := input[pos+1]
			pos += 2
			switch label {
			case 0xf9:
				if hasControl || pos+6 > len(input) || input[pos] != 4 || input[pos+5] != 0 || input[pos+1]&0xe2 != 0 {
					return nil
				}
				disposal = input[pos+1] >> 2 & 7
				if disposal > gif.DisposalPrevious {
					return nil
				}
				hasControl = true
			case 0xff:
				if hasLoop || len(disposals) != 0 || pos+17 > len(input) ||
					string(input[pos:pos+14]) != "\x0bNETSCAPE2.0\x03\x01" || input[pos+16] != 0 {
					return nil
				}
				hasLoop = true
			case 0xfe:
				// Comments do not affect presentation.
			default:
				return nil
			}
		case 0x2c:
			if len(disposals) == frameLimit || pos+10 > len(input) {
				return nil
			}
			x := int(binary.LittleEndian.Uint16(input[pos+1:]))
			y := int(binary.LittleEndian.Uint16(input[pos+3:]))
			w := int(binary.LittleEndian.Uint16(input[pos+5:]))
			h := int(binary.LittleEndian.Uint16(input[pos+7:]))
			if w == 0 || h == 0 || x+w > width || y+h > height {
				return nil
			}
			flags := input[pos+9]
			pos += 10
			if flags&128 != 0 {
				pos += 3 * (2 << (flags & 7))
			}
			pos++ // LZW minimum code size.
			disposals = append(disposals, disposal)
			disposal, hasControl = 0, false
		default:
			return nil
		}
		end, _, err := blocks(input, pos, false)
		if err != nil {
			return nil
		}
		pos = end
	}
	return nil
}
