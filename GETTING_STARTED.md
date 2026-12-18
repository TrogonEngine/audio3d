# Get started with Trogon Audio3D

Turn mono sounds into stereo, [headphone](binaural) or [surround](surround) audio that follows a position in the world. Your program handles decoding, sample rates and playback.

[Documentation](https://trogonengine.github.io/docs/audio3d/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/audio3d@latest
```

Needs Go 1.25 or later.

## Place a sound

```go
headphones, err := binaural.New(48000)
listener := audio3d.Listener{}
cue, err := listener.Locate(audio3d.Point{Position: audio3d.Vec3{X: 3, Z: -4}, Gain: 0.8})

voice, err := audio3d.NewVoice(footsteps, headphones, cue) // footsteps is your mono audio3d.Reader
mix := make([]float32, 2*512)                              // 512 interleaved stereo frames
n, err := voice.ReadFloat32s(mix)
```

- Positions use metres and angles use radians. Zero gain is silent. See [positioning](positioning.md).
- Give each emitter its own renderer, and call `SetCue` as it moves.
- For a moving source, put a [DopplerReader](doppler.md) before the renderer.
- To mix by hand, clear the interleaved buffer once, mix every voice, then limit the output.

The [playback test](playback_test.go) runs the whole path.

## Test

```sh
go test ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

[MIT](LICENSE).
