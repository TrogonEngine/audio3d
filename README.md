# Trogon Audio3D

Mix mono PCM into stereo, [headphones](binaural) or [surround speakers](surround) with Go 1.25+. The host handles decoding, sample rates and playback.

```sh
go get github.com/trogonengine/audio3d
```

1. Use [Listener.Locate](positioning.md) for direction and gain. Positions use metres, angles use radians and zero gain is silent.
2. Give each emitter its own renderer. For moving sources, insert a [DopplerReader](doppler.md) before it.
3. Connect the reader and renderer with `NewVoice` and update `SetCue` as positions change. For manual mixing, clear the interleaved float32 buffer once, mix all voices, then limit the output.

[Playback example](playback_test.go) · [License](LICENSE) · `go test ./...`

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
