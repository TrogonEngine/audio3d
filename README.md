# audio3d

A small, device-independent Go module for 3D sound. It accepts mono PCM and
adds interleaved float32 samples to a shared output buffer. Use a playback
library such as [gogpu/audio](https://github.com/gogpu/audio) to send the
mix to a device.

This initial revision defines the shared rendering contract. Point sources,
headphone rendering and speaker layouts are reviewed separately.

## Coordinates and buffers

- Angles are in radians. Zero is in front of the listener. Positive azimuth
  turns right. Positive elevation points up.
- Gain is a linear amplitude. The zero value is silent.
- Each renderer belongs to one voice. Clear the output once, mix all voices
  into it, then limit or clamp the final sum before playback.
- The host owns decoding, resampling, world geometry and device lifetime.
  A renderer does not need an audio server or a window.

## Development

Use Go 1.25 or newer. The module has no external runtime dependencies.

```sh
go test ./...
go test -race ./...
go vet ./...
```
