package img

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"math"
	"testing"
)

func TestEnumStrings(t *testing.T) {
	for _, f := range allFormats {
		if f.String() == "" || f.MIME() == "" || f.vipsType() == 0 && f != FormatOriginal {
			t.Fatalf("%v", f)
		}
	}
	if Format(99).String() != "unknown" || Format(99).MIME() == "" {
		t.Fatal("unknown format")
	}
	for _, g := range []Gravity{Center, Top, Bottom, Left, Right, TopLeft, TopRight, BottomLeft, BottomRight} {
		if g.String() == "" {
			t.Fatal(g)
		}
		_, _ = g.focus()
		_ = g.vips()
	}
	for _, k := range []Kernel{KernelLanczos3, KernelLanczos2, KernelNearest, KernelLinear, KernelCubic, KernelMitchell} {
		_ = k.vips()
	}
	for _, b := range []Blend{BlendOver, BlendDestOver, BlendAdd, BlendMultiply, BlendScreen, BlendOverlay, BlendDarken, BlendLighten, Blend(99)} {
		_ = b.vips()
	}
	_ = (Kernel(99)).vips()
	_ = (Gravity(99)).String()
}

func TestRejectedInputs(t *testing.T) {
	src := FromImage(solid(8, 8, color.NRGBA{A: 255}))
	rejects := []Image{
		src.Resize(-1, 1),
		src.Fit(0, 1),
		src.Crop(-1, 0, 1, 1),
		src.Pad(-1),
		src.Extend(0, 1),
		src.Trim(-1),
		src.Scale(0),
		src.Zoom(0, 1),
		src.Rotate(math.NaN()),
		src.Brightness(0),
		src.Contrast(0),
		src.Saturation(-1),
		src.Hue(999),
		src.Gamma(0),
		src.Exposure(9),
		src.Threshold(math.NaN()),
		src.Tint(RGB(0, 0, 0), 0),
		src.Blur(0),
		src.Sharpen(0),
		src.Median(2),
		src.ReduceNoise(0),
		src.Pixelate(1),
		src.Convolve(nil),
		src.Affine([]float64{1}),
		src.Perspective(0, 1, [4]Point{}),
		src.RemoveBackground(RGB(0, 0, 0), -1),
		src.ConvertICC(""),
		src.Frame(-1),
		src.FrameDelay(),
		src.FrameDelay(-1),
		src.LoopCount(-1),
		src.JPEG(0),
		src.PNGWithOptions(PNGOptions{Compression: 12}),
		src.WebPWithOptions(WebPOptions{Effort: 9}),
		src.AVIFWithOptions(AVIFOptions{Effort: 12}),
		src.MaxFileSize(0),
		src.QualityRange(0, 10),
		src.Variants(Variant("")),
		src.Variants(Variant("a"), Variant("a")),
		src.ParallelVariants(0),
	}
	for i, im := range rejects {
		if _, err := im.Bytes(); err == nil {
			t.Fatalf("case %d accepted invalid input", i)
		}
	}
	if _, err := FromReader(nil).Bytes(); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	if _, err := FromImage(nil).Bytes(); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	if _, err := FromFile("").Bytes(); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	if _, err := FromDataURL("http://nope").Bytes(); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	if err := src.Save(""); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	if _, err := src.WriteTo(nil); !errors.Is(err, ErrInvalidInput) {
		t.Fatal(err)
	}
	if _, err := src.Variants(Variant("only").PNG()).Bytes(); !errors.Is(err, ErrInvalidPipeline) {
		t.Fatal(err)
	}
	if err := NewPipeline().JPEG(101).Validate(); err == nil {
		t.Fatal("expected validate error")
	}
	if _, err := Batch(nil).Workers(0).Execute(context.Background()); err == nil {
		t.Fatal("workers")
	}
	if err := Batch(nil).Stream(context.Background(), nil); err == nil {
		t.Fatal("nil stream")
	}
	if _, err := Batch(nil).Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestMoreEncodesAndLoadEdges(t *testing.T) {
	src := solid(12, 12, color.NRGBA{R: 30, G: 60, B: 90, A: 255})
	if _, err := FromImage(src).WebPWithOptions(WebPOptions{Lossless: true, Effort: 1}).Bytes(); err != nil {
		t.Fatal(err)
	}
	if CanWrite(FormatJP2K) {
		if _, err := FromImage(src).UseFormat(FormatJP2K).Bytes(); err != nil {
			t.Fatal(err)
		}
	}
	if CanWrite(FormatICO) {
		_, _ = FromImage(src).ICO().Bytes()
	}
	_, err := FromImage(src).Limits(Limits{MaxOutputBytes: 1}).PNG().Bytes()
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("output limit: %v", err)
	}
	_, err = FromImage(src).Limits(Limits{AllowedOutputs: []Format{FormatJPEG}}).PNG().Bytes()
	if !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("allow: %v", err)
	}
	_, err = FromBytes([]byte("not-an-image-xx")).PNG().Bytes()
	if !errors.Is(err, ErrUnsupportedFormat) && !errors.Is(err, ErrDecodeFailed) {
		t.Fatalf("bad bytes: %v", err)
	}
	_, err = FromFile("/no/such/image.png").PNG().Bytes()
	if err == nil {
		t.Fatal("missing file")
	}
	_, err = Canvas(0, 1, RGB(0, 0, 0)).PNG().Bytes()
	if err == nil {
		t.Fatal("canvas")
	}
	_, err = FromImage(src).Limits(Limits{MaxWidth: 2}).PNG().Bytes()
	if !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("width: %v", err)
	}
	raw := pngBytes(t, src)
	if _, err := FromReader(bytes.NewReader(raw)).PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	var e *Error
	if _, err := FromBytes(nil).Bytes(); !errors.As(err, &e) || e.Error() == "" {
		t.Fatal(err)
	}
	if (&Error{}).Error() == "" || (&Error{Op: "x"}).Error() == "" {
		t.Fatal("error text")
	}
	if (&Error{Op: "x", Err: ErrInvalidInput}).Unwrap() == nil {
		t.Fatal("unwrap")
	}
	mark := TextWatermark("").Font("").Opacity(2).Margin(-1).Relative(2, 0).Color(RGB(1, 2, 3)).At(1, 1)
	if _, err := FromImage(src).Watermark(mark).PNG().Bytes(); err == nil {
		t.Fatal("bad watermark")
	}
	if _, err := FromImage(src).Watermark(TextWatermark("hi").Font("sans 12").Relative(0.2, 0.2).At(1, 1)).PNG().Bytes(); err != nil {
		t.Fatal(err)
	}
	if _, err := FromImage(src).ConvertICC("/no/such.icc").PNG().Bytes(); err == nil {
		t.Fatal("icc")
	}
	plan, err := FromImage(src).Crop(0, 0, 2, 2).SmartCrop().Pad(1).Extend(20, 20).Trim(1).Scale(1).Zoom(1, 1).
		Rotate(0).Flip().AutoOrient().Median(3).Convolve([][]float64{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}}).
		Perspective(4, 4, [4]Point{{0, 0}, {4, 0}, {4, 4}, {0, 4}}).Explain()
	if err != nil || len(plan.Operations) == 0 {
		t.Fatal(err)
	}
}

func TestOrderedBatchStream(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/a.png"
	if err := writePNG(path, solid(8, 8, color.NRGBA{A: 255})); err != nil {
		t.Fatal(err)
	}
	var got int
	err := Batch([]string{path}).Pipeline(NewPipeline().PNG()).Stream(context.Background(), func(res BatchResult) error {
		if res.Err != nil {
			return res.Err
		}
		got++
		return nil
	})
	if err != nil || got != 1 {
		t.Fatalf("got %d err %v", got, err)
	}
}

func writePNG(path string, im image.Image) error {
	return FromImage(im).PNG().Save(path)
}
