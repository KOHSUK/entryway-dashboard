package screen

import (
	"fmt"
	"image"
	"log"
	"time"

	"entryway-dashboard/config"
	"entryway-dashboard/render"
)

var dayNameJP = [7]string{"日", "月", "火", "水", "木", "金", "土"}

// TrashScreen shows the trash collection schedule for today and the next 2 days.
type TrashScreen struct {
	Schedule []config.TrashEntry
}

func (t *TrashScreen) Name() string { return "trash" }

func (t *TrashScreen) Render(now time.Time) (black, red *image.RGBA, err error) {
	black, red = render.NewPair()

	faceSm, err := render.NewFace(14)
	if err != nil {
		log.Printf("trash: NewFace(14): %v", err)
		return black, red, nil
	}
	defer faceSm.Close()

	render.DrawText(red, faceSm, 10, 18, "ゴミ収集スケジュール")
	render.DrawHLine(black, 0, 240, 22)

	faceMd, err := render.NewFace(16)
	if err != nil {
		log.Printf("trash: NewFace(16): %v", err)
		return black, red, nil
	}
	defer faceMd.Close()

	type row struct {
		label   string
		dayDate time.Time
		isToday bool
	}

	rows := []row{
		{"今日", now, true},
		{"明日", now.AddDate(0, 0, 1), false},
		{"明後日", now.AddDate(0, 0, 2), false},
	}
	yPositions := []int{48, 72, 96}

	for i, r := range rows {
		typ := t.trashType(r.dayDate)
		wd := dayNameJP[r.dayDate.Weekday()]
		y := yPositions[i]

		if typ != "" {
			text := fmt.Sprintf("● %s(%s): %s", r.label, wd, typ)
			if r.isToday {
				render.DrawText(red, faceMd, 10, y, text)
			} else {
				render.DrawText(black, faceMd, 10, y, text)
			}
		} else {
			text := fmt.Sprintf("  %s(%s): なし", r.label, wd)
			render.DrawText(black, faceMd, 10, y, text)
		}
	}

	return black, red, nil
}

// trashType returns the trash type for the given date, or "" if no collection.
func (t *TrashScreen) trashType(date time.Time) string {
	wd := int(date.Weekday())
	week := weekOfMonth(date)

	for _, e := range t.Schedule {
		if e.Weekday != wd {
			continue
		}
		if len(e.WeekOfMonth) == 0 {
			return e.Type
		}
		for _, w := range e.WeekOfMonth {
			if w == week {
				return e.Type
			}
		}
	}
	return ""
}

// weekOfMonth returns which occurrence of this weekday this is in the month (1-based).
func weekOfMonth(date time.Time) int {
	return (date.Day()-1)/7 + 1
}
