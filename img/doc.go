// Package img is a lazy, high-level image API on top of govips.
//
// Chains such as FromFile, Resize, and JPEG record work. Nothing is decoded
// until a terminal call: Bytes, Save, WriteTo, Image, Metadata, Info,
// Execute, or Vips. Each method returns a new value, so a Pipeline can be
// shared across goroutines. Pixel state is not shared.
//
// img does not call C directly and does not replace the vips package.
// FromVips and Image.Vips are the escape hatch to *vips.ImageRef.
//
// Metadata is kept unless StripMetadata is set. AutoOrient removes the
// orientation tag after rotating pixels so a kept EXIF block cannot rotate
// the image a second time. Context cancellation is checked between
// operations. It does not promise that a native codec call already inside
// libvips will return immediately.
package img
