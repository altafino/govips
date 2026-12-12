package img

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/altafino/govips/v2/vips"
)

func solid(w, h int, c color.NRGBA) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, c)
		}
	}
	return im
}

func pngBytes(t testing.TB, im image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func sizeOf(t *testing.T, data []byte) (int, int) {
	t.Helper()
	ref, err := vips.NewImageFromBuffer(data)
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	return ref.Width(), ref.Height()
}

func TestLazyConfigError(t *testing.T) {
	im := FromFile(" ").Resize(-1, 10).JPEG(0)
	if _, err := im.Bytes(); !errors.Is(err, ErrInvalidInput) && !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("got %v", err)
	}
}

func TestResizeModes(t *testing.T) {
	src := solid(100, 50, color.NRGBA{R: 200, G: 10, B: 10, A: 255})
	cases := []struct {
		name  string
		build func(Image) Image
		w, h  int
	}{
		{"width", func(im Image) Image { return im.ResizeWidth(20) }, 20, 10},
		{"height", func(im Image) Image { return im.ResizeHeight(10) }, 20, 10},
		{"fit", func(im Image) Image { return im.Fit(40, 10) }, 20, 10},
		{"cover", func(im Image) Image { return im.Cover(10, 10) }, 10, 10},
		{"contain", func(im Image) Image { return im.Contain(40, 10) }, 40, 10},
		{"fill", func(im Image) Image { return im.Fill(40, 10) }, 40, 10},
		{"thumb", func(im Image) Image { return im.Thumbnail(10, 10) }, 10, 5},
		{"no-up", func(im Image) Image { return im.Fit(1000, 1000).WithoutEnlargement() }, 100, 50},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf, err := tc.build(FromImage(src)).PNG().Bytes()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.HasPrefix(buf, []byte{0x89, 'P', 'N', 'G'}) {
				t.Fatalf("not png")
			}
			w, h := sizeOf(t, buf)
			if w != tc.w || h != tc.h {
				t.Fatalf("size %dx%d, want %dx%d", w, h, tc.w, tc.h)
			}
		})
	}
}

func TestJPEGAndWebPMagic(t *testing.T) {
	src := solid(32, 16, color.NRGBA{R: 1, G: 2, B: 3, A: 255})
	jpg, err := FromImage(src).JPEG(80).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(jpg, []byte{0xff, 0xd8}) {
		t.Fatal("jpeg magic")
	}
	web, err := FromImage(src).WebP(80).Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(web, []byte("RIFF")) {
		t.Fatal("webp magic")
	}
}

func TestFromBytesReaderBase64(t *testing.T) {
	raw := pngBytes(t, solid(8, 8, color.NRGBA{G: 255, A: 255}))
	if _, err := FromBytes(raw).ResizeWidth(4).PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := FromReader(bytes.NewReader(raw)).PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	enc := "data:image/png;base64," + base64.StdEncoding.EncodeToString(raw)
	if _, err := FromDataURL(enc).PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := FromBase64("@@@").Bytes(); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
}

func TestFromVipsDoesNotCloseCaller(t *testing.T) {
	ref, err := vips.NewImageFromGoImage(solid(12, 8, color.NRGBA{B: 255, A: 255}))
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	before := ref.Width()
	if _, err := FromVips(ref).ResizeWidth(6).PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	if ref.Width() != before {
		t.Fatalf("caller image changed: %d", ref.Width())
	}
}

func TestPipelineReuseConcurrent(t *testing.T) {
	p := NewPipeline().ResizeWidth(16).PNG()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := p.FromImage(solid(40, 20, color.NRGBA{R: 9, A: 255})).Bytes()
			errCh <- err
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestExplainDoesNotDecode(t *testing.T) {
	plan, err := FromFile(filepath.Join("..", "resources", "jpg-24bit.jpg")).Fit(80, 80).JPEG(70).Explain()
	if err != nil {
		t.Fatal(err)
	}
	if plan.Encoder != "jpeg" {
		t.Fatalf("encoder %s", plan.Encoder)
	}
	if len(plan.Order) == 0 {
		t.Fatal("empty plan")
	}
}

func TestMetadataJPEG(t *testing.T) {
	info, err := FromFile(filepath.Join("..", "resources", "jpg-24bit.jpg")).Info()
	if err != nil {
		t.Fatal(err)
	}
	if info.Width < 1 || info.Height < 1 {
		t.Fatalf("%+v", info)
	}
	if info.Format != FormatJPEG {
		t.Fatalf("format %s", info.Format)
	}
}

func TestAnimatedGIFKeepsFrames(t *testing.T) {
	info, err := FromFile(filepath.Join("..", "resources", "gif-animated.gif")).AllFrames().Info()
	if err != nil {
		t.Fatal(err)
	}
	if info.Frames < 2 && info.Pages < 2 {
		t.Fatalf("frames %d pages %d", info.Frames, info.Pages)
	}
	buf, err := FromFile(filepath.Join("..", "resources", "gif-animated.gif")).AllFrames().ResizeWidth(20).GIF().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	out, err := FromBytes(buf).Info()
	if err != nil {
		t.Fatal(err)
	}
	if out.Frames < 2 && out.Pages < 2 {
		t.Fatalf("animation collapsed: %+v", out.Metadata)
	}
}

func TestAdjustmentsAndFilters(t *testing.T) {
	src := solid(24, 24, color.NRGBA{R: 180, G: 40, B: 40, A: 255})
	ops := []struct {
		name string
		fn   func(Image) Image
	}{
		{"bright", func(im Image) Image { return im.Brightness(1.1) }},
		{"contrast", func(im Image) Image { return im.Contrast(1.05) }},
		{"sat", func(im Image) Image { return im.Saturation(0.5) }},
		{"hue", func(im Image) Image { return im.Hue(10) }},
		{"gamma", func(im Image) Image { return im.Gamma(1.2) }},
		{"exposure", func(im Image) Image { return im.Exposure(0.2) }},
		{"norm", func(im Image) Image { return im.Normalize() }},
		{"gray", func(im Image) Image { return im.Grayscale() }},
		{"invert", func(im Image) Image { return im.Invert() }},
		{"threshold", func(im Image) Image { return im.Threshold(100) }},
		{"tint", func(im Image) Image { return im.Tint(RGB(0, 0, 255), 0.2) }},
		{"blur", func(im Image) Image { return im.Blur(0.6) }},
		{"sharpen", func(im Image) Image { return im.Sharpen(0.5) }},
		{"median", func(im Image) Image { return im.Median(3) }},
		{"noise", func(im Image) Image { return im.ReduceNoise(1) }},
		{"pixel", func(im Image) Image { return im.Pixelate(2) }},
		{"edges", func(im Image) Image { return im.Edges() }},
		{"conv", func(im Image) Image { return im.Convolve([][]float64{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}}) }},
		{"rotate", func(im Image) Image { return im.Rotate(90) }},
		{"flip", func(im Image) Image { return im.Flip().Flop().Transpose() }},
		{"zoom", func(im Image) Image { return im.Zoom(2, 2) }},
		{"pad", func(im Image) Image { return im.Pad(2).Background(RGB(0, 255, 0)) }},
		{"affine", func(im Image) Image { return im.Affine([]float64{1, 0, 0, 1}) }},
		{"srgb", func(im Image) Image { return im.SRGB() }},
		{"alpha", func(im Image) Image { return im.EnsureAlpha() }},
	}
	for _, tc := range ops {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.fn(FromImage(src)).PNG().Bytes(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRemoveBackground(t *testing.T) {
	im := solid(4, 4, color.NRGBA{R: 255, A: 255})
	im.SetNRGBA(0, 0, color.NRGBA{G: 255, A: 255})
	buf, err := FromImage(im).RemoveBackground(RGB(255, 0, 0), 10).PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	out, err := FromBytes(buf).Image()
	if err != nil {
		t.Fatal(err)
	}
	c := color.NRGBAModel.Convert(out.At(1, 1)).(color.NRGBA)
	if c.A != 0 {
		t.Fatalf("red pixel alpha %d", c.A)
	}
}

func TestWatermarkAndStack(t *testing.T) {
	a := FromImage(solid(20, 10, color.NRGBA{R: 255, A: 255}))
	b := FromImage(solid(20, 10, color.NRGBA{B: 255, A: 255}))
	buf, err := StackHorizontal(a, b).PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	w, h := sizeOf(t, buf)
	if w < 40 || h < 10 {
		t.Fatalf("stack %dx%d", w, h)
	}
	marked, err := FromImage(solid(40, 40, color.NRGBA{R: 20, G: 20, B: 20, A: 255})).
		Watermark(TextWatermark("ok").Position(BottomRight).Opacity(0.8).Margin(2)).
		PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if len(marked) == 0 {
		t.Fatal("empty watermark")
	}
	canvas, err := Canvas(16, 16, RGB(1, 2, 3)).PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	cw, ch := sizeOf(t, canvas)
	if cw != 16 || ch != 16 {
		t.Fatalf("canvas %dx%d", cw, ch)
	}
}

func TestVariantsAndProfile(t *testing.T) {
	src := solid(80, 40, color.NRGBA{R: 90, G: 90, B: 90, A: 255})
	results, err := FromImage(src).Variants(
		Variant("small").ResizeWidth(10).PNG(),
		Variant("wide").ResizeWidth(20).PNG(),
	).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Err != nil || results[1].Err != nil {
		t.Fatalf("%+v", results)
	}
	if results[0].Name != "small" || len(results[0].Bytes) == 0 {
		t.Fatalf("small result")
	}
	buf, stats, err := FromImage(src).Profile(Avatar).BytesWithStats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.OutputFormat != FormatWebP || len(buf) == 0 {
		t.Fatalf("profile stats %+v", stats)
	}
}

func TestLimitsAndCancel(t *testing.T) {
	raw := pngBytes(t, solid(8, 8, color.NRGBA{A: 255}))
	_, err := FromBytes(raw).Limits(Limits{MaxInputBytes: 4}).PNG().Bytes()
	if !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("got %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = FromImage(solid(8, 8, color.NRGBA{A: 255})).WithContext(ctx).PNG().Bytes()
	if !errors.Is(err, ErrResourceLimit) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestMaxFileSize(t *testing.T) {
	src := solid(64, 64, color.NRGBA{R: 12, G: 80, B: 200, A: 255})
	buf, stats, err := FromImage(src).MaxFileSize(50_000).JPEG(90).BytesWithStats()
	if err != nil {
		t.Fatal(err)
	}
	if len(buf) > 50_000 || stats.Attempts < 1 {
		t.Fatalf("len %d attempts %d", len(buf), stats.Attempts)
	}
	_, _, err = FromImage(src).MaxFileSize(20).JPEG(90).BytesWithStats()
	if !errors.Is(err, ErrTargetSizeUnreachable) {
		t.Fatalf("got %v", err)
	}
}

func TestBatch(t *testing.T) {
	dir := t.TempDir()
	files := make([]string, 3)
	for i := range files {
		files[i] = filepath.Join(dir, "f.png")
		if i > 0 {
			files[i] = filepath.Join(dir, string(rune('a'+i))+".png")
		}
		raw := pngBytes(t, solid(12, 12, color.NRGBA{R: uint8(i * 40), A: 255}))
		if err := os.WriteFile(files[i], raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	results, err := Batch(files).Pipeline(NewPipeline().ResizeWidth(6).PNG()).Workers(2).Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("%d results", len(results))
	}
	for _, res := range results {
		if res.Err != nil {
			t.Fatal(res.Err)
		}
	}
}

func TestCapabilities(t *testing.T) {
	if !CanRead(FormatJPEG) || !CanWrite(FormatJPEG) {
		t.Fatal("jpeg should be available")
	}
	if CanWrite(FormatPDF) {
		t.Fatal("pdf is read-only")
	}
	if len(SupportedFormats()) == 0 || Capabilities().LibvipsVersion == "" {
		t.Fatal("capabilities")
	}
}

func TestSaveAndWriteTo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.png")
	if err := FromImage(solid(6, 6, color.NRGBA{A: 255})).PNG().Save(path); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	n, err := FromImage(solid(6, 6, color.NRGBA{A: 255})).JPEG(70).WriteTo(&buf)
	if err != nil || n != int64(buf.Len()) || n < 10 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

func TestFocusCover(t *testing.T) {
	buf, err := FromImage(solid(30, 10, color.NRGBA{R: 255, A: 255})).Cover(10, 10).Focus(0, 0.5).PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	w, h := sizeOf(t, buf)
	if w != 10 || h != 10 {
		t.Fatalf("%dx%d", w, h)
	}
}

func TestPerspective(t *testing.T) {
	_, err := FromImage(solid(8, 8, color.NRGBA{G: 128, A: 255})).Perspective(8, 8, [4]Point{{0, 0}, {8, 0}, {8, 8}, {0, 8}}).PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
}

func TestObserver(t *testing.T) {
	var n int
	_, err := FromImage(solid(8, 8, color.NRGBA{A: 255})).WithObserver(countObs{&n}).PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Fatal("no events")
	}
}

type countObs struct{ n *int }

func (c countObs) OnEvent(Event) { *c.n++ }

func TestStability(t *testing.T) {
	before := vips.OpenImageRefs()
	n := 25
	if testing.Short() {
		n = 5
	}
	for i := 0; i < n; i++ {
		if _, err := FromImage(solid(18, 12, color.NRGBA{B: 20, A: 255})).Fit(8, 8).PNG().Bytes(); err != nil {
			t.Fatal(err)
		}
	}
	if vips.OpenImageRefs() != before {
		t.Fatalf("leaked refs: before %d after %d", before, vips.OpenImageRefs())
	}
}

func FuzzFromBytes(f *testing.F) {
	f.Add(pngBytes(f, solid(2, 2, color.NRGBA{A: 255})))
	f.Add([]byte("not-an-image"))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = FromBytes(data).Limits(Limits{MaxInputBytes: 1 << 20, MaxPixels: 2_000_000}).Resize(8, 8).PNG().Bytes()
	})
}
