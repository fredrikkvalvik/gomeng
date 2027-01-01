// Package player lets the user of the editor hear a sound file, without the game.
package player

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/ebitengine/oto/v3"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/soundfile"
)

const (
	sampleRate = 48000
	buffered   = 100 * time.Millisecond
)

// Player plays one file at a time. Use it from one goroutine.
type Player struct {
	device *oto.Context // nil until there is something to hear
	now    *oto.Player  // nil until then too
	file   paths.OnDisk // that now plays
}

// Play starts a file from its beginning, in place of what plays. If that is the same file,
// or none is given, it only stops.
func (p *Player) Play(file paths.OnDisk) error {
	stopped := p.Stop()
	if stopped == file || !file.IsSet() {
		return nil
	}
	data, err := os.ReadFile(string(file))
	if err != nil {
		return fmt.Errorf("play a sound: %w", err)
	}
	sound, err := soundfile.Open(string(file.Base()), data, sampleRate)
	if err != nil {
		return fmt.Errorf("play a sound: %w", err)
	}
	if p.device == nil {
		device, _, err := oto.NewContext(&oto.NewContextOptions{SampleRate: sampleRate, ChannelCount: 2, Format: oto.FormatSignedInt16LE})
		if err != nil {
			return errors.New("the editor cannot use the sound of this computer: " + err.Error())
		}
		p.device = device
	}
	p.now, p.file = p.device.NewPlayer(sound), file
	p.now.SetBufferSize(int(buffered.Seconds()*sampleRate) * soundfile.FrameBytes)
	p.now.Play()
	return nil
}

// Stop ends what plays, and returns its file. That is empty if nothing did.
func (p *Player) Stop() (file paths.OnDisk) {
	if p.now == nil {
		return paths.Nowhere
	}
	if p.now.IsPlaying() {
		file = p.file
	}
	p.now.Pause()
	p.now = nil // the device lets go of it
	return file
}
