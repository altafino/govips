package img

import (
	"bytes"
	"context"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/altafino/govips/v2/vips"
)

type boomReader struct{}

func (boomReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestInternalEncodeAndLoad(t *testing.T) {
	src := solid(20, 16, color.NRGBA{R: 40, G: 80, B: 120, A: 255})
	ref, err := vips.NewImageFromGoImage(src)
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	st := state{quality: 60, optimize: true, lossless: true, effort: 2, bitdepth: 8, distance: 1}
	for _, f := range []Format{FormatJPEG, FormatPNG, FormatWebP, FormatGIF, FormatTIFF, FormatAVIF, FormatHEIF, FormatJXL, FormatJP2K, FormatBMP, FormatICO, FormatPDF} {
		if f != FormatPDF && !CanWrite(f) {
			continue
		}
		_, _ = exportAt(ref, st, f, 60, 0)
		var buf bytes.Buffer
		_ = encodeToWriter(ref, state{format: f, formatSet: true, quality: 60}, &buf)
	}
	jpg := filepath.Join("..", "resources", "jpg-24bit.jpg")
	if _, err := FromFile(jpg).AutoOrient().Fit(40, 40).JPEG(70).Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := FromReader(boomReader{}).PNG().Bytes(); err == nil {
		t.Fatal("expected reader error")
	}
	if _, err := FromImage(src).Limits(Limits{MaxPixels: 10}).PNG().Bytes(); err == nil {
		t.Fatal("pixels")
	}
	if _, err := FromImage(src).Limits(Limits{MaxFramePixels: 10}).PNG().Bytes(); err == nil {
		t.Fatal("frame pixels")
	}
	raw := pngBytes(t, src)
	if _, err := readLimited(bytes.NewReader(raw), int64(len(raw))); err != nil {
		t.Fatal(err)
	}
	if _, err := readLimited(boomReader{}, 100); err == nil {
		t.Fatal("read")
	}
	if _, _, err := loadStack(context.Background(), source{}, DefaultLimits(), &Stats{}); err == nil {
		t.Fatal("empty stack")
	}
	if _, _, err := loadCanvas(source{canvasW: 1, canvasH: 1, canvas: RGBA(1, 2, 3, 0)}, DefaultLimits(), &Stats{}); err != nil {
		t.Fatal(err)
	}
	appended := NewPipeline().ResizeWidth(8).Append(NewPipeline().Optimize().MaxFileSize(100000).QualityRange(40, 70).AllowResize().Limits(ServerLimits()).WebP(60))
	if _, err := appended.FromImage(src).Bytes(); err != nil {
		t.Fatal(err)
	}
	_, err = FromImage(src).Rotate(180).Rotate(270).Rotate(-90).Rotate(20).Flip().Flop().PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	_, err = FromImage(src).Fill(8, 8).WithoutEnlargement().Cover(4, 4).SmartCrop().PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	_, err = FromImage(solid(8, 8, color.NRGBA{A: 255})).Cover(40, 40).WithoutEnlargement().PNG().Bytes()
	if err != nil {
		t.Fatal(err)
	}
	_, err = FromImage(src).Perspective(6, 6, [4]Point{{0, 0}, {0, 0}, {0, 0}, {0, 0}}).PNG().Bytes()
	if err == nil {
		t.Fatal("degenerate perspective")
	}
	results, err := FromImage(src).FailFast().ParallelVariants(2).Variants(
		Variant("ok").PNG(),
		Variant("bad").ConvertICC("/no/such.icc").PNG(),
	).Execute()
	if err == nil {
		t.Fatal("expected variant failure")
	}
	if len(results) != 2 {
		t.Fatalf("%d results", len(results))
	}
	var sink bytes.Buffer
	if _, err := FromImage(src).PNG().WriteTo(&sink); err != nil || sink.Len() == 0 {
		t.Fatal(err)
	}
	if _, err := FromImage(src).GIF().WriteTo(&bytes.Buffer{}); err != nil && !CanWrite(FormatGIF) {
		t.Fatal(err)
	}
	_ = os.DevNull
	if _, _, _, err := resizeForSize(ref, state{maxSize: 1, quality: 40}, FormatPNG, 40, 0); err == nil {
		t.Fatal("resize for size")
	}
	alpha, err := vips.NewImageFromGoImage(solid(8, 8, color.NRGBA{R: 1, A: 10}))
	if err != nil {
		t.Fatal(err)
	}
	defer alpha.Close()
	_ = chooseFormat(ref)
	_ = chooseFormat(alpha)
	_ = readOnly(FormatPDF)
	_ = readOnly(FormatJPEG)
	cp, err := ref.Copy()
	if err != nil {
		t.Fatal(err)
	}
	closeRefs([]*vips.ImageRef{nil, cp})
	if FromImage(src).EffectiveLimits().MaxWidth == 0 {
		t.Fatal("limits")
	}
	if !FromImage(src).AutoFormat().Negotiated() {
		t.Fatal("negotiated")
	}
	if _, err := FromImage(src).StripMetadata().KeepICC().KeepEXIF().PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := FromImage(src).SmartCrop().PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := FromImage(src).PNG().Variants(Variant("a").ResizeWidth(4), Variant("b").ResizeWidth(6)).Execute(); err != nil {
		t.Fatal(err)
	}
	if capWorkers(100) < 1 {
		t.Fatal(capWorkers(100))
	}
	if variantSummary(nil) == nil {
		t.Fatal("summary")
	}
}
