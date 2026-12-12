package img

import "time"

// Limits bound untrusted images. A zero field means "use the default"
// except AllowedInputs and AllowedOutputs: a nil slice allows every codec
// this process can use, and an empty slice allows none.
//
// Pixel and byte fields are clamped to a hard ceiling. Timeout is enforced
// by cancelling the Go context between operations and setting the libvips
// kill flag. It does not guarantee that a native codec call already running
// stops immediately. MaxMemory, when set, pauses batch workers while
// vips.ReadVipsMemStats reports more than that many bytes. That reading is
// best-effort and includes the process-wide libvips cache.
type Limits struct {
	MaxInputBytes  int64
	MaxOutputBytes int64
	MaxWidth       int
	MaxHeight      int
	MaxPixels      int64
	MaxFramePixels int64
	MaxFrames      int
	MaxPages       int
	Timeout        time.Duration
	MaxConcurrent  int
	MaxMemory      int64
	AllowedInputs  []Format
	AllowedOutputs []Format
}

// DefaultLimits is the library profile: large enough for desktop and batch
// jobs, still capped so a zero-value chain cannot allocate without bound.
func DefaultLimits() Limits {
	return Limits{
		MaxInputBytes:  256 << 20,
		MaxOutputBytes: 256 << 20,
		MaxWidth:       16384,
		MaxHeight:      16384,
		MaxPixels:      100_000_000,
		MaxFramePixels: 100_000_000,
		MaxFrames:      256,
		MaxPages:       256,
	}
}

// ServerLimits is the strict profile for upload handlers: 20 MiB input,
// 50 megapixels, 100 frames, and a 10 second timeout.
func ServerLimits() Limits {
	return Limits{
		MaxInputBytes:  20 << 20,
		MaxOutputBytes: 20 << 20,
		MaxWidth:       8192,
		MaxHeight:      8192,
		MaxPixels:      50_000_000,
		MaxFramePixels: 50_000_000,
		MaxFrames:      100,
		MaxPages:       100,
		Timeout:        10 * time.Second,
		MaxConcurrent:  1,
	}
}

func ceiling() Limits {
	return Limits{
		MaxInputBytes:  2 << 30,
		MaxOutputBytes: 2 << 30,
		MaxWidth:       65535,
		MaxHeight:      65535,
		MaxPixels:      500_000_000,
		MaxFramePixels: 500_000_000,
		MaxFrames:      10000,
		MaxPages:       10000,
	}
}

func (l Limits) effective() Limits {
	d := DefaultLimits()
	c := ceiling()
	if l.MaxInputBytes > 0 {
		d.MaxInputBytes = l.MaxInputBytes
	}
	if l.MaxOutputBytes > 0 {
		d.MaxOutputBytes = l.MaxOutputBytes
	}
	if l.MaxWidth > 0 {
		d.MaxWidth = l.MaxWidth
	}
	if l.MaxHeight > 0 {
		d.MaxHeight = l.MaxHeight
	}
	if l.MaxPixels > 0 {
		d.MaxPixels = l.MaxPixels
	}
	if l.MaxFramePixels > 0 {
		d.MaxFramePixels = l.MaxFramePixels
	}
	if l.MaxFrames > 0 {
		d.MaxFrames = l.MaxFrames
	}
	if l.MaxPages > 0 {
		d.MaxPages = l.MaxPages
	}
	if l.Timeout > 0 {
		d.Timeout = l.Timeout
	}
	if l.MaxConcurrent > 0 {
		d.MaxConcurrent = l.MaxConcurrent
	}
	if l.MaxMemory > 0 {
		d.MaxMemory = l.MaxMemory
	}
	d.AllowedInputs = append([]Format(nil), l.AllowedInputs...)
	d.AllowedOutputs = append([]Format(nil), l.AllowedOutputs...)
	d.MaxInputBytes = min64(d.MaxInputBytes, c.MaxInputBytes)
	d.MaxOutputBytes = min64(d.MaxOutputBytes, c.MaxOutputBytes)
	d.MaxWidth = minInt(d.MaxWidth, c.MaxWidth)
	d.MaxHeight = minInt(d.MaxHeight, c.MaxHeight)
	d.MaxPixels = min64(d.MaxPixels, c.MaxPixels)
	d.MaxFramePixels = min64(d.MaxFramePixels, c.MaxFramePixels)
	d.MaxFrames = minInt(d.MaxFrames, c.MaxFrames)
	d.MaxPages = minInt(d.MaxPages, c.MaxPages)
	return d
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func allowedFormat(list []Format, f Format) bool {
	if list == nil {
		return true
	}
	for _, item := range list {
		if item == f {
			return true
		}
	}
	return false
}
