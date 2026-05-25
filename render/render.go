package render

import (
	"image"
	"image/color"
	"image/draw"
	"log"

	"entryway-dashboard/fonts"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var cachedFont *opentype.Font

func init() {
	// Try parsing as TrueType Collection first.
	col, err := opentype.ParseCollection(fonts.Data)
	if err == nil {
		f, err := col.Font(0)
		if err == nil {
			cachedFont = f
			log.Printf("render: font loaded from collection (font 0)")
			return
		}
		log.Printf("render: col.Font(0): %v — trying Parse", err)
	} else {
		log.Printf("render: ParseCollection: %v — trying Parse", err)
	}

	// Fallback: try parsing as a single font file.
	f, err := opentype.Parse(fonts.Data)
	if err != nil {
		log.Fatalf("render: cannot parse font: %v", err)
	}
	cachedFont = f
	log.Printf("render: font loaded via Parse fallback")
}

// NewPair creates a pair of blank white canvases (landscape 250×122).
func NewPair() (black, red *image.RGBA) {
	r := image.Rect(0, 0, 250, 122)
	black = image.NewRGBA(r)
	red = image.NewRGBA(r)
	draw.Draw(black, black.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(red, red.Bounds(), image.White, image.Point{}, draw.Src)
	return
}

// NewFace returns a font.Face for the embedded font at the given point size.
func NewFace(size float64) (font.Face, error) {
	return opentype.NewFace(cachedFont, &opentype.FaceOptions{
		Size: size,
		DPI:  72,
	})
}

// DrawText draws text onto img at (x, y) where y is the baseline.
func DrawText(img *image.RGBA, face font.Face, x, y int, text string) {
	d := &font.Drawer{
		Dst:  img,
		Src:  image.Black,
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(text)
}

// DrawHLine draws a horizontal black line from x1 to x2 at row y.
func DrawHLine(img *image.RGBA, x1, x2, y int) {
	for x := x1; x <= x2; x++ {
		img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
	}
}
