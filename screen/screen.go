package screen

import (
	"image"
	"time"
)

// Screen is implemented by each display panel.
type Screen interface {
	Name() string
	Render(now time.Time) (black, red *image.RGBA, err error)
}
