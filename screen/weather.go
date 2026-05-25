package screen

import (
	"fmt"
	"image"
	"log"
	"time"

	"entryway-dashboard/render"
	"entryway-dashboard/weather"
)

// WeatherScreen shows today's and upcoming weather forecasts.
type WeatherScreen struct {
	Cache *weather.Cache
}

func (w *WeatherScreen) Name() string { return "weather" }

func (w *WeatherScreen) Render(now time.Time) (black, red *image.RGBA, err error) {
	black, red = render.NewPair()

	data, offline, _ := w.Cache.Get()

	faceSm, err := render.NewFace(14)
	if err != nil {
		log.Printf("weather: NewFace(14): %v", err)
		return black, red, nil
	}
	defer faceSm.Close()

	render.DrawText(red, faceSm, 10, 18, "今日の天気")
	render.DrawHLine(black, 0, 240, 22)

	if len(data) == 0 {
		faceMd, err := render.NewFace(16)
		if err != nil {
			log.Printf("weather: NewFace(16): %v", err)
			return black, red, nil
		}
		defer faceMd.Close()
		render.DrawText(black, faceMd, 10, 62, "天気情報を取得できません")
		return black, red, nil
	}

	today := data[0]

	faceLg, err := render.NewFace(28)
	if err != nil {
		log.Printf("weather: NewFace(28): %v", err)
		return black, red, nil
	}
	defer faceLg.Close()
	render.DrawText(black, faceLg, 10, 62, today.Desc)

	faceTmp, err := render.NewFace(18)
	if err != nil {
		log.Printf("weather: NewFace(18): %v", err)
		return black, red, nil
	}
	defer faceTmp.Close()
	tempStr := fmt.Sprintf("H%.0f° L%.0f°", today.TempMax, today.TempMin)
	render.DrawText(red, faceTmp, 130, 60, tempStr)

	render.DrawHLine(black, 0, 240, 74)

	faceXs, err := render.NewFace(12)
	if err != nil {
		log.Printf("weather: NewFace(12): %v", err)
		return black, red, nil
	}
	defer faceXs.Close()

	if len(data) > 1 {
		d := data[1]
		s := fmt.Sprintf("明日: %s  H%.0f° L%.0f°", d.Desc, d.TempMax, d.TempMin)
		render.DrawText(black, faceXs, 10, 90, s)
	}
	if len(data) > 2 {
		d := data[2]
		s := fmt.Sprintf("明後日: %s  H%.0f° L%.0f°", d.Desc, d.TempMax, d.TempMin)
		render.DrawText(black, faceXs, 10, 108, s)
	}

	if offline {
		render.DrawText(black, faceXs, 190, 120, "!offline")
	}

	return black, red, nil
}
