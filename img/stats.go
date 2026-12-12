package img

import "time"

// Stats are measured facts about one execution.
// CompressionRatio is input bytes divided by output bytes when both are
// non-zero. It is not a perceptual score.
type Stats struct {
	Duration         time.Duration
	InputWidth       int
	InputHeight      int
	OutputWidth      int
	OutputHeight     int
	InputBytes       int
	OutputBytes      int
	CompressionRatio float64
	InputFormat      Format
	OutputFormat     Format
	Operations       []string
	Attempts         int
	Quality          int
	Notes            []string
	MemHigh          int64
}

func finishRatio(st *Stats) {
	if st.InputBytes > 0 && st.OutputBytes > 0 {
		st.CompressionRatio = float64(st.InputBytes) / float64(st.OutputBytes)
	}
}

// Result is one terminal output. Err is set for a failed variant when
// execution continues.
type Result struct {
	Name  string
	Bytes []byte
	Path  string
	Stats Stats
	Err   error
}

// Metadata is the header view of an image.
type Metadata struct {
	Width       int
	Height      int
	Format      Format
	MIME        string
	HasAlpha    bool
	Orientation int
	Pages       int
	Frames      int
}

// Info adds container and metadata records to Metadata.
// EXIF and GPS are empty maps when the loader has no such fields.
// Duration is the sum of frame delays in milliseconds, or zero.
type Info struct {
	Metadata
	FileSize   int
	ColorSpace string
	BitDepth   int
	Loop       int
	Delay      []int
	Duration   int
	XRes       float64
	YRes       float64
	HasICC     bool
	HasEXIF    bool
	HasIPTC    bool
	EXIF       map[string]string
	GPS        map[string]string
}

// Event is one processing notification. Observer implementations must be
// safe for the goroutine that runs the pipeline.
type Event struct {
	Stage string
	Op    string
	Err   error
}

// Observer receives pipeline events. It is optional.
type Observer interface {
	OnEvent(Event)
}

// Plan describes a compiled pipeline. Building it does not decode pixels.
type Plan struct {
	Operations []string
	Notes      []string
	Order      []string
	Decoder    string
	Encoder    string
	Streaming  bool
}

// String is a stable one-line summary used for ETags.
func (p Plan) String() string {
	s := p.Decoder + " -> " + p.Encoder
	for _, op := range p.Order {
		s += " | " + op
	}
	for _, note := range p.Notes {
		s += " | " + note
	}
	return s
}
