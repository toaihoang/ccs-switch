package tray

import "testing"

func TestIcon(t *testing.T) {
	for _, size := range []int{16, 20, 24, 32, 48} {
		img := Icon(size)
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Fatalf("Icon(%d) is %v", size, b)
		}
		if c := img.NRGBAAt(0, 0); c.A > 64 {
			t.Errorf("Icon(%d): corner alpha %d, want the rounded corner transparent", size, c.A)
		}
		if c := img.NRGBAAt(size/2, size/2); c != logoBackground {
			t.Errorf("Icon(%d): center %v, want the background", size, c)
		}
		// The upper arrow's shaft runs along y = 24 of 64.
		if c := img.NRGBAAt(size/2, size*24/64); c.R < 0xa0 || c.A != 0xff {
			t.Errorf("Icon(%d): shaft pixel %v, want red", size, c)
		}
	}
}
