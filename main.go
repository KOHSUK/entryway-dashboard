package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"entryway-dashboard/config"
	"entryway-dashboard/epd"
	"entryway-dashboard/screen"
	"entryway-dashboard/weather"
)

// countDark returns the number of pixels in buf that GetBuffer would treat as ink.
func countDark(buf []byte) int {
	n := 0
	for _, b := range buf {
		for bit := 7; bit >= 0; bit-- {
			if b&(1<<uint(bit)) == 0 {
				n++
			}
		}
	}
	return n
}

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	loc, err := time.LoadLocation(cfg.Location.Timezone)
	if err != nil {
		log.Fatalf("load timezone: %v", err)
	}

	ttl := time.Duration(cfg.Weather.CacheTTLMinutes) * time.Minute
	wCache := weather.NewCache(cfg.Location.Latitude, cfg.Location.Longitude, cfg.Location.Timezone, ttl)

	screens := []screen.Screen{
		&screen.ClockScreen{},
		&screen.WeatherScreen{Cache: wCache},
		&screen.TrashScreen{Schedule: cfg.Trash.Schedule},
	}

	display, err := epd.New()
	if err != nil {
		log.Fatalf("init display: %v", err)
	}
	defer display.Close()

	if err := display.Init(); err != nil {
		log.Fatalf("display init: %v", err)
	}
	display.Clear()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	interval := time.Duration(cfg.Display.RotationIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	idx := 0
	renderOnce := func() {
		s := screens[idx]
		now := time.Now().In(loc)
		log.Printf("rendering screen: %s at %s", s.Name(), now.Format("15:04:05"))

		black, red, err := s.Render(now)
		if err != nil {
			log.Printf("render error (%s): %v", s.Name(), err)
		}

		blackBuf := epd.GetBuffer(black)
		redBuf := epd.GetBuffer(red)
		log.Printf("  black ink pixels: %d, red ink pixels: %d", countDark(blackBuf), countDark(redBuf))

		display.Display(blackBuf, redBuf)
		time.Sleep(16 * time.Second) // Wait for physical e-paper refresh (~15s for B-type)
		idx = (idx + 1) % len(screens)
	}

	renderOnce()

	for {
		select {
		case <-ticker.C:
			renderOnce()
		case <-sig:
			log.Println("shutting down")
			return
		}
	}
}
