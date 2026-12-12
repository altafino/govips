package img

import (
	"image"
	"io"

	"github.com/altafino/govips/v2/vips"
)

type sourceKind int

const (
	srcBytes sourceKind = iota
	srcFile
	srcReader
	srcGoImage
	srcVips
	srcStack
	srcGrid
	srcCanvas
)

type stackDir int

const (
	stackHorizontal stackDir = iota
	stackVertical
)

// source is the unevaluated input. Byte slices are not cloned: the caller
// must not mutate them until the terminal operation returns.
type source struct {
	kind     sourceKind
	data     []byte
	path     string
	reader   io.Reader
	goImage  image.Image
	vips     *vips.ImageRef
	children []Image
	across   int
	dir      stackDir
	canvasW  int
	canvasH  int
	canvas   Color
}
