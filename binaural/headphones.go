// Package binaural renders mono PCM for headphones. It provides a simple
// spherical-head approximation and a renderer for supplied impulse responses.
package binaural

import (
	"errors"
	"math"

	"github.com/trogonengine/audio3d"
)

// ErrRate indicates a sample rate outside the supported range of 8–384 kHz.
var ErrRate = errors.New("binaural: invalid sample rate")

const radius = 0.0875 // metres
const speed = 343.0   // metres per second

type ear struct {
	delay, shadow, gain float64
}

// Headphones uses a fractional delay and a low-pass shelf at the far ear.
// Its spherical head is symmetric front-to-back. For direction-specific
// pinna cues use Measured with your own impulse responses.
type Headphones struct {
	history     []float32
	cursor      int
	scale, pole float64
	filter      [2]float64
	ears        [2]ear
	ready       bool
}

var _ audio3d.Renderer = (*Headphones)(nil)

// New constructs a renderer at the PCM sample rate. Use one per voice.
func New(rate int) (*Headphones, error) {
	if rate < 8000 || rate > 384000 {
		return nil, ErrRate
	}
	scale := radius * float64(rate) / speed
	return &Headphones{
		history: make([]float32, int(math.Ceil(scale*(math.Pi/2+1)))+2),
		scale:   scale, pole: math.Exp(-2 * math.Pi * 1600 / float64(rate)),
	}, nil
}

// Channels returns two, left first.
func (*Headphones) Channels() int { return 2 }

// TailFrames bounds the delay plus the filter decay to below -100 dB.
func (h *Headphones) TailFrames() int { return len(h.history) + int(math.Ceil(-12/math.Log(h.pole))) }

// Reset clears delayed samples and interpolation history.
func (h *Headphones) Reset() {
	clear(h.history)
	h.cursor = 0
	h.filter = [2]float64{}
	h.ready = false
}

// Woodworth's spherical-head model uses the lateral angle. A positive
// azimuth places the emitter on the right, delaying the left ear.
func (h *Headphones) targets(c audio3d.Cue) [2]ear {
	lateral := math.Sin(c.Azimuth) * math.Cos(c.Elevation)
	delay := h.scale * (math.Asin(lateral) + lateral)
	return [2]ear{
		{delay: max(0., delay), shadow: max(0., lateral), gain: c.Gain},
		{delay: max(0., -delay), shadow: max(0., -lateral), gain: c.Gain},
	}
}

// Mix adds interleaved stereo. Changes of direction and amplitude are
// interpolated across the block. No temporary per-block buffers are needed.
func (h *Headphones) Mix(dst, mono []float32, c audio3d.Cue) error {
	if len(dst)%2 != 0 || len(dst)/2 != len(mono) {
		return audio3d.ErrBuffer
	}
	if !c.Valid() {
		return audio3d.ErrCue
	}
	if len(mono) == 0 {
		return nil
	}
	target := h.targets(c)
	if !h.ready {
		h.ears = target
		h.ready = true
	}
	for i, x := range mono {
		h.history[h.cursor] = x
		t := float64(i+1) / float64(len(mono))
		for ch, a := range h.ears {
			b := target[ch]
			d := a.delay + (b.delay-a.delay)*t
			v := h.delayed(d)
			shadow := a.shadow + (b.shadow-a.shadow)*t
			gain := a.gain + (b.gain-a.gain)*t
			h.filter[ch] = h.pole*h.filter[ch] + (1-h.pole)*v
			// Blend in the low-passed signal off axis. The shelf and broadband
			// reduction are approximations, not a measured listener response.
			v += .75 * shadow * (h.filter[ch] - v)
			dst[2*i+ch] += float32(gain * (1 - .12*shadow) * v)
		}
		h.cursor = (h.cursor + 1) % len(h.history)
	}
	h.ears = target
	return nil
}

func (h *Headphones) delayed(delay float64) float64 {
	offset := int(delay)
	i := h.cursor - offset
	if i < 0 {
		i += len(h.history)
	}
	j := i - 1
	if j < 0 {
		j += len(h.history)
	}
	x := float64(h.history[i])
	return x + (float64(h.history[j])-x)*(delay-float64(offset))
}
