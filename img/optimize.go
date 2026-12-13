package img

import (
	"os"

	"github.com/altafino/govips/v2/vips"
)

type fuseSpec struct {
	w, h int
	crop vips.Interesting
	size vips.Size
	auto bool
}

type compiled struct {
	ops        []operation
	notes      []string
	fuse       *fuseSpec
	streaming  bool
	streamNote string
}

func compile(src source, st state, notes bool) compiled {
	var c compiled
	c.streaming = true
	for _, op := range st.ops {
		if id, ok := op.(identityOp); ok && id.identity() {
			if notes {
				c.notes = append(c.notes, "dropped identity "+op.label())
			}
			continue
		}
		if _, ok := op.(smartOp); ok && len(c.ops) > 0 {
			if g, ok := c.ops[len(c.ops)-1].(boxOp); ok {
				switch g.kind {
				case geoThumb, geoFit, geoCover, geoResize:
					g.attention = true
					g.kind = geoCover
					c.ops[len(c.ops)-1] = g
					if notes {
						c.notes = append(c.notes, "smart-crop uses attention on the previous box")
					}
					continue
				}
			}
		}
		if op.random() {
			c.streaming = false
		}
		c.ops = append(c.ops, op)
	}
	if len(st.variants) > 0 {
		c.streaming = false
		c.streamNote = "variants share one buffered decode"
	}
	c.fuseLeading(src, notes)
	if notes && c.fuse != nil {
		c.notes = append(c.notes, "fused leading resize into thumbnail load")
	}
	if src.kind == srcReader && !c.streaming {
		c.streamNote = "buffered the reader because an operation needs random access"
	}
	if src.kind == srcReader && c.streaming && c.fuse != nil {
		c.streaming = false
		c.streamNote = "buffered the reader to use shrink-on-load"
	}
	if src.kind == srcGoImage || src.kind == srcVips || src.kind == srcStack || src.kind == srcGrid || src.kind == srcCanvas {
		c.streaming = false
	}
	return c
}

func (c *compiled) fuseLeading(src source, notes bool) {
	if src.kind != srcFile && src.kind != srcBytes {
		return
	}
	kind := sniffSource(src)
	switch kind {
	case vips.ImageTypeJPEG, vips.ImageTypePNG, vips.ImageTypeBMP:
	default:
		if notes {
			c.notes = append(c.notes, "shrink-on-load skipped for this container")
		}
		return
	}
	idx := 0
	auto := false
	if idx < len(c.ops) {
		if _, ok := c.ops[idx].(orientOp); ok {
			auto = true
			idx++
		}
	}
	if idx >= len(c.ops) {
		return
	}
	box, ok := c.ops[idx].(boxOp)
	if !ok || box.attention || box.g.hasFocus {
		return
	}
	if box.g.hasGravity && box.g.gravity != Center && box.kind == geoCover {
		return
	}
	var crop vips.Interesting
	size := vips.SizeBoth
	w, h := box.w, box.h
	switch box.kind {
	case geoThumb:
		crop = vips.InterestingNone
		size = vips.SizeDown
	case geoFit, geoResize:
		if w < 1 || h < 1 {
			return
		}
		crop = vips.InterestingNone
		if box.g.noEnlarge || box.kind == geoThumb {
			size = vips.SizeDown
		}
	case geoCover:
		crop = vips.InterestingCentre
		if box.g.noEnlarge {
			size = vips.SizeDown
		}
	default:
		return
	}
	c.fuse = &fuseSpec{w: w, h: h, crop: crop, size: size, auto: auto}
	c.ops = append([]operation(nil), c.ops[idx+1:]...)
}

func (c compiled) plan(src source, st state) Plan {
	p := Plan{
		Notes:     append([]string(nil), c.notes...),
		Streaming: c.streaming && src.kind == srcReader,
		Decoder:   decoderName(src, c),
		Encoder:   encoderName(st),
	}
	if c.streamNote != "" {
		p.Notes = append(p.Notes, c.streamNote)
	}
	if c.fuse != nil {
		p.Operations = append(p.Operations, "thumbnail-load")
	}
	for _, op := range st.ops {
		p.Operations = append(p.Operations, op.label())
	}
	if c.fuse != nil {
		p.Order = append(p.Order, "thumbnail-load")
	}
	for _, op := range c.ops {
		p.Order = append(p.Order, op.label())
	}
	if p.Encoder != "" {
		p.Order = append(p.Order, "encode:"+p.Encoder)
	}
	return p
}

func decoderName(src source, c compiled) string {
	if c.fuse != nil {
		return "thumbnail"
	}
	switch src.kind {
	case srcFile:
		return "file"
	case srcBytes:
		return "buffer"
	case srcReader:
		if c.streaming {
			return "stream"
		}
		return "buffer"
	case srcGoImage:
		return "go-image"
	case srcVips:
		return "vips-copy"
	case srcStack, srcGrid:
		return "composite"
	case srcCanvas:
		return "canvas"
	default:
		return "unknown"
	}
}

func encoderName(st state) string {
	if st.autoFormat && !st.formatSet {
		return "auto"
	}
	if st.original || !st.formatSet {
		return "original"
	}
	return st.format.String()
}

func sniffSource(src source) vips.ImageType {
	switch src.kind {
	case srcBytes:
		if len(src.data) >= 12 {
			return vips.DetermineImageType(src.data)
		}
	case srcFile:
		f, err := os.Open(src.path)
		if err != nil {
			return vips.ImageTypeUnknown
		}
		defer f.Close()
		buf := make([]byte, 32)
		n, _ := f.Read(buf)
		if n >= 12 {
			return vips.DetermineImageType(buf[:n])
		}
	}
	return vips.ImageTypeUnknown
}

func animatedContainer(t vips.ImageType) bool {
	switch t {
	case vips.ImageTypeGIF, vips.ImageTypeTIFF, vips.ImageTypeWEBP, vips.ImageTypeHEIF, vips.ImageTypeAVIF, vips.ImageTypePDF:
		return true
	default:
		return false
	}
}

func frameSelection(ops []operation) (mode string, index int) {
	mode = "all"
	for _, op := range ops {
		f, ok := op.(frameOp)
		if !ok {
			continue
		}
		mode = f.mode
		index = f.index
	}
	return mode, index
}
