package binaural

import (
	"errors"
	"math"

	"github.com/trogonengine/audio3d"
)

// Response is a directional pair of time-domain head-related impulse
// responses (HRIRs). Angles use audio3d.Cue conventions. Responses must
// already use the playback sample rate and include any desired ear delays.
type Response struct {
	Azimuth, Elevation float64
	Left, Right        []float32
}

// ErrResponse indicates an empty, malformed or oversized impulse bank.
var ErrResponse = errors.New("binaural: invalid impulse response bank")

type direction [3]float64

func unit(az, el float64) direction {
	s, c := math.Sincos(az)
	y, r := math.Sincos(el)
	return direction{s * r, y, c * r}
}

type filter struct {
	vector      direction
	left, right []float32
}

// Measured convolves the mono history with the nearest measured direction.
// Moving between directions crossfades both responses over one Mix block.
type Measured struct {
	bank          []filter
	history       []float32
	cursor, prior int
	gain          float64
}

var _ audio3d.Renderer = (*Measured)(nil)

// NewMeasured copies a caller-supplied bank of 1–4096 responses. Each pair
// must contain equal-length, finite channels of 1–512 taps. No response
// data is bundled. The first entry wins angular ties.
func NewMeasured(responses []Response) (*Measured, error) {
	if len(responses) == 0 || len(responses) > 4096 {
		return nil, ErrResponse
	}
	h := &Measured{bank: make([]filter, len(responses)), prior: -1}
	size := 0
	for i, r := range responses {
		cue := audio3d.Cue{Azimuth: r.Azimuth, Elevation: r.Elevation}
		if !cue.Valid() || len(r.Left) == 0 || len(r.Left) != len(r.Right) || len(r.Left) > 512 {
			return nil, ErrResponse
		}
		for k, x := range r.Left {
			if !(math.Abs(float64(x)) <= math.MaxFloat32 && math.Abs(float64(r.Right[k])) <= math.MaxFloat32) {
				return nil, ErrResponse
			}
		}
		h.bank[i] = filter{unit(r.Azimuth, r.Elevation), append([]float32(nil), r.Left...), append([]float32(nil), r.Right...)}
		size = max(size, len(r.Left))
	}
	h.history = make([]float32, size)
	return h, nil
}

// Channels returns two, left first.
func (*Measured) Channels() int { return 2 }

// TailFrames returns the number of silent input frames needed to drain history.
func (h *Measured) TailFrames() int { return len(h.history) - 1 }

// Reset clears sample and direction history for a new voice.
func (h *Measured) Reset() {
	clear(h.history)
	h.cursor = 0
	h.prior = -1
	h.gain = 0
}

func (h *Measured) nearest(c audio3d.Cue) int {
	dir := unit(c.Azimuth, c.Elevation)
	high := -2.
	best := 0
	for i := range h.bank {
		v := h.bank[i].vector
		if dot := v[0]*dir[0] + v[1]*dir[1] + v[2]*dir[2]; dot > high {
			best, high = i, dot
		}
	}
	return best
}

func (h *Measured) convolve(index int) (float64, float64) {
	f := &h.bank[index]
	var l, r float64
	pos := h.cursor
	for i := range f.left {
		value := float64(h.history[pos])
		l += value * float64(f.left[i])
		r += value * float64(f.right[i])
		pos--
		if pos < 0 {
			pos = len(h.history) - 1
		}
	}
	return l, r
}

// Mix adds the filtered signal, applying the cue's amplitude after convolution.
func (h *Measured) Mix(dst, mono []float32, c audio3d.Cue) error {
	if len(dst)%2 != 0 || len(dst)/2 != len(mono) {
		return audio3d.ErrBuffer
	}
	if !c.Valid() {
		return audio3d.ErrCue
	}
	if len(mono) == 0 {
		return nil
	}
	next := h.nearest(c)
	if h.prior < 0 {
		h.prior, h.gain = next, c.Gain
	}
	for i, x := range mono {
		h.history[h.cursor] = x
		t := float64(i+1) / float64(len(mono))
		l, r := h.convolve(next)
		if h.prior != next {
			a, b := h.convolve(h.prior)
			l = a + (l-a)*t
			r = b + (r-b)*t
		}
		gain := h.gain + (c.Gain-h.gain)*t
		dst[i*2] += float32(l * gain)
		dst[i*2+1] += float32(r * gain)
		h.cursor = (h.cursor + 1) % len(h.history)
	}
	h.prior, h.gain = next, c.Gain
	return nil
}
