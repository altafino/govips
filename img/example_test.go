package img_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"github.com/altafino/govips/v2/img"
)

func square(w, h int) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, color.NRGBA{R: 200, G: 30, B: 30, A: 255})
		}
	}
	return im
}

func Example_resize() {
	buf, err := img.FromImage(square(40, 20)).ResizeWidth(10).PNG().Bytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(buf) > 0)
	// Output:
	// true
}

func Example_convert() {
	buf, err := img.FromImage(square(16, 16)).WebP(80).Bytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(bytes.HasPrefix(buf, []byte("RIFF")))
	// Output:
	// true
}

func Example_optimize() {
	buf, stats, err := img.FromImage(square(32, 32)).Optimize().JPEG(75).BytesWithStats()
	if err != nil {
		panic(err)
	}
	fmt.Println(stats.OutputFormat == img.FormatJPEG && len(buf) > 0)
	// Output:
	// true
}

func Example_avatar() {
	buf, err := img.FromImage(square(80, 40)).Profile(img.Avatar).Bytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(buf) > 0)
	// Output:
	// true
}

func Example_product() {
	buf, err := img.FromImage(square(100, 80)).Profile(img.Ecommerce).Bytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(buf) > 0)
	// Output:
	// true
}

func Example_responsive() {
	results, err := img.FromImage(square(64, 32)).Variants(
		img.Variant("s").ResizeWidth(8).PNG(),
		img.Variant("l").ResizeWidth(16).PNG(),
	).Execute()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(results) == 2 && results[0].Err == nil && results[1].Err == nil)
	// Output:
	// true
}

func Example_social() {
	buf, err := img.FromImage(square(80, 40)).Profile(img.SocialMedia).Bytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(buf) > 0)
	// Output:
	// true
}

func Example_watermark() {
	buf, err := img.FromImage(square(48, 48)).
		Watermark(img.TextWatermark("ok").Position(img.BottomRight).Opacity(0.7).Margin(2)).
		PNG().Bytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(buf) > 0)
	// Output:
	// true
}

func Example_metadata() {
	info, err := img.FromImage(square(12, 8)).StripMetadata().Info()
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Width, info.Height)
	// Output:
	// 12 8
}

func Example_animation() {
	path := filepath.Join("..", "resources", "gif-animated.gif")
	info, err := img.FromFile(path).AllFrames().Info()
	if err != nil {
		panic(err)
	}
	fmt.Println(info.Pages > 1 || info.Frames > 1)
	// Output:
	// true
}

func Example_batch() {
	dir, err := os.MkdirTemp("", "img-example")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "a.png")
	raw, err := img.FromImage(square(8, 8)).PNG().Bytes()
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		panic(err)
	}
	results, err := img.Batch([]string{path}).
		Pipeline(img.NewPipeline().ResizeWidth(4).PNG()).
		Workers(1).
		Execute(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(len(results) == 1 && results[0].Err == nil)
	// Output:
	// true
}
