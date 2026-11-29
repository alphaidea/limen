package limen

import (
	"bytes"
	"errors"
	"fmt"
	"image"

	"github.com/alphaidea/limen/internal/gifcodec"
)

// ErrOptimisationLimit means the input exceeds a caller-supplied optimisation limit.
var ErrOptimisationLimit = errors.New("limen: optimisation limit exceeded")

// OptimisationLimits restricts optional optimisation of JPEG, PNG, GIF and WebP
// before decoding pixels. Zero leaves that limit at the codec's default.
// GIFCanvasPixels counts the full logical canvas once for each frame.
// These limits do not apply to HEIC or other BrowserImage conversions.
type OptimisationLimits struct {
	Pixels          uint64
	GIFFrames       uint64
	GIFCanvasPixels uint64
}

// WithOptimisationLimits sets limits for Compress. Images over a limit return
// ErrOptimisationLimit, allowing callers to keep the input or reject it.
func WithOptimisationLimits(limits OptimisationLimits) Option {
	return func(settings *options) { settings.optimisationLimits = limits }
}

func (settings options) checkPixelLimit(input []byte) error {
	limit := settings.optimisationLimits.Pixels
	if limit == 0 {
		return nil
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(input))
	if err != nil {
		return err
	}
	if config.Width <= 0 || config.Height <= 0 {
		return errors.New("limen: invalid image dimensions")
	}
	if uint64(config.Width) > limit/uint64(config.Height) {
		return fmt.Errorf("%w: image pixels", ErrOptimisationLimit)
	}
	return nil
}

func (settings options) inspectGIF(input []byte) (bool, error) {
	if err := settings.checkPixelLimit(input); err != nil {
		return false, err
	}
	limits := settings.optimisationLimits
	if limits.GIFFrames == 0 && limits.GIFCanvasPixels == 0 && !settings.preservePNGAndGIFMetadata {
		return false, nil
	}
	metadata, exceeded, err := gifcodec.Inspect(input, limits.GIFFrames, limits.GIFCanvasPixels)
	if exceeded {
		return false, fmt.Errorf("%w: GIF frames or canvas pixels", ErrOptimisationLimit)
	}
	return metadata, err
}
