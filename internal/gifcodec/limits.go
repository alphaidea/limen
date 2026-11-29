package gifcodec

import "encoding/binary"

// Inspect identifies metadata and checks GIF limits without decoding raster data.
func Inspect(input []byte, maxFrames, maxCanvasPixels uint64) (metadata, exceeded bool, err error) {
	if len(input) < 13 {
		return false, false, errInvalid
	}
	width := int(binary.LittleEndian.Uint16(input[6:]))
	height := int(binary.LittleEndian.Uint16(input[8:]))
	if width == 0 || height == 0 {
		return false, false, errInvalid
	}
	canvasPixels := uint64(width) * uint64(height)
	position := 13
	if input[10]&128 != 0 {
		position += 3 * (2 << (input[10] & 7))
	}
	var frames uint64
	for position < len(input) {
		switch input[position] {
		case 0x3b:
			if frames == 0 || position != len(input)-1 {
				return false, false, errInvalid
			}
			return metadata, false, nil
		case 0x21:
			if len(input)-position < 3 {
				return false, false, errInvalid
			}
			label := input[position+1]
			position += 2
			if label != 0xf9 && !isLoopExtension(label, input[position:]) {
				metadata = true
			}
		case 0x2c:
			if len(input)-position < 10 {
				return false, false, errInvalid
			}
			left := int(binary.LittleEndian.Uint16(input[position+1:]))
			top := int(binary.LittleEndian.Uint16(input[position+3:]))
			frameWidth := int(binary.LittleEndian.Uint16(input[position+5:]))
			frameHeight := int(binary.LittleEndian.Uint16(input[position+7:]))
			if frameWidth == 0 || frameHeight == 0 || left+frameWidth > width || top+frameHeight > height {
				return false, false, errInvalid
			}
			frames++
			if maxFrames != 0 && frames > maxFrames || maxCanvasPixels != 0 && frames > maxCanvasPixels/canvasPixels {
				return false, true, nil
			}
			flags := input[position+9]
			position += 11 // Descriptor and LZW minimum code size.
			if flags&128 != 0 {
				position += 3 * (2 << (flags & 7))
			}
		default:
			return false, false, errInvalid
		}
		end, _, err := blocks(input, position, false)
		if err != nil {
			return false, false, err
		}
		position = end
	}
	return false, false, errInvalid
}

func isLoopExtension(label byte, payload []byte) bool {
	if label != 0xff || len(payload) < 17 || payload[0] != 11 || payload[12] != 3 || payload[13] != 1 || payload[16] != 0 {
		return false
	}
	name := string(payload[1:12])
	return name == "NETSCAPE2.0" || name == "ANIMEXTS1.0"
}
