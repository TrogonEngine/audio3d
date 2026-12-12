# Speaker rendering

Create a panner with `surround.New(surround.Surround714)`. Call Mix once per
voice with a mono block, an interleaved destination of the matching frame count
and a listener-relative cue. Call Reset before recycling a voice.

| Preset | Interleaved channels | Bed azimuths in degrees |
|---|---|---|
| Quad | FL FR BL BR | ±45, ±135 |
| Surround51 | FL FR FC LFE SL SR | ±30, 0, ±110 |
| Surround71 | FL FR FC LFE BL BR SL SR | ±30, 0, ±150, ±90 |
| Surround714 | 7.1 followed by TFL TFR TBL TBR | 7.1 plus four heights at ±45 and ±135 |

These are explicit output conventions. Check Channel against your device and
remap if necessary. For example, compare the 7.1 bed with the
[Windows channel mask](https://learn.microsoft.com/en-us/windows-hardware/drivers/audio/channel-mask).
The library never sends an unfiltered full-range source to LFE.

The two nearest bracketing speakers use equal-power panning. The height layer
is at 45 degrees elevation. Above it, the top channels converge to equal gains
at the zenith. Negative elevation stays on the bed. Layouts without heights
ignore elevation. Interpolation between blocks smooths changes. The constant
power guarantee applies to steady directions.

The output is discrete PCM. Your host is responsible for device negotiation,
physical speaker calibration, bass management and any encoding.
