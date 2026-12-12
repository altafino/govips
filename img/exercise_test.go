package img

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/altafino/govips/v2/vips"
)

func TestExerciseSurface(t *testing.T) {
	src := solid(32, 24, color.NRGBA{R: 180, G: 60, B: 40, A: 255})
	alpha := solid(16, 16, color.NRGBA{R: 10, G: 20, B: 30, A: 128})
	border := solid(20, 20, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	for y := 4; y < 16; y++ {
		for x := 4; x < 16; x++ {
			border.SetNRGBA(x, y, color.NRGBA{R: 200, A: 255})
		}
	}
	steps := []struct {
		name string
		run  func() error
	}{
		{"crop", func() error { _, err := FromImage(src).Crop(1, 1, 8, 8).PNG().Bytes(); return err }},
		{"extract", func() error { _, err := FromImage(src).Extract(0, 0, 4, 4).PNG().Bytes(); return err }},
		{"smart", func() error { _, err := FromImage(src).Thumbnail(12, 12).SmartCrop().PNG().Bytes(); return err }},
		{"extend", func() error {
			_, err := FromImage(src).Extend(40, 30).Background(RGB(1, 2, 3)).PNG().Bytes()
			return err
		}},
		{"trim", func() error { _, err := FromImage(border).Trim(12).PNG().Bytes(); return err }},
		{"scale", func() error { _, err := FromImage(src).Scale(0.5).PNG().Bytes(); return err }},
		{"gravity", func() error {
			_, err := FromImage(src).Cover(10, 10).Gravity(BottomRight).Kernel(KernelNearest).PNG().Bytes()
			return err
		}},
		{"no-reduce", func() error {
			_, err := FromImage(src).ResizeWidth(8).WithoutReduction().PNG().Bytes()
			return err
		}},
		{"mirror", func() error { _, err := FromImage(src).Mirror().PNG().Bytes(); return err }},
		{"stretch", func() error { _, err := FromImage(src).Stretch(10, 8).PNG().Bytes(); return err }},
		{"orient", func() error { _, err := FromImage(src).AutoOrient().PNG().Bytes(); return err }},
		{"alpha", func() error { _, err := FromImage(alpha).ExtractAlpha().PNG().Bytes(); return err }},
		{"flatten", func() error { _, err := FromImage(alpha).Flatten(RGB(255, 255, 255)).PNG().Bytes(); return err }},
		{"spaces", func() error {
			_, err := FromImage(src).RGB().SRGB().LAB().PNG().Bytes()
			return err
		}},
		{"cmyk", func() error { _, err := FromImage(src).CMYK().PNG().Bytes(); return err }},
		{"profile-ops", func() error {
			_, err := FromImage(src).RemoveProfile().KeepProfile().StripGPS().KeepICC().KeepEXIF().PNG().Bytes()
			return err
		}},
		{"strip", func() error { _, err := FromImage(src).StripMetadata().KeepMetadata().JPEG(70).Bytes(); return err }},
		{"options", func() error {
			_, err := FromImage(src).JPEGWithOptions(JPEGOptions{Quality: 70, Progressive: true, OptimizeCoding: true, Subsample: true}).Bytes()
			return err
		}},
		{"png-opts", func() error {
			_, err := FromImage(src).PNGWithOptions(PNGOptions{Compression: 4, Interlace: true}).Bytes()
			return err
		}},
		{"webp-opts", func() error {
			_, err := FromImage(alpha).WebPWithOptions(WebPOptions{Quality: 70, Effort: 2}).Bytes()
			return err
		}},
		{"gif-opts", func() error { _, err := FromImage(src).GIFWithOptions(GIFOptions{Effort: 1}).Bytes(); return err }},
		{"tiff", func() error {
			if !CanWrite(FormatTIFF) {
				return nil
			}
			_, err := FromImage(src).TIFFWithOptions(TIFFOptions{Quality: 70, Compression: TIFFDeflate}).Bytes()
			return err
		}},
		{"original", func() error { _, err := FromBytes(pngBytes(t, src)).OriginalFormat().Bytes(); return err }},
		{"use-format", func() error { _, err := FromImage(src).AutoFormat().UseFormat(FormatPNG).Bytes(); return err }},
		{"optimize", func() error { _, err := FromImage(src).Optimize().AutoFormat().Bytes(); return err }},
		{"range", func() error {
			_, _, err := FromImage(src).QualityRange(60, 80).MaxFileSize(40_000).AllowResize().JPEG(80).BytesWithStats()
			return err
		}},
		{"grid", func() error {
			_, err := Grid(2, FromImage(src), FromImage(src), FromImage(alpha), FromImage(alpha)).PNG().Bytes()
			return err
		}},
		{"side", func() error { _, err := SideBySide(FromImage(src), FromImage(alpha)).PNG().Bytes(); return err }},
		{"vertical", func() error { _, err := StackVertical(FromImage(src), FromImage(src)).PNG().Bytes(); return err }},
	}
	for _, tc := range steps {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOptionalCodecs(t *testing.T) {
	src := solid(16, 16, color.NRGBA{R: 20, G: 40, B: 60, A: 255})
	try := []struct {
		name string
		f    Format
		run  func() error
	}{
		{"avif", FormatAVIF, func() error {
			_, err := FromImage(src).AVIFWithOptions(AVIFOptions{Quality: 50, Effort: 1}).Bytes()
			return err
		}},
		{"heif", FormatHEIF, func() error { _, err := FromImage(src).HEIF(50).Bytes(); return err }},
		{"heic", FormatHEIC, func() error { _, err := FromImage(src).HEIC(50).Bytes(); return err }},
		{"jxl", FormatJXL, func() error {
			_, err := FromImage(src).JXLWithOptions(JXLOptions{Quality: 50, Effort: 1}).Bytes()
			return err
		}},
		{"bmp", FormatBMP, func() error { _, err := FromImage(src).BMP().Bytes(); return err }},
	}
	for _, tc := range try {
		t.Run(tc.name, func(t *testing.T) {
			if !CanWrite(tc.f) {
				t.Skip()
			}
			if err := tc.run(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPipelineBindAndGIFFrames(t *testing.T) {
	raw := pngBytes(t, solid(10, 10, color.NRGBA{A: 255}))
	base := NewPipeline().ResizeWidth(5).PNG()
	cloned := base.Clone().Append(NewPipeline().StripMetadata())
	if _, err := cloned.FromBytes(raw).Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := base.FromReader(bytes.NewReader(raw)).Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := base.FromBase64("data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)).Bytes(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "a.png")
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := base.FromFile(path).Bytes(); err != nil {
		t.Fatal(err)
	}
	ref, err := vips.NewImageFromBuffer(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	out, err := base.FromVips(ref).Vips()
	if err != nil {
		t.Fatal(err)
	}
	out.Close()
	gif := filepath.Join("..", "resources", "gif-animated.gif")
	buf, err := FromFile(gif).FirstFrame().ResizeWidth(12).GIF().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FromBytes(buf).Frame(0).Page(0).FrameDelay(40).LoopCount(2).GIF().Bytes(); err != nil {
		t.Fatal(err)
	}
	plan, err := base.Explain()
	if err != nil || plan.String() == "" {
		t.Fatal(err)
	}
	if err := Init(nil); err != nil {
		t.Fatal(err)
	}
}

func TestImageWatermarkAndErrors(t *testing.T) {
	logo := filepath.Join(t.TempDir(), "logo.png")
	if err := os.WriteFile(logo, pngBytes(t, solid(8, 8, color.NRGBA{R: 255, A: 200})), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := FromImage(solid(24, 24, color.NRGBA{G: 80, A: 255})).
		Watermark(ImageWatermark(logo).Position(TopLeft).Opacity(0.5).Margin(1).Tile().Blend(BlendMultiply)).
		PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	_, err = FromImage(solid(8, 8, color.NRGBA{A: 255})).Focus(2, 0).PNG().Bytes()
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("focus: %v", err)
	}
	_, err = FromImage(solid(8, 8, color.NRGBA{A: 255})).Variants().Execute()
	if !errors.Is(err, ErrInvalidPipeline) {
		t.Fatalf("variants: %v", err)
	}
	var e *Error
	_, err = FromBytes(nil).Bytes()
	if !errors.As(err, &e) {
		t.Fatalf("as: %v", err)
	}
}

func TestBatchStreamAndVariantFile(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "ok.png")
	if err := os.WriteFile(good, pngBytes(t, solid(12, 8, color.NRGBA{A: 255})), 0o644); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing.png")
	var n int
	err := Batch([]string{good, missing}).Pipeline(NewPipeline().PNG()).Workers(2).BestEffort().Unordered().
		Progress(func(done, total int) { n = done }).
		MemoryLimit(1<<40).
		Stream(context.Background(), func(BatchResult) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("progress")
	}
	out := filepath.Join(dir, "v.png")
	results, err := FromImage(solid(20, 10, color.NRGBA{B: 255, A: 255})).
		ParallelVariants(2).
		Variants(Variant("a").ResizeWidth(8).PNG().ToFile(out)).
		Execute()
	if err != nil {
		t.Fatal(err)
	}
	if results[0].Err != nil {
		t.Fatal(results[0].Err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatal(err)
	}
	var sink bytes.Buffer
	_, err = FromImage(solid(10, 10, color.NRGBA{A: 255})).
		Variants(Variant("w").PNG().ToWriter(&sink)).Execute()
	if err != nil || sink.Len() == 0 {
		t.Fatalf("writer %v %d", err, sink.Len())
	}
}

func TestFailFastBatch(t *testing.T) {
	_, err := Batch([]string{filepath.Join(t.TempDir(), "nope.png")}).FailFast().Workers(1).Execute(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestMetadataStruct(t *testing.T) {
	meta, err := FromImage(solid(5, 4, color.NRGBA{A: 255})).Metadata()
	if err != nil {
		t.Fatal(err)
	}
	if meta.Width != 5 || meta.Height != 4 {
		t.Fatalf("%+v", meta)
	}
}
