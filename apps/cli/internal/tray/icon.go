package tray

import (
	"image"
	"image/color"
	"math"
)

// The toa logo, as in the website's favicon.svg: two red arrows going opposite
// ways on a dark rounded square, drawn on a 64-unit grid.
var (
	logoBackground = color.NRGBA{0x1f, 0x29, 0x37, 0xff}
	logoArrow      = color.NRGBA{0xef, 0x44, 0x44, 0xff}
	// Each arrow: the shaft, then the barb, as segments of a round-capped stroke.
	logoStrokes = [][4]float64{
		{18, 24, 42, 24},
		{42, 24, 36, 18},
		{46, 40, 22, 40},
		{22, 40, 28, 46},
	}
)

const (
	logoGrid   = 64.0
	logoRadius = 14.0
	logoStroke = 5.0
	samples    = 4 // Per side, per pixel, to smooth the edges.
)

// Icon draws the logo size pixels wide and high, with straight (not
// premultiplied) alpha.
func Icon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := logoGrid / float64(size)
	for y := range size {
		for x := range size {
			var bg, fg int
			for sy := range samples {
				for sx := range samples {
					gx := (float64(x) + (float64(sx)+0.5)/samples) * scale
					gy := (float64(y) + (float64(sy)+0.5)/samples) * scale
					if !insideRoundedSquare(gx, gy) {
						continue
					}
					if onStroke(gx, gy) {
						fg++
					} else {
						bg++
					}
				}
			}
			img.SetNRGBA(x, y, mix(bg, fg))
		}
	}
	return img
}

// mix blends the background and arrow colors by how many samples hit each.
func mix(bg, fg int) color.NRGBA {
	n := bg + fg
	if n == 0 {
		return color.NRGBA{}
	}
	blend := func(a, b uint8) uint8 {
		return uint8((int(a)*bg + int(b)*fg) / n) //nolint:gosec // G115: an average of two bytes is a byte.
	}
	return color.NRGBA{
		R: blend(logoBackground.R, logoArrow.R),
		G: blend(logoBackground.G, logoArrow.G),
		B: blend(logoBackground.B, logoArrow.B),
		A: uint8(n * 255 / (samples * samples)), //nolint:gosec // G115: at most 255.
	}
}

func insideRoundedSquare(x, y float64) bool {
	if x < 0 || y < 0 || x > logoGrid || y > logoGrid {
		return false
	}
	// Distance from the inner square whose corners are the arcs' centers.
	dx := math.Max(math.Max(logoRadius-x, x-(logoGrid-logoRadius)), 0)
	dy := math.Max(math.Max(logoRadius-y, y-(logoGrid-logoRadius)), 0)
	return dx*dx+dy*dy <= logoRadius*logoRadius
}

func onStroke(x, y float64) bool {
	for _, s := range logoStrokes {
		if distToSegment(x, y, s[0], s[1], s[2], s[3]) <= logoStroke/2 {
			return true
		}
	}
	return false
}

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	t = math.Max(0, math.Min(1, t))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}
