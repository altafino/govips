package img

// Named profiles are pipelines with documented resize and encode behavior.
// Each one that changes size says so here. None of them claim a perceptual score.
var (
	// Web fits inside 1920x1920, does not enlarge, strips metadata, and encodes WebP at 80.
	Web = NewPipeline().Fit(1920, 1920).WithoutEnlargement().StripMetadata().WebP(80)
	// Thumbnail crops to a 300x300 square, strips metadata, and encodes WebP at 75.
	Thumbnail = NewPipeline().Cover(300, 300).StripMetadata().WebP(75)
	// Avatar crops to a 256x256 square, strips metadata, and encodes WebP at 80.
	Avatar = NewPipeline().Cover(256, 256).StripMetadata().WebP(80)
	// SocialMedia crops to 1200x630 and encodes JPEG at 85.
	SocialMedia = NewPipeline().Cover(1200, 630).StripMetadata().JPEG(85)
	// Ecommerce fits inside 2000x2000, does not enlarge, strips metadata, and encodes WebP at 85.
	Ecommerce = NewPipeline().Fit(2000, 2000).WithoutEnlargement().StripMetadata().WebP(85)
	// Mobile fits inside 1280x1280, does not enlarge, strips metadata, and encodes WebP at 75.
	Mobile = NewPipeline().Fit(1280, 1280).WithoutEnlargement().StripMetadata().WebP(75)
	// HighQuality encodes JPEG at 95 and keeps metadata. It does not resize.
	HighQuality = NewPipeline().KeepMetadata().JPEG(95)
	// Lossless encodes PNG. It does not resize.
	Lossless = NewPipeline().PNG()
	// Archive encodes TIFF and keeps metadata. It does not resize.
	Archive = NewPipeline().KeepMetadata().TIFF()
)
