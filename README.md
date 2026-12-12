# audio3d

A small, device-independent Go module for 3D sound. It accepts mono PCM and
adds interleaved float32 samples to a shared output buffer. Use a playback
library such as [gogpu/audio](https://github.com/gogpu/audio) to send the
mix to a device.

## Installation

Run `go get github.com/trogonengine/audio3d` in your module. Import the root package for positioning and Doppler, `github.com/trogonengine/audio3d/binaural` for headphones and `github.com/trogonengine/audio3d/surround` for speakers. The library has no dependency on the Trogon engine.

## Playback

1. Use [Listener.Locate](positioning.md) to compute a source's direction and distance gain. Positions are in metres.
2. For moving emitters, put a [DopplerReader](doppler.md) before the renderer. It accepts mono samples at the nominal output rate.
3. Choose Stereo, [headphones](binaural/README.md) or [discrete speakers](surround/README.md). Give each source its own renderer. The headphone model can also use measured responses you supply.
4. Use NewVoice to connect a mono Reader to one renderer, or call Mix for each active source in a shared output block. A Voice implements the float reader interface used by a playback driver.

```go
listener := audio3d.Listener{}
source := audio3d.Point{Position: audio3d.Vec3{X: 2, Z: -3}, Gain: 1}
cue, err := listener.Locate(source)
if err != nil {
    return err
}
ears, err := binaural.New(48000)
if err != nil {
    return err
}
voice, err := audio3d.NewVoice(mono, ears, cue)
if err != nil {
    return err
}
driver.SetSource(voice)
```

Here mono supplies 48 kHz float samples and driver is open for stereo at the same rate. Use SetCue when the listener or source moves. Device buffering, streaming decoders, room geometry, output limiting and bass management stay with the host.

[The integration test](playback_test.go) checks a complete moving-source path with two callback sizes, including end of input and headphone tail frames.

## Coordinates and buffers

- Angles are in radians. Zero is in front of the listener. Positive azimuth
  turns right. Positive elevation points up.
- Gain is a linear amplitude. The zero value is silent.
- Each renderer belongs to one voice. Clear the output once, mix all voices
  into it, then limit or clamp the final sum before playback.
- The host owns decoding, sample-rate conversion, world geometry and device lifetime.
  A renderer does not need an audio server or a window.

## Development

Use Go 1.25 or newer. The module has no external runtime dependencies.

```sh
go test ./...
go test -race ./...
go vet ./...
```
