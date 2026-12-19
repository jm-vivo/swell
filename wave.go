package main

import (
	"image"
	"math"

	"github.com/egoist/mygo/ui"
)

const (
	// waveW x waveH matches the card's ~1.10 aspect ratio so ripples travel
	// isotropically as broad, viscous, thick-glass swells (no high-frequency noise).
	waveW = 160
	waveH = 146

	waveFixedDT   = 1.0 / 60.0
	waveDamping   = 0.981
	waveSpeedSq   = 0.38 // <= 0.5; smooth propagation speed for thick liquid glass
	waveViscosity = 0.025 // gently damps Nyquist grid ringing while keeping crisp swells
	waveMaxRange  = 2.0
	waveSleepEps  = 0.0008
)

// waveField solves a damped 2D wave equation in float32 on the CPU (~0.05 ms/step)
// and packs 16-bit signed heights into a double-buffered RGBA8 bitmap (A=255 so
// premultiplied RGBA never alters R/G bits). The GPU shader unpacks 16-bit heights
// with bilinear interpolation for banding-free liquid-glass normals.
type waveField struct {
	prev []float32
	curr []float32
	next []float32

	// Double-buffer RGBA images so we never mutate pixels still referenced by
	// the renderer from the previous ui.Bitmap.Update call.
	imgs   [2]*image.RGBA
	bufIdx int
	bmp    *ui.Bitmap

	accum  float64
	energy float32
	dirty  bool
}

func newWaveField() *waveField {
	n := waveW * waveH
	r := image.Rect(0, 0, waveW, waveH)
	w := &waveField{
		prev: make([]float32, n),
		curr: make([]float32, n),
		next: make([]float32, n),
		imgs: [2]*image.RGBA{image.NewRGBA(r), image.NewRGBA(r)},
	}
	w.pack(w.imgs[0])
	w.pack(w.imgs[1])
	w.bmp = ui.NewBitmap(w.imgs[0])
	return w
}

// Reset clears the heightfield back to calm glass.
func (w *waveField) Reset() {
	clear(w.prev)
	clear(w.curr)
	clear(w.next)
	w.accum = 0
	w.energy = 0
	w.dirty = true
}

// Active reports whether the surface still carries visible wave motion.
func (w *waveField) Active() bool {
	return w.energy > waveSleepEps
}

// Drop injects a smooth cosine-bell displacement at normalized card coords u, v in [0, 1].
// radius is measured in grid cells (e.g. 2.5–7.5). Negative strength presses inward like a raindrop.
func (w *waveField) Drop(u, v, radius, strength float32) {
	if radius < 1 {
		radius = 1
	}
	cx := u * float32(waveW-1)
	cy := v * float32(waveH-1)
	ri := int(math.Ceil(float64(radius))) + 1
	x0 := max(1, int(cx)-ri)
	x1 := min(waveW-2, int(cx)+ri)
	y0 := max(1, int(cy)-ri)
	y1 := min(waveH-2, int(cy)+ri)
	invR := float32(math.Pi) / radius
	r2 := radius * radius

	for y := y0; y <= y1; y++ {
		dy := float32(y) - cy
		dy2 := dy * dy
		row := y * waveW
		for x := x0; x <= x1; x++ {
			dx := float32(x) - cx
			d2 := dx*dx + dy2
			if d2 >= r2 {
				continue
			}
			d := float32(math.Sqrt(float64(d2)))
			falloff := 0.5 * (1 + float32(math.Cos(float64(d*invR))))
			idx := row + x
			val := w.curr[idx] + strength*falloff
			if val > waveMaxRange {
				val = waveMaxRange
			} else if val < -waveMaxRange {
				val = -waveMaxRange
			}
			w.curr[idx] = val
		}
	}
	if a := float32(math.Abs(float64(strength))); a > w.energy {
		w.energy = a
	}
	w.dirty = true
}

// BreathePulse injects a wide, low-frequency concentric ring swell centered at
// (u, v) for Swell's Reset / Breathe sanctuary mode without harsh splash ringing.
func (w *waveField) BreathePulse(u, v, ringRadius, ringWidth, strength float32) {
	if ringWidth < 2.0 {
		ringWidth = 2.0
	}
	cx := u * float32(waveW-1)
	cy := v * float32(waveH-1)
	outer := int(math.Ceil(float64(ringRadius + ringWidth))) + 1
	x0 := max(1, int(cx)-outer)
	x1 := min(waveW-2, int(cx)+outer)
	y0 := max(1, int(cy)-outer)
	y1 := min(waveH-2, int(cy)+outer)
	invW := float32(math.Pi) / ringWidth

	for y := y0; y <= y1; y++ {
		dy := float32(y) - cy
		dy2 := dy * dy
		row := y * waveW
		for x := x0; x <= x1; x++ {
			dx := float32(x) - cx
			d := float32(math.Sqrt(float64(dx*dx + dy2)))
			delta := float32(math.Abs(float64(d - ringRadius)))
			if delta >= ringWidth {
				continue
			}
			falloff := 0.5 * (1 + float32(math.Cos(float64(delta*invW))))
			idx := row + x
			val := w.curr[idx] + strength*falloff
			if val > waveMaxRange {
				val = waveMaxRange
			} else if val < -waveMaxRange {
				val = -waveMaxRange
			}
			w.curr[idx] = val
		}
	}
	if a := float32(math.Abs(float64(strength))); a > w.energy {
		w.energy = a
	}
	w.dirty = true
}

// Stroke injects a continuous capsule splat between (u0, v0) and (u1, v1) so fast
// pointer drags leave an unbroken liquid wake instead of dotted beads.
func (w *waveField) Stroke(u0, v0, u1, v1, radius, strength float32) {
	if radius < 1.2 {
		radius = 1.2
	}
	ax, ay := u0*float32(waveW-1), v0*float32(waveH-1)
	bx, by := u1*float32(waveW-1), v1*float32(waveH-1)
	abx, aby := bx-ax, by-ay
	abLenSq := abx*abx + aby*aby
	if abLenSq < 1e-4 {
		w.Drop(u1, v1, radius, strength)
		return
	}
	ri := int(math.Ceil(float64(radius))) + 1
	minX := max(1, int(math.Floor(float64(min(ax, bx))))-ri)
	maxX := min(waveW-2, int(math.Ceil(float64(max(ax, bx))))+ri)
	minY := max(1, int(math.Floor(float64(min(ay, by))))-ri)
	maxY := min(waveH-2, int(math.Ceil(float64(max(ay, by))))+ri)

	invR := float32(math.Pi) / radius
	r2 := radius * radius
	for y := minY; y <= maxY; y++ {
		py := float32(y) - ay
		row := y * waveW
		for x := minX; x <= maxX; x++ {
			px := float32(x) - ax
			t := (px*abx + py*aby) / abLenSq
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			dx := px - abx*t
			dy := py - aby*t
			d2 := dx*dx + dy*dy
			if d2 >= r2 {
				continue
			}
			d := float32(math.Sqrt(float64(d2)))
			falloff := 0.5 * (1 + float32(math.Cos(float64(d*invR))))
			idx := row + x
			val := w.curr[idx] + strength*falloff
			if val > waveMaxRange {
				val = waveMaxRange
			} else if val < -waveMaxRange {
				val = -waveMaxRange
			}
			w.curr[idx] = val
		}
	}
	if a := float32(math.Abs(float64(strength))); a > w.energy {
		w.energy = a
	}
	w.dirty = true
}

// Advance integrates the wave equation using a fixed 1/60s accumulator so 60Hz,
// 120Hz ProMotion, and offline renders advance at identical physical speed.
func (w *waveField) Advance(dt float64) bool {
	if dt > 0.1 {
		dt = 0.1
	}
	if dt < 0 {
		dt = 0
	}
	if !w.Active() && !w.dirty {
		w.accum = 0
		return false
	}
	w.accum += dt
	stepped := false
	for steps := 0; w.accum >= waveFixedDT && steps < 4; steps++ {
		w.accum -= waveFixedDT
		w.stepOnce()
		stepped = true
	}
	return stepped || w.dirty
}

func (w *waveField) stepOnce() {
	curr := w.curr
	prev := w.prev
	next := w.next
	var maxAbs float32

	// 9-point isotropic Laplacian (weights: 0.2 axial, 0.05 diagonal) avoids
	// diamond-shaped anisotropy when crisp ripples expand across the card.
	for y := 1; y < waveH-1; y++ {
		row := y * waveW
		up := row - waveW
		dn := row + waveW
		for x := 1; x < waveW-1; x++ {
			i := row + x
			lap := 0.2*(curr[i-1]+curr[i+1]+curr[up+x]+curr[dn+x]) +
				0.05*(curr[up+x-1]+curr[up+x+1]+curr[dn+x-1]+curr[dn+x+1]) -
				curr[i]
			// Blend a touch of velocity-proportional viscosity (lap of curr - prev) to kill
			// thin crunchy grid-scale ringing while preserving broad, glossy wave swells.
			prevLap := 0.2*(prev[i-1]+prev[i+1]+prev[up+x]+prev[dn+x]) +
				0.05*(prev[up+x-1]+prev[up+x+1]+prev[dn+x-1]+prev[dn+x+1]) -
				prev[i]
			h := (2*curr[i] - prev[i] + waveSpeedSq*4*lap + waveViscosity*4*(lap-prevLap)) * waveDamping
			if h > waveMaxRange {
				h = waveMaxRange
			} else if h < -waveMaxRange {
				h = -waveMaxRange
			}
			next[i] = h
			if h > maxAbs {
				maxAbs = h
			} else if -h > maxAbs {
				maxAbs = -h
			}
		}
	}

	// Neumann reflective boundaries: waves bounce cleanly off the thick glass edge.
	lastRow := (waveH - 1) * waveW
	prevRow := (waveH - 2) * waveW
	for x := 1; x < waveW-1; x++ {
		next[x] = next[waveW+x] * 0.96
		next[lastRow+x] = next[prevRow+x] * 0.96
	}
	for y := 0; y < waveH; y++ {
		row := y * waveW
		next[row] = next[row+1] * 0.96
		next[row+waveW-1] = next[row+waveW-2] * 0.96
	}

	w.prev, w.curr, w.next = curr, next, prev
	w.energy = maxAbs
	if maxAbs <= waveSleepEps {
		clear(w.prev)
		clear(w.curr)
		clear(w.next)
		w.energy = 0
	}
	w.dirty = true
}

// Upload packs the current wave state into the alternating RGBA buffer and
// signals the GPU bitmap to refresh when changed.
func (w *waveField) Upload() {
	if !w.dirty {
		return
	}
	w.bufIdx ^= 1
	img := w.imgs[w.bufIdx]
	w.pack(img)
	w.bmp.Update(img)
	w.dirty = false
}

func (w *waveField) pack(img *image.RGBA) {
	pix := img.Pix
	curr := w.curr
	const scale = 65535.0 / (2.0 * waveMaxRange)
	for i, h := range curr {
		u := int((h + waveMaxRange) * scale)
		if u < 0 {
			u = 0
		} else if u > 65535 {
			u = 65535
		}
		o := i * 4
		pix[o+0] = uint8(u >> 8)
		pix[o+1] = uint8(u & 0xff)
		// Store quick clamped 8-bit centered height in B (unused by high-precision path).
		pix[o+2] = pix[o+0]
		// A=255 prevents any premultiplied-alpha alteration of R/G/B bytes.
		pix[o+3] = 255
	}
}
