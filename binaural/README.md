# Headphone rendering

Use one renderer per mono emitter. Pass angles in radians and a linear gain
through `audio3d.Cue`. Each call adds to a stereo float32 destination. Render
silent input for TailFrames after the last sample, then Reset before reuse.

## Analytical approximation

`binaural.New(48000)` uses a spherical head with radius 8.75 cm and a speed of
sound of 343 m/s. The [Woodworth model](https://pmc.ncbi.nlm.nih.gov/articles/PMC3985894/)
gives the relative ear delay. For lateral angle a, the delay in seconds is
`0.0875 / 343 * (a + sin(a))`. A fractional delay line supports nonintegral
delays. A low-pass shelf reduces high frequencies on the far side of the
head. Its coefficients are heuristic.

Left and right are distinguishable. Sources reflected front-to-back or
above-to-below can produce the same signal. This approximation cannot
reproduce an individual listener's pinna response.

## Directional impulse responses

`binaural.NewMeasured(responses)` accepts caller-provided left/right HRIRs
in the playback sample rate. Include interaural timing in the responses.
No measured assets are distributed. The renderer copies and validates
the pairs, selects the closest direction on the unit sphere, and crossfades
on a direction change. Direct convolution is intended for short responses.
A bank with several elevations and rear directions can encode cues that the
spherical model lacks.

The host is responsible for head pose, response licensing and resampling.
Neither renderer requires an OS spatial-audio API or a playback device.
