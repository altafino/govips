// Resize reads a file, fits it inside a box, and writes JPEG.
package main

import (
	"log"
	"os"

	"github.com/altafino/govips/v2/img"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: resize input.jpg output.jpg")
	}
	buf, err := img.FromFile(os.Args[1]).AutoOrient().Fit(800, 600).JPEG(85).Bytes()
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(os.Args[2], buf, 0o644); err != nil {
		log.Fatal(err)
	}
}
