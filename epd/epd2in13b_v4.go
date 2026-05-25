// Package epd provides a driver for the Waveshare 2.13inch e-Paper B V4 display.
// The display has a 122x250 pixel resolution and supports black, white, and red/yellow colors.
package epd

import (
	"fmt"
	"image"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/physic"
	"periph.io/x/conn/v3/spi"
	"periph.io/x/conn/v3/spi/spireg"
	"periph.io/x/host/v3"
)

// Display dimensions (physical pixels).
const (
	Width  = 122
	Height = 250
)

// GPIO pin names (BCM numbering).
const (
	pinRST  = "GPIO17"
	pinDC   = "GPIO25"
	pinBUSY = "GPIO24"
	pinPWR  = "GPIO18"
)

// EPD represents the e-paper display.
type EPD struct {
	rst  gpio.PinOut
	dc   gpio.PinOut
	pwr  gpio.PinOut
	busy gpio.PinIn
	conn spi.Conn
	port spi.PortCloser
}

// New initializes GPIO and SPI, and returns a ready-to-use EPD.
func New() (*EPD, error) {
	if _, err := host.Init(); err != nil {
		return nil, fmt.Errorf("host init: %w", err)
	}

	getOut := func(name string) (gpio.PinOut, error) {
		p := gpioreg.ByName(name)
		if p == nil {
			return nil, fmt.Errorf("pin %s not found", name)
		}
		return p, nil
	}

	rst, err := getOut(pinRST)
	if err != nil {
		return nil, err
	}
	dc, err := getOut(pinDC)
	if err != nil {
		return nil, err
	}
	pwr, err := getOut(pinPWR)
	if err != nil {
		return nil, err
	}

	busyPin := gpioreg.ByName(pinBUSY)
	if busyPin == nil {
		return nil, fmt.Errorf("pin %s not found", pinBUSY)
	}
	if err := busyPin.In(gpio.PullDown, gpio.NoEdge); err != nil {
		return nil, fmt.Errorf("set busy pin as input: %w", err)
	}

	port, err := spireg.Open("/dev/spidev0.0")
	if err != nil {
		return nil, fmt.Errorf("open SPI: %w", err)
	}

	conn, err := port.Connect(4*physic.MegaHertz, spi.Mode0, 8)
	if err != nil {
		port.Close()
		return nil, fmt.Errorf("connect SPI: %w", err)
	}

	return &EPD{
		rst:  rst,
		dc:   dc,
		pwr:  pwr,
		busy: busyPin,
		conn: conn,
		port: port,
	}, nil
}

// Close puts the display to sleep and releases hardware resources.
func (e *EPD) Close() {
	e.Sleep()
	e.port.Close()
	_ = e.pwr.Out(gpio.Low)
	_ = e.rst.Out(gpio.Low)
	_ = e.dc.Out(gpio.Low)
}

func (e *EPD) reset() {
	_ = e.rst.Out(gpio.High)
	time.Sleep(20 * time.Millisecond)
	_ = e.rst.Out(gpio.Low)
	time.Sleep(2 * time.Millisecond)
	_ = e.rst.Out(gpio.High)
	time.Sleep(20 * time.Millisecond)
}

func (e *EPD) sendCommand(cmd byte) {
	_ = e.dc.Out(gpio.Low)
	_ = e.conn.Tx([]byte{cmd}, nil)
}

func (e *EPD) sendData(data byte) {
	_ = e.dc.Out(gpio.High)
	_ = e.conn.Tx([]byte{data}, nil)
}

// sendData2 writes a bulk byte slice, chunking at 4096 bytes for spidev limits.
func (e *EPD) sendData2(data []byte) {
	_ = e.dc.Out(gpio.High)
	const maxChunk = 4096
	for len(data) > 0 {
		n := len(data)
		if n > maxChunk {
			n = maxChunk
		}
		_ = e.conn.Tx(data[:n], nil)
		data = data[n:]
	}
}

func (e *EPD) waitBusy() {
	for e.busy.Read() == gpio.High {
		time.Sleep(10 * time.Millisecond)
	}
}

func (e *EPD) setWindows(xstart, ystart, xend, yend int) {
	e.sendCommand(0x44) // SET_RAM_X_ADDRESS_START_END_POSITION
	e.sendData(byte((xstart >> 3) & 0xFF))
	e.sendData(byte((xend >> 3) & 0xFF))

	e.sendCommand(0x45) // SET_RAM_Y_ADDRESS_START_END_POSITION
	e.sendData(byte(ystart & 0xFF))
	e.sendData(byte((ystart >> 8) & 0xFF))
	e.sendData(byte(yend & 0xFF))
	e.sendData(byte((yend >> 8) & 0xFF))
}

func (e *EPD) setCursor(xstart, ystart int) {
	e.sendCommand(0x4E) // SET_RAM_X_ADDRESS_COUNTER
	e.sendData(byte(xstart & 0xFF))

	e.sendCommand(0x4F) // SET_RAM_Y_ADDRESS_COUNTER
	e.sendData(byte(ystart & 0xFF))
	e.sendData(byte((ystart >> 8) & 0xFF))
}

// Init performs the hardware initialization sequence.
func (e *EPD) Init() error {
	_ = e.pwr.Out(gpio.High)
	e.reset()

	e.waitBusy()
	e.sendCommand(0x12) // SWRESET
	e.waitBusy()

	e.sendCommand(0x01) // Driver output control
	e.sendData(0xF9)
	e.sendData(0x00)
	e.sendData(0x00)

	e.sendCommand(0x11) // Data entry mode: X increment, Y increment
	e.sendData(0x03)

	e.setWindows(0, 0, Width-1, Height-1)
	e.setCursor(0, 0)

	e.sendCommand(0x3C) // BorderWaveform
	e.sendData(0x05)

	e.sendCommand(0x18) // Read built-in temperature sensor
	e.sendData(0x80)

	e.sendCommand(0x21) // Display update control
	e.sendData(0x80)
	e.sendData(0x80)

	e.waitBusy()
	return nil
}

// Clear fills both color planes with white.
func (e *EPD) Clear() {
	lineWidth := (Width + 7) / 8 // bytes per row = 16
	buf := make([]byte, lineWidth*Height)
	for i := range buf {
		buf[i] = 0xFF
	}
	e.sendCommand(0x24)
	e.sendData2(buf)
	e.sendCommand(0x26)
	e.sendData2(buf)
	e.sendCommand(0x20)
	e.waitBusy()
}

// GetBuffer converts a landscape (250×122) image to the packed 1-bit buffer
// expected by the display after a 90° CCW rotation (→ 122×250 portrait).
//
// In the output buffer: 0-bit = ink (black or red), 1-bit = white (no ink).
func GetBuffer(img image.Image) []byte {
	lineWidth := (Width + 7) / 8 // 16 bytes per row
	buf := make([]byte, lineWidth*Height)
	for i := range buf {
		buf[i] = 0xFF // default: all white
	}

	bounds := img.Bounds()
	if bounds.Dx() != Height || bounds.Dy() != Width {
		return buf // wrong size, return blank
	}

	// Rotate 90° CCW: original (x, y) → portrait (nx=y, ny=W-1-x)
	// where W = original landscape width = 250
	W := bounds.Dx()
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			r, g, b, _ := img.At(x, y).RGBA()
			// RGBA returns [0, 65535]; average for luminance
			if int(r)+int(g)+int(b) < 3*32768 { // darker than 50% gray → ink
				nx := y - bounds.Min.Y
				ny := W - 1 - (x - bounds.Min.X)
				byteIdx := ny*lineWidth + nx/8
				bitIdx := uint(7 - nx%8)
				buf[byteIdx] &^= 1 << bitIdx
			}
		}
	}
	return buf
}

// Display sends the two 1-bit buffers to the display and triggers a refresh.
// black: 0-bit = black pixel; red: 0-bit = red/yellow pixel.
func (e *EPD) Display(black, red []byte) {
	e.sendCommand(0x24) // Write to Black/White RAM
	e.sendData2(black)
	e.sendCommand(0x26) // Write to Red RAM
	e.sendData2(red)
	e.sendCommand(0x20) // Activate display update
	e.waitBusy()
}

// Sleep puts the controller into deep sleep (minimal power consumption).
func (e *EPD) Sleep() {
	e.sendCommand(0x10) // DEEP_SLEEP_MODE
	e.sendData(0x01)    // check code
	time.Sleep(2 * time.Second)
}
