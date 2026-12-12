package img

// StackHorizontal joins images from left to right.
func StackHorizontal(images ...Image) Image {
	return newImage(source{kind: srcStack, dir: stackHorizontal, children: images}, state{})
}

// StackVertical joins images from top to bottom.
func StackVertical(images ...Image) Image {
	return newImage(source{kind: srcStack, dir: stackVertical, children: images}, state{})
}

// SideBySide places two images next to each other.
func SideBySide(left, right Image) Image {
	return StackHorizontal(left, right)
}

// Grid wraps images into rows of across columns.
func Grid(across int, images ...Image) Image {
	st := state{}
	if across < 1 {
		st.fail(wrap("Grid", ErrInvalidDimensions, errString("across must be >= 1")))
	}
	return newImage(source{kind: srcGrid, across: across, children: images}, st)
}

// Canvas allocates a solid image. A below 255 adds an alpha channel.
func Canvas(width, height int, color Color) Image {
	return newImage(source{kind: srcCanvas, canvasW: width, canvasH: height, canvas: color}, state{})
}
