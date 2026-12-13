package img

import (
	"image"
	"image/color"
	"testing"

	"github.com/altafino/govips/v2/vips"
)

func benchImage(b *testing.B) *image.NRGBA {
	b.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 640, 480))
	for y := 0; y < 480; y += 8 {
		for x := 0; x < 640; x += 8 {
			im.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 80, A: 255})
		}
	}
	return im
}

func jpegSource(b *testing.B) []byte {
	b.Helper()
	buf, err := FromImage(benchImage(b)).JPEG(90).Bytes()
	if err != nil {
		b.Fatal(err)
	}
	return buf
}

func BenchmarkThumbnailImg(b *testing.B) {
	src := jpegSource(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := FromBytes(src).Thumbnail(160, 120).JPEG(80).Bytes(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLargeJPEG(b *testing.B) {
	im := image.NewNRGBA(image.Rect(0, 0, 4000, 3000))
	for y := 0; y < 3000; y += 8 {
		for x := 0; x < 4000; x += 8 {
			im.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 80, A: 255})
		}
	}
	src, err := FromImage(im).JPEG(90).Bytes()
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := FromBytes(src).Thumbnail(160, 120).JPEG(80).Bytes(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkThumbnailVips(b *testing.B) {
	src := jpegSource(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ref, err := vips.LoadThumbnailFromBuffer(src, 160, 120, vips.InterestingNone, vips.SizeDown, nil)
		if err != nil {
			b.Fatal(err)
		}
		params := vips.NewJpegExportParams()
		params.Quality = 80
		if _, _, err := ref.ExportJpeg(params); err != nil {
			ref.Close()
			b.Fatal(err)
		}
		ref.Close()
	}
}
