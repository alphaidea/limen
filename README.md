# Limen

Go 图片压缩库。默认优先尝试无损 WebP，未能缩小时回退到原格式压缩。

```go
import "github.com/alphaidea/limen"

// format 为实际输出格式。
output, format, err := limen.Compress(input)
```

可按需追加选项，例如 `limen.Compress(input, limen.KeepFormat())`。

- `DetectFormat(input)` 返回 Limen 识别的原始格式，不解码像素。未识别时返回 `ErrUnsupportedFormat`。识别成功不代表文件完整。
- `BrowserImage()` 面向现代主流浏览器。对于受支持的 HEIC、HEIF、TIFF 和 JPEG XL，优先采用比原文件或 PNG 更小的无损 WebP，否则回退到经像素验证的 PNG。输出可能比输入大。无法生成浏览器图像或选项冲突时返回 `ErrBrowserImage`。
- `KeepFormat()` 仅按原格式压缩。`PreserveMetadata()` 默认保留原格式和元数据。与 `BrowserImage()` 一起用于支持转换的 HEIC／HEIF 时，以 PNG 保留主图的 Exif 和 XMP。
- `PreservePNGAndGIFMetadata()` 保留 PNG 和 GIF 的元数据。如果转 WebP 会丢失元数据，则保留原格式。无相应元数据的图片仍可转 WebP。
- `StrictPNGSamples()` 按原位深保留静态 PNG 和 APNG 的全部解码样本，包括全透明像素中的 RGB。与 PNG 有损选项同时使用时，优先保证样本一致。
- `WithOptimisationLimits(limen.OptimisationLimits{Pixels: 1_000_000, GIFFrames: 64, GIFCanvasPixels: 1_000_000})` 在解码像素前限制 JPEG、PNG、GIF 和 WebP 的优化工作量。GIF 总像素按画布面积乘帧数计算。超过限制时返回 `ErrOptimisationLimit`，由调用方决定保留原图或拒绝处理。
- `ExperimentalNearLosslessPNG()` 允许轻微色差。`Zopfli()` 为 PNG、APNG 增加一轮较慢的无损压缩。
- `StandaloneSVG()` 精简独立静态 SVG 的数值和颜色写法。
- `JPEGQualityCheck`、`PNGQualityCheck`、`WebPQualityCheck`、`AVIFQualityCheck`、`HEICQualityCheck`、`JPEGXLQualityCheck` 接受回调 `func(original, candidate []byte) bool`，返回 `true` 表示候选图像通过质量检查。
