package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// WMO weather code → Japanese description
var wmoDesc = map[int]string{
	0: "快晴", 1: "晴れ", 2: "薄曇り", 3: "曇り",
	45: "霧", 48: "霧",
	51: "霧雨", 53: "霧雨", 55: "霧雨",
	61: "小雨", 63: "雨", 65: "大雨",
	71: "小雪", 73: "雪", 75: "大雪",
	77: "霧雪",
	80: "にわか雨", 81: "にわか雨", 82: "大にわか雨",
	85: "にわか雪", 86: "大にわか雪",
	95: "雷雨", 96: "雷雨", 99: "雷雨",
}

func codeDesc(code int) string {
	if d, ok := wmoDesc[code]; ok {
		return d
	}
	return fmt.Sprintf("WMO%d", code)
}

// DailyWeather holds one day's forecast.
type DailyWeather struct {
	Date    time.Time
	TempMax float64
	TempMin float64
	Code    int
	Desc    string
}

type openMeteoResp struct {
	Daily struct {
		Time        []string  `json:"time"`
		WeatherCode []int     `json:"weather_code"`
		TempMax     []float64 `json:"temperature_2m_max"`
		TempMin     []float64 `json:"temperature_2m_min"`
	} `json:"daily"`
}

// Fetch retrieves the 3-day forecast from Open-Meteo for the given location.
func Fetch(lat, lon float64, timezone string) ([]DailyWeather, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f"+
			"&daily=weather_code,temperature_2m_max,temperature_2m_min"+
			"&timezone=%s&forecast_days=3",
		lat, lon, timezone,
	)

	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return nil, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api status %d", resp.StatusCode)
	}

	var r openMeteoResp
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}

	days := r.Daily
	n := len(days.Time)
	if n == 0 {
		return nil, fmt.Errorf("empty response")
	}

	result := make([]DailyWeather, 0, n)
	for i := 0; i < n; i++ {
		t, err := time.Parse("2006-01-02", days.Time[i])
		if err != nil {
			continue
		}
		code := days.WeatherCode[i]
		result = append(result, DailyWeather{
			Date:    t,
			TempMax: days.TempMax[i],
			TempMin: days.TempMin[i],
			Code:    code,
			Desc:    codeDesc(code),
		})
	}
	return result, nil
}
