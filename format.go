package limen

import (
	"errors"

	"github.com/alphaidea/limen/internal/avifcodec"
	"github.com/alphaidea/limen/internal/heiccodec"
	"github.com/alphaidea/limen/internal/icocodec"
	"github.com/alphaidea/limen/internal/jxlcodec"
	"github.com/alphaidea/limen/internal/pngcodec"
	"github.com/alphaidea/limen/internal/svgcodec"
	"github.com/alphaidea/limen/internal/tiffcodec"
)

// ErrUnsupportedFormat indicates that Limen did not recognise the input format.
var ErrUnsupportedFormat = errors.New("limen: unsupported image format")

// DetectFormat identifies a supported image format from its signature or container.
// It does not decode pixels or validate that the complete file can be decoded.
func DetectFormat(input []byte) (Format, error) {
	switch {
	case len(input) >= 2 && string(input[:2]) == "BM":
		return BMP, nil
	case icocodec.IsICO(input):
		return ICO, nil
	case tiffcodec.IsTIFF(input):
		return TIFF, nil
	case len(input) >= 6 && (string(input[:6]) == "GIF87a" || string(input[:6]) == "GIF89a"):
		return GIF, nil
	case svgcodec.IsSVG(input):
		return SVG, nil
	case heiccodec.IsHEIC(input):
		return HEIC, nil
	case avifcodec.IsAVIF(input):
		return AVIF, nil
	case jxlcodec.IsJPEGXL(input):
		return JPEGXL, nil
	case heiccodec.IsHEIF(input):
		return HEIF, nil
	case len(input) >= 12 && string(input[:4]) == "RIFF" && string(input[8:12]) == "WEBP":
		return WebP, nil
	case len(input) >= 2 && input[0] == 0xff && input[1] == 0xd8:
		return JPEG, nil
	case pngcodec.IsPNG(input):
		return PNG, nil
	default:
		return "", ErrUnsupportedFormat
	}
}
