package img

import "github.com/altafino/govips/v2/vips"

// Format is an image container. Read and write support depend on the
// libvips build and are reported by CanRead and CanWrite.
type Format int

const (
	// FormatOriginal keeps the container detected from the input.
	FormatOriginal Format = iota
	// FormatJPEG is a lossy JPEG.
	FormatJPEG
	// FormatPNG is a PNG.
	FormatPNG
	// FormatWebP is a WebP, still or animated when the coder allows it.
	FormatWebP
	// FormatAVIF is an AVIF image written through the HEIF saver.
	FormatAVIF
	// FormatGIF is a GIF, including animation when every frame was loaded.
	FormatGIF
	// FormatTIFF is a TIFF.
	FormatTIFF
	// FormatHEIF is a HEIF image.
	FormatHEIF
	// FormatHEIC is a HEIC image. It uses the same saver as FormatHEIF.
	FormatHEIC
	// FormatJXL is a JPEG XL image.
	FormatJXL
	// FormatBMP is a BMP. Reading and writing need the magick loader.
	FormatBMP
	// FormatICO is an ICO. Reading and writing need the magick loader.
	FormatICO
	// FormatPDF is a read-only PDF.
	FormatPDF
	// FormatSVG is a read-only SVG.
	FormatSVG
	// FormatJP2K is a JPEG 2000 image.
	FormatJP2K
)

// String returns the short format name.
func (f Format) String() string {
	if name, ok := formatNames[f]; ok {
		return name
	}
	return "unknown"
}

// MIME returns the content type for the format.
func (f Format) MIME() string {
	if mime, ok := formatMIME[f]; ok {
		return mime
	}
	return "application/octet-stream"
}

var formatNames = map[Format]string{
	FormatOriginal: "original",
	FormatJPEG:     "jpeg",
	FormatPNG:      "png",
	FormatWebP:     "webp",
	FormatAVIF:     "avif",
	FormatGIF:      "gif",
	FormatTIFF:     "tiff",
	FormatHEIF:     "heif",
	FormatHEIC:     "heic",
	FormatJXL:      "jxl",
	FormatBMP:      "bmp",
	FormatICO:      "ico",
	FormatPDF:      "pdf",
	FormatSVG:      "svg",
	FormatJP2K:     "jp2k",
}

var formatMIME = map[Format]string{
	FormatJPEG: "image/jpeg",
	FormatPNG:  "image/png",
	FormatWebP: "image/webp",
	FormatAVIF: "image/avif",
	FormatGIF:  "image/gif",
	FormatTIFF: "image/tiff",
	FormatHEIF: "image/heif",
	FormatHEIC: "image/heic",
	FormatJXL:  "image/jxl",
	FormatBMP:  "image/bmp",
	FormatICO:  "image/x-icon",
	FormatPDF:  "application/pdf",
	FormatSVG:  "image/svg+xml",
	FormatJP2K: "image/jp2",
}

func (f Format) vipsType() vips.ImageType {
	switch f {
	case FormatJPEG:
		return vips.ImageTypeJPEG
	case FormatPNG:
		return vips.ImageTypePNG
	case FormatWebP:
		return vips.ImageTypeWEBP
	case FormatAVIF:
		return vips.ImageTypeAVIF
	case FormatGIF:
		return vips.ImageTypeGIF
	case FormatTIFF:
		return vips.ImageTypeTIFF
	case FormatHEIF, FormatHEIC:
		return vips.ImageTypeHEIF
	case FormatJXL:
		return vips.ImageTypeJXL
	case FormatBMP:
		return vips.ImageTypeBMP
	case FormatICO:
		return vips.ImageTypeMagick
	case FormatPDF:
		return vips.ImageTypePDF
	case FormatSVG:
		return vips.ImageTypeSVG
	case FormatJP2K:
		return vips.ImageTypeJP2K
	default:
		return vips.ImageTypeUnknown
	}
}

func formatFromVips(t vips.ImageType) Format {
	switch t {
	case vips.ImageTypeJPEG:
		return FormatJPEG
	case vips.ImageTypePNG:
		return FormatPNG
	case vips.ImageTypeWEBP:
		return FormatWebP
	case vips.ImageTypeAVIF:
		return FormatAVIF
	case vips.ImageTypeGIF:
		return FormatGIF
	case vips.ImageTypeTIFF:
		return FormatTIFF
	case vips.ImageTypeHEIF:
		return FormatHEIF
	case vips.ImageTypeJXL:
		return FormatJXL
	case vips.ImageTypeBMP:
		return FormatBMP
	case vips.ImageTypePDF:
		return FormatPDF
	case vips.ImageTypeSVG:
		return FormatSVG
	case vips.ImageTypeJP2K:
		return FormatJP2K
	default:
		return FormatOriginal
	}
}

// Color is an 8-bit color. A is 255 for an opaque color from RGB.
type Color struct {
	R, G, B, A uint8
}

// RGB returns an opaque color.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// RGBA returns a color with an alpha channel.
func RGBA(r, g, b, a uint8) Color { return Color{R: r, G: g, B: b, A: a} }

func (c Color) vipsRGB() *vips.Color {
	return &vips.Color{R: c.R, G: c.G, B: c.B}
}

func (c Color) vipsRGBA() *vips.ColorRGBA {
	return &vips.ColorRGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

// Gravity picks a region of the image. Center is the default.
// The compass names are aliases.
type Gravity int

const (
	// Center keeps the middle of the image.
	Center Gravity = iota
	// Top keeps the top edge.
	Top
	// Bottom keeps the bottom edge.
	Bottom
	// Left keeps the left edge.
	Left
	// Right keeps the right edge.
	Right
	// TopLeft keeps the top-left corner.
	TopLeft
	// TopRight keeps the top-right corner.
	TopRight
	// BottomLeft keeps the bottom-left corner.
	BottomLeft
	// BottomRight keeps the bottom-right corner.
	BottomRight
	// North is an alias of Top.
	North = Top
	// South is an alias of Bottom.
	South = Bottom
	// East is an alias of Right.
	East = Right
	// West is an alias of Left.
	West = Left
	// NorthEast is an alias of TopRight.
	NorthEast = TopRight
	// NorthWest is an alias of TopLeft.
	NorthWest = TopLeft
	// SouthEast is an alias of BottomRight.
	SouthEast = BottomRight
	// SouthWest is an alias of BottomLeft.
	SouthWest = BottomLeft
)

func (g Gravity) String() string {
	switch g {
	case Top:
		return "top"
	case Bottom:
		return "bottom"
	case Left:
		return "left"
	case Right:
		return "right"
	case TopLeft:
		return "top-left"
	case TopRight:
		return "top-right"
	case BottomLeft:
		return "bottom-left"
	case BottomRight:
		return "bottom-right"
	default:
		return "center"
	}
}

func (g Gravity) focus() (float64, float64) {
	switch g {
	case Top:
		return 0.5, 0
	case Bottom:
		return 0.5, 1
	case Left:
		return 0, 0.5
	case Right:
		return 1, 0.5
	case TopLeft:
		return 0, 0
	case TopRight:
		return 1, 0
	case BottomLeft:
		return 0, 1
	case BottomRight:
		return 1, 1
	default:
		return 0.5, 0.5
	}
}

func (g Gravity) vips() vips.Gravity {
	switch g {
	case Top:
		return vips.GravityNorth
	case Bottom:
		return vips.GravitySouth
	case Left:
		return vips.GravityWest
	case Right:
		return vips.GravityEast
	case TopLeft:
		return vips.GravityNorthWest
	case TopRight:
		return vips.GravityNorthEast
	case BottomLeft:
		return vips.GravitySouthWest
	case BottomRight:
		return vips.GravitySouthEast
	default:
		return vips.GravityCentre
	}
}

// Kernel is the resampler used by geometry operations.
// The zero value is Lanczos3.
type Kernel int

const (
	// KernelLanczos3 is the default resampler.
	KernelLanczos3 Kernel = iota
	// KernelLanczos2 is a slightly softer Lanczos kernel.
	KernelLanczos2
	// KernelNearest keeps hard pixel edges.
	KernelNearest
	// KernelLinear is bilinear.
	KernelLinear
	// KernelCubic is a cubic kernel.
	KernelCubic
	// KernelMitchell is the Mitchell kernel.
	KernelMitchell
)

func (k Kernel) vips() vips.Kernel {
	switch k {
	case KernelNearest:
		return vips.KernelNearest
	case KernelLinear:
		return vips.KernelLinear
	case KernelCubic:
		return vips.KernelCubic
	case KernelMitchell:
		return vips.KernelMitchell
	case KernelLanczos2:
		return vips.KernelLanczos2
	default:
		return vips.KernelLanczos3
	}
}

// Blend is a compositing mode. The zero value is source-over.
type Blend int

const (
	// BlendOver is standard source-over compositing.
	BlendOver Blend = iota
	// BlendDestOver draws the base over the overlay.
	BlendDestOver
	// BlendAdd adds the color values.
	BlendAdd
	// BlendMultiply multiplies the color values.
	BlendMultiply
	// BlendScreen is the screen blend mode.
	BlendScreen
	// BlendOverlay is the overlay blend mode.
	BlendOverlay
	// BlendDarken keeps the darker sample.
	BlendDarken
	// BlendLighten keeps the lighter sample.
	BlendLighten
)

func (b Blend) vips() vips.BlendMode {
	switch b {
	case BlendDestOver:
		return vips.BlendModeDestOver
	case BlendAdd:
		return vips.BlendModeAdd
	case BlendMultiply:
		return vips.BlendModeMultiply
	case BlendScreen:
		return vips.BlendModeScreen
	case BlendOverlay:
		return vips.BlendModeOverlay
	case BlendDarken:
		return vips.BlendModeDarken
	case BlendLighten:
		return vips.BlendModeLighten
	default:
		return vips.BlendModeOver
	}
}

// Point is a pixel coordinate. Perspective uses source points in this order:
// top-left, top-right, bottom-right, bottom-left.
type Point struct {
	X, Y float64
}

// JPEGOptions are advanced JPEG encode settings.
// Quality is 1..100. Zero Quality keeps the quality already set on the chain,
// or 80 when none was set.
type JPEGOptions struct {
	Quality            int
	Progressive        bool
	OptimizeCoding     bool
	Subsample          bool
	TrellisQuant       bool
	OvershootDeringing bool
	OptimizeScans      bool
}

// PNGOptions are advanced PNG encode settings.
// Compression is 0..9. Zero means 6.
type PNGOptions struct {
	Compression int
	Palette     bool
	Quality     int
	Interlace   bool
}

// WebPOptions are advanced WebP encode settings.
// Effort is 0..6. Quality is 1..100.
type WebPOptions struct {
	Quality      int
	Lossless     bool
	NearLossless bool
	Effort       int
}

// AVIFOptions are advanced AVIF encode settings.
// Effort is 0..9. Quality is 1..100. Lossless ignores quality.
type AVIFOptions struct {
	Quality  int
	Lossless bool
	Effort   int
	Bitdepth int
}

// GIFOptions are advanced GIF encode settings.
type GIFOptions struct {
	Effort   int
	Bitdepth int
	Dither   float64
}

// TIFFOptions selects a TIFF compression.
type TIFFOptions struct {
	Quality     int
	Compression TIFFCompression
}

// TIFFCompression selects a TIFF compressor. The zero value is LZW.
type TIFFCompression int

const (
	// TIFFLZW is LZW compression.
	TIFFLZW TIFFCompression = iota
	// TIFFDeflate is deflate compression.
	TIFFDeflate
	// TIFFJPEG is JPEG compression inside TIFF.
	TIFFJPEG
	// TIFFNone stores TIFF strips without compression.
	TIFFNone
)

// HEIFOptions are advanced HEIF and HEIC encode settings.
type HEIFOptions struct {
	Quality  int
	Lossless bool
	Effort   int
	Bitdepth int
}

// JXLOptions are advanced JPEG XL encode settings.
type JXLOptions struct {
	Quality  int
	Lossless bool
	Effort   int
	Distance float64
}
