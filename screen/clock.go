package screen

import (
	"fmt"
	"image"
	"log"
	"time"

	"entryway-dashboard/render"
)

var weekdayJP = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// ClockScreen shows the current date and time.
type ClockScreen struct{}

func (c *ClockScreen) Name() string { return "clock" }

func (c *ClockScreen) Render(now time.Time) (black, red *image.RGBA, err error) {
	black, red = render.NewPair()

	faceMd, err := render.NewFace(20)
	if err != nil {
		log.Printf("clock: NewFace(20): %v", err)
		return black, red, nil
	}
	defer faceMd.Close()

	dateStr := fmt.Sprintf("%04d/%02d/%02d (%s)",
		now.Year(), now.Month(), now.Day(),
		weekdayJP[now.Weekday()])
	render.DrawText(black, faceMd, 10, 28, dateStr)

	faceLg, err := render.NewFace(40)
	if err != nil {
		log.Printf("clock: NewFace(40): %v", err)
		return black, red, nil
	}
	defer faceLg.Close()

	timeStr := fmt.Sprintf("%02d:%02d:%02d", now.Hour(), now.Minute(), now.Second())
	render.DrawText(red, faceLg, 10, 80, timeStr)

	render.DrawHLine(black, 0, 240, 88)

	return black, red, nil
}
