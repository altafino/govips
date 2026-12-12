package img

import "github.com/altafino/govips/v2/vips"

// FormatInfo describes one container on this process.
type FormatInfo struct {
	Format   Format
	Name     string
	MIME     string
	CanRead  bool
	CanWrite bool
}

// Capability is the runtime view of this libvips build.
type Capability struct {
	LibvipsVersion string
	Concurrency    int
	Formats        []FormatInfo
}

// SupportedFormats lists the containers this process can name.
// CanRead and CanWrite follow the codecs linked into libvips.
func SupportedFormats() []FormatInfo {
	out := make([]FormatInfo, 0, len(allFormats))
	for _, f := range allFormats {
		out = append(out, FormatInfo{
			Format:   f,
			Name:     f.String(),
			MIME:     f.MIME(),
			CanRead:  CanRead(f),
			CanWrite: CanWrite(f),
		})
	}
	return out
}

// CanRead reports whether the loader for format is present.
func CanRead(f Format) bool {
	switch f {
	case FormatOriginal:
		return false
	case FormatICO:
		return vips.IsTypeSupported(vips.ImageTypeMagick)
	default:
		t := f.vipsType()
		if t == vips.ImageTypeUnknown {
			return false
		}
		return vips.IsTypeSupported(t)
	}
}

// CanWrite reports whether img can encode format with this libvips.
// PDF and SVG are read-only. ICO and BMP need the magick saver.
func CanWrite(f Format) bool {
	switch f {
	case FormatOriginal, FormatPDF, FormatSVG:
		return false
	case FormatAVIF:
		return vips.IsTypeSupported(vips.ImageTypeHEIF) || vips.IsTypeSupported(vips.ImageTypeAVIF)
	case FormatHEIC:
		return vips.IsTypeSupported(vips.ImageTypeHEIF)
	case FormatBMP, FormatICO:
		return vips.IsTypeSupported(vips.ImageTypeMagick)
	default:
		t := f.vipsType()
		if t == vips.ImageTypeUnknown {
			return false
		}
		return vips.IsTypeSupported(t)
	}
}

// Capabilities returns the libvips version, worker count, and format list.
func Capabilities() Capability {
	return Capability{
		LibvipsVersion: vips.Version,
		Concurrency:    vips.Concurrency(),
		Formats:        SupportedFormats(),
	}
}

// Init starts libvips. img also starts it on demand. img never shuts it down.
func Init(cfg *vips.Config) error {
	return vips.Startup(cfg)
}

var allFormats = []Format{
	FormatJPEG, FormatPNG, FormatWebP, FormatAVIF, FormatGIF, FormatTIFF,
	FormatHEIF, FormatHEIC, FormatJXL, FormatBMP, FormatICO, FormatPDF,
	FormatSVG, FormatJP2K,
}
