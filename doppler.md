# Motion and pitch

Pass a mono source through a DopplerReader before positioning it. The source
and output use the same nominal sample rate. Prepare the reader and the voice
before starting the audio callback.

```go
listener := audio3d.Listener{}
point := audio3d.Point{Position: audio3d.Vec3{X: 10}, Gain: 1}
velocity := audio3d.Vec3{X: -20}
ratio, err := listener.Doppler(point, audio3d.Vec3{}, velocity, 0)
if err != nil {
    return err
}
moving, err := audio3d.NewDopplerReader(mono, ratio)
if err != nil {
    return err
}
cue, err := listener.Locate(point)
if err != nil {
    return err
}
voice, err := audio3d.NewVoice(moving, &audio3d.Stereo{}, cue)
if err != nil {
    return err
}
driver.SetSource(voice)
```

Update the positions and velocities on the control goroutine. Recompute
the ratio with Doppler and call moving.SetRatio. Update the spatial cue
separately with Locate and voice.SetCue. Use world-space velocities in
metres per second relative to the sound medium. For a unit vector from
listener to source, project each velocity onto that vector. The ratio is
(c + listener projection) / (c + source projection). Zero selects the default
sound speed of 343 m/s. The example raises a 440 Hz tone to about 467 Hz.

This model changes playback speed and duration. It treats coincident
points as stationary, limits each projection to ±0.99c and limits pitch
to one octave in either direction. It does not model propagation delay
or shock waves.

One audio goroutine reads each voice. A 128-sample ramp smooths ratio
changes across reads. A 32-tap windowed sinc uses 16 samples of lookahead
and lowers the cutoff as playback accelerates. Supply finite mono samples
in [-1, 1]. Filter overshoot is clipped to that range. The reader pulls
up to 256 samples per source read. Use a nonblocking, buffered source.
A zero count without an error ends playback with io.ErrNoProgress. EOF
or a source error accompanies the final valid output, with the remaining
buffer cleared. Construct a new reader to restart a source.
