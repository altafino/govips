package imghttp

import (
	"context"

	"github.com/altafino/govips/v2/img"
)

func (q Request) Resize(width, height int) Request  { q.pipe = q.pipe.Resize(width, height); return q }
func (q Request) ResizeWidth(width int) Request     { q.pipe = q.pipe.ResizeWidth(width); return q }
func (q Request) ResizeHeight(height int) Request   { q.pipe = q.pipe.ResizeHeight(height); return q }
func (q Request) Fit(width, height int) Request     { q.pipe = q.pipe.Fit(width, height); return q }
func (q Request) Contain(width, height int) Request { q.pipe = q.pipe.Contain(width, height); return q }
func (q Request) Cover(width, height int) Request   { q.pipe = q.pipe.Cover(width, height); return q }
func (q Request) Fill(width, height int) Request    { q.pipe = q.pipe.Fill(width, height); return q }
func (q Request) Stretch(width, height int) Request { q.pipe = q.pipe.Stretch(width, height); return q }
func (q Request) Thumbnail(width, height int) Request {
	q.pipe = q.pipe.Thumbnail(width, height)
	return q
}
func (q Request) Crop(left, top, width, height int) Request {
	q.pipe = q.pipe.Crop(left, top, width, height)
	return q
}
func (q Request) Extract(left, top, width, height int) Request {
	q.pipe = q.pipe.Extract(left, top, width, height)
	return q
}
func (q Request) SmartCrop() Request                       { q.pipe = q.pipe.SmartCrop(); return q }
func (q Request) Pad(pixels int) Request                   { q.pipe = q.pipe.Pad(pixels); return q }
func (q Request) Extend(width, height int) Request         { q.pipe = q.pipe.Extend(width, height); return q }
func (q Request) Trim(threshold float64) Request           { q.pipe = q.pipe.Trim(threshold); return q }
func (q Request) Scale(factor float64) Request             { q.pipe = q.pipe.Scale(factor); return q }
func (q Request) Zoom(x, y int) Request                    { q.pipe = q.pipe.Zoom(x, y); return q }
func (q Request) Rotate(degrees float64) Request           { q.pipe = q.pipe.Rotate(degrees); return q }
func (q Request) AutoOrient() Request                      { q.pipe = q.pipe.AutoOrient(); return q }
func (q Request) Flip() Request                            { q.pipe = q.pipe.Flip(); return q }
func (q Request) Flop() Request                            { q.pipe = q.pipe.Flop(); return q }
func (q Request) Mirror() Request                          { q.pipe = q.pipe.Mirror(); return q }
func (q Request) Transpose() Request                       { q.pipe = q.pipe.Transpose(); return q }
func (q Request) WithoutEnlargement() Request              { q.pipe = q.pipe.WithoutEnlargement(); return q }
func (q Request) WithoutReduction() Request                { q.pipe = q.pipe.WithoutReduction(); return q }
func (q Request) Gravity(g img.Gravity) Request            { q.pipe = q.pipe.Gravity(g); return q }
func (q Request) Focus(x, y float64) Request               { q.pipe = q.pipe.Focus(x, y); return q }
func (q Request) Kernel(k img.Kernel) Request              { q.pipe = q.pipe.Kernel(k); return q }
func (q Request) Background(c img.Color) Request           { q.pipe = q.pipe.Background(c); return q }
func (q Request) Brightness(v float64) Request             { q.pipe = q.pipe.Brightness(v); return q }
func (q Request) Contrast(v float64) Request               { q.pipe = q.pipe.Contrast(v); return q }
func (q Request) Saturation(v float64) Request             { q.pipe = q.pipe.Saturation(v); return q }
func (q Request) Hue(degrees float64) Request              { q.pipe = q.pipe.Hue(degrees); return q }
func (q Request) Gamma(v float64) Request                  { q.pipe = q.pipe.Gamma(v); return q }
func (q Request) Exposure(stops float64) Request           { q.pipe = q.pipe.Exposure(stops); return q }
func (q Request) Normalize() Request                       { q.pipe = q.pipe.Normalize(); return q }
func (q Request) Grayscale() Request                       { q.pipe = q.pipe.Grayscale(); return q }
func (q Request) Invert() Request                          { q.pipe = q.pipe.Invert(); return q }
func (q Request) Threshold(value float64) Request          { q.pipe = q.pipe.Threshold(value); return q }
func (q Request) Tint(c img.Color, amount float64) Request { q.pipe = q.pipe.Tint(c, amount); return q }
func (q Request) Blur(sigma float64) Request               { q.pipe = q.pipe.Blur(sigma); return q }
func (q Request) GaussianBlur(sigma float64) Request       { q.pipe = q.pipe.GaussianBlur(sigma); return q }
func (q Request) Sharpen(sigma float64) Request            { q.pipe = q.pipe.Sharpen(sigma); return q }
func (q Request) Median(size int) Request                  { q.pipe = q.pipe.Median(size); return q }
func (q Request) ReduceNoise(sigma float64) Request        { q.pipe = q.pipe.ReduceNoise(sigma); return q }
func (q Request) Pixelate(factor float64) Request          { q.pipe = q.pipe.Pixelate(factor); return q }
func (q Request) Edges() Request                           { q.pipe = q.pipe.Edges(); return q }
func (q Request) Convolve(kernel [][]float64) Request      { q.pipe = q.pipe.Convolve(kernel); return q }
func (q Request) Affine(matrix []float64) Request          { q.pipe = q.pipe.Affine(matrix); return q }
func (q Request) Perspective(width, height int, src [4]img.Point) Request {
	q.pipe = q.pipe.Perspective(width, height, src)
	return q
}
func (q Request) RemoveBackground(c img.Color, tolerance float64) Request {
	q.pipe = q.pipe.RemoveBackground(c, tolerance)
	return q
}
func (q Request) EnsureAlpha() Request           { q.pipe = q.pipe.EnsureAlpha(); return q }
func (q Request) ExtractAlpha() Request          { q.pipe = q.pipe.ExtractAlpha(); return q }
func (q Request) Flatten(c img.Color) Request    { q.pipe = q.pipe.Flatten(c); return q }
func (q Request) RGB() Request                   { q.pipe = q.pipe.RGB(); return q }
func (q Request) SRGB() Request                  { q.pipe = q.pipe.SRGB(); return q }
func (q Request) CMYK() Request                  { q.pipe = q.pipe.CMYK(); return q }
func (q Request) LAB() Request                   { q.pipe = q.pipe.LAB(); return q }
func (q Request) ConvertICC(path string) Request { q.pipe = q.pipe.ConvertICC(path); return q }
func (q Request) RemoveProfile() Request         { q.pipe = q.pipe.RemoveProfile(); return q }
func (q Request) KeepProfile() Request           { q.pipe = q.pipe.KeepProfile(); return q }
func (q Request) StripMetadata() Request         { q.pipe = q.pipe.StripMetadata(); return q }
func (q Request) StripGPS() Request              { q.pipe = q.pipe.StripGPS(); return q }
func (q Request) KeepMetadata() Request          { q.pipe = q.pipe.KeepMetadata(); return q }
func (q Request) KeepICC() Request               { q.pipe = q.pipe.KeepICC(); return q }
func (q Request) KeepEXIF() Request              { q.pipe = q.pipe.KeepEXIF(); return q }
func (q Request) AllFrames() Request             { q.pipe = q.pipe.AllFrames(); return q }
func (q Request) FirstFrame() Request            { q.pipe = q.pipe.FirstFrame(); return q }
func (q Request) Frame(index int) Request        { q.pipe = q.pipe.Frame(index); return q }
func (q Request) Page(index int) Request         { q.pipe = q.pipe.Page(index); return q }
func (q Request) FrameDelay(ms ...int) Request   { q.pipe = q.pipe.FrameDelay(ms...); return q }
func (q Request) LoopCount(n int) Request        { q.pipe = q.pipe.LoopCount(n); return q }
func (q Request) JPEG(quality int) Request       { q.pipe = q.pipe.JPEG(quality); return q }
func (q Request) PNG() Request                   { q.pipe = q.pipe.PNG(); return q }
func (q Request) WebP(quality int) Request       { q.pipe = q.pipe.WebP(quality); return q }
func (q Request) AVIF(quality int) Request       { q.pipe = q.pipe.AVIF(quality); return q }
func (q Request) GIF() Request                   { q.pipe = q.pipe.GIF(); return q }
func (q Request) TIFF() Request                  { q.pipe = q.pipe.TIFF(); return q }
func (q Request) HEIF(quality int) Request       { q.pipe = q.pipe.HEIF(quality); return q }
func (q Request) HEIC(quality int) Request       { q.pipe = q.pipe.HEIC(quality); return q }
func (q Request) JXL(quality int) Request        { q.pipe = q.pipe.JXL(quality); return q }
func (q Request) BMP() Request                   { q.pipe = q.pipe.BMP(); return q }
func (q Request) ICO() Request                   { q.pipe = q.pipe.ICO(); return q }
func (q Request) OriginalFormat() Request        { q.pipe = q.pipe.OriginalFormat(); return q }
func (q Request) UseFormat(f img.Format) Request { q.pipe = q.pipe.UseFormat(f); return q }
func (q Request) JPEGWithOptions(o img.JPEGOptions) Request {
	q.pipe = q.pipe.JPEGWithOptions(o)
	return q
}
func (q Request) PNGWithOptions(o img.PNGOptions) Request {
	q.pipe = q.pipe.PNGWithOptions(o)
	return q
}
func (q Request) WebPWithOptions(o img.WebPOptions) Request {
	q.pipe = q.pipe.WebPWithOptions(o)
	return q
}
func (q Request) AVIFWithOptions(o img.AVIFOptions) Request {
	q.pipe = q.pipe.AVIFWithOptions(o)
	return q
}
func (q Request) GIFWithOptions(o img.GIFOptions) Request {
	q.pipe = q.pipe.GIFWithOptions(o)
	return q
}
func (q Request) TIFFWithOptions(o img.TIFFOptions) Request {
	q.pipe = q.pipe.TIFFWithOptions(o)
	return q
}
func (q Request) HEIFWithOptions(o img.HEIFOptions) Request {
	q.pipe = q.pipe.HEIFWithOptions(o)
	return q
}
func (q Request) JXLWithOptions(o img.JXLOptions) Request {
	q.pipe = q.pipe.JXLWithOptions(o)
	return q
}
func (q Request) Optimize() Request                       { q.pipe = q.pipe.Optimize(); return q }
func (q Request) AutoFormat() Request                     { q.auto = true; q.pipe = q.pipe.AutoFormat(); return q }
func (q Request) MaxFileSize(n int) Request               { q.pipe = q.pipe.MaxFileSize(n); return q }
func (q Request) QualityRange(min, max int) Request       { q.pipe = q.pipe.QualityRange(min, max); return q }
func (q Request) AllowResize() Request                    { q.pipe = q.pipe.AllowResize(); return q }
func (q Request) Profile(p img.Pipeline) Request          { q.pipe = q.pipe.Profile(p); return q }
func (q Request) Watermark(mark img.Watermark) Request    { q.pipe = q.pipe.Watermark(mark); return q }
func (q Request) Variants(vs ...img.Branch) Request       { q.pipe = q.pipe.Variants(vs...); return q }
func (q Request) ParallelVariants(n int) Request          { q.pipe = q.pipe.ParallelVariants(n); return q }
func (q Request) FailFast() Request                       { q.pipe = q.pipe.FailFast(); return q }
func (q Request) WithContext(ctx context.Context) Request { q.pipe = q.pipe.WithContext(ctx); return q }
func (q Request) Limits(l img.Limits) Request             { q.pipe = q.pipe.Limits(l); return q }
func (q Request) WithObserver(o img.Observer) Request     { q.pipe = q.pipe.WithObserver(o); return q }
