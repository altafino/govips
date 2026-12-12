package img

import "github.com/altafino/govips/v2/vips"

func readInfo(ref *vips.ImageRef, size int) Info {
	w, h, frames := frameSize(ref)
	format := formatFromVips(ref.OriginalFormat())
	if format == FormatOriginal {
		format = formatFromVips(ref.Format())
	}
	pages := ref.Pages()
	if pages < frames {
		pages = frames
	}
	exif := ref.GetExif()
	if exif == nil {
		exif = map[string]string{}
	}
	gps := map[string]string{}
	for k, v := range exif {
		if containsGPS(k) {
			gps[k] = v
		}
	}
	delay, _ := ref.PageDelay()
	duration := 0
	for _, d := range delay {
		duration += d
	}
	return Info{
		Metadata: Metadata{
			Width:       w,
			Height:      h,
			Format:      format,
			MIME:        format.MIME(),
			HasAlpha:    ref.HasAlpha(),
			Orientation: ref.Orientation(),
			Pages:       pages,
			Frames:      frames,
		},
		FileSize:   size,
		ColorSpace: colorSpaceName(ref.ColorSpace()),
		BitDepth:   bitDepth(ref.BandFormat()),
		Loop:       ref.Loop(),
		Delay:      delay,
		Duration:   duration,
		XRes:       ref.ResX(),
		YRes:       ref.ResY(),
		HasICC:     ref.HasICCProfile(),
		HasEXIF:    ref.HasExif(),
		HasIPTC:    ref.HasIPTC(),
		EXIF:       exif,
		GPS:        gps,
	}
}

func colorSpaceName(i vips.Interpretation) string {
	switch i {
	case vips.InterpretationBW:
		return "b-w"
	case vips.InterpretationSRGB:
		return "srgb"
	case vips.InterpretationRGB:
		return "rgb"
	case vips.InterpretationCMYK:
		return "cmyk"
	case vips.InterpretationLAB:
		return "lab"
	case vips.InterpretationHSV:
		return "hsv"
	default:
		return "other"
	}
}

func bitDepth(f vips.BandFormat) int {
	switch f {
	case vips.BandFormatUchar, vips.BandFormatChar:
		return 8
	case vips.BandFormatUshort, vips.BandFormatShort:
		return 16
	case vips.BandFormatUint, vips.BandFormatInt, vips.BandFormatFloat:
		return 32
	case vips.BandFormatDouble:
		return 64
	default:
		return 0
	}
}
