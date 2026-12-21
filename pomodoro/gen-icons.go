// Generates icons/tomato-0.icns (green) .. icons/tomato-6.icns (red) from
// tomato.icns by shifting the hue of its red pixels; the stem is left alone.
// Run from this directory: go run gen-icons.go
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
)

const stages = 6

func rgbToHSV(r, g, b float64) (h, s, v float64) {
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	v, d := mx, mx-mn
	if mx > 0 {
		s = d / mx
	}
	switch {
	case d == 0:
	case mx == r:
		h = 60 * ((g - b) / d)
	case mx == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h > 180 {
		h -= 360 // red now sits around 0, so the shift is monotonic
	}
	return
}

func hsvToRGB(h, s, v float64) (r, g, b float64) {
	h = math.Mod(h+360, 360)
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	tmp, err := os.MkdirTemp("", "tomato")
	check(err)
	defer os.RemoveAll(tmp)
	src := filepath.Join(tmp, "base.png")
	check(exec.Command("sips", "-s", "format", "png", "tomato.icns", "--out", src).Run())
	f, err := os.Open(src)
	check(err)
	base, err := png.Decode(f)
	check(err)
	f.Close()
	check(os.MkdirAll("icons", 0o755))

	for st := 0; st <= stages; st++ {
		shift := 95 * (1 - float64(st)/stages)
		out := image.NewNRGBA(base.Bounds())
		for y := base.Bounds().Min.Y; y < base.Bounds().Max.Y; y++ {
			for x := base.Bounds().Min.X; x < base.Bounds().Max.X; x++ {
				c := color.NRGBAModel.Convert(base.At(x, y)).(color.NRGBA)
				r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
				h, s, v := rgbToHSV(r, g, b)
				if s > 0.25 && h > -30 && h < 45 {
					r, g, b = hsvToRGB(h+shift, s, v)
					c.R, c.G, c.B = uint8(r*255+.5), uint8(g*255+.5), uint8(b*255+.5)
				}
				out.SetNRGBA(x, y, c)
			}
		}
		p := filepath.Join(tmp, fmt.Sprintf("t%d.png", st))
		o, err := os.Create(p)
		check(err)
		check(png.Encode(o, out))
		o.Close()
		check(exec.Command("sips", "-s", "format", "icns", p, "--out",
			fmt.Sprintf("icons/tomato-%d.icns", st)).Run())
	}
}
