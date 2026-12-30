package engine

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"math"
	"slices"
	"time"

	"github.com/ebitengine/oto/v3"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/soundfile"
)

const (
	sampleRate = 48000
	// buffered is how much is ready to be heard. With less there are gaps when the
	// computer is busy, and with more it takes longer before a change is heard.
	buffered = 100 * time.Millisecond
	// longFile is how many seconds a file must have to be decoded while it plays.
	longFile = 5
)

// sounds lets the sounds be heard that the systems of a game list. What plays, and how loud,
// is up to them.
type sounds struct {
	audible bool // it uses the computer's sound; if not, it only follows
	// device is nil until something is to be heard.
	device *oto.Context

	source fs.FS // the files of the game
	files  map[api.SoundRef]soundFile
	voices []*voice  // as in the last list
	loops  *output   // all that loop, so that they stay in time; nil until there is one
	last   []*output // of voices that are over, but the end of them is still to be heard
	paused bool      // by the editor
}

// soundFile is a file that has been read.
type soundFile struct {
	data    []byte  // as in the file
	decoded []byte  // nil if it is long, or has not been played yet
	seconds float64 // how long it is
}

// voice is one that plays.
type voice struct {
	api.Voice
	tape *tape   // nil if nothing is audible
	own  *output // nil for a loop
}

// output is a mixer that is heard.
type output struct {
	*mixer
	player *oto.Player // it ends when nothing has it any more
}

func newSounds(source fs.FS) *sounds {
	return &sounds{source: source, files: map[api.SoundRef]soundFile{}}
}

// hear plays what the systems say is to be heard now. Previews do not call it, so they are
// silent.
func (g *game) hear() {
	var wanted []api.Voice
	each(g, func(s speaker) { wanted = append(wanted, s.Sounds()...) })
	for _, err := range g.sounds.follow(wanted) {
		g.failOnce("sound not played", err)
	}
}

// audioPart is what packages can ask about sounds.
type audioPart struct{ game *game }

func (p audioPart) Length(file api.SoundRef) (seconds float64, ok bool) {
	if !file.IsSet() {
		return 0, false
	}
	if err := p.game.sounds.load(file); err != nil {
		p.game.failOnce("sound not played", err)
		return 0, false
	}
	return p.game.sounds.files[file].seconds, true
}

// load makes sure that a file is there and is a sound. An empty path has not
// been chosen yet.
func (s *sounds) load(path api.SoundRef) error {
	if _, ok := s.files[path]; ok || !path.IsSet() {
		return nil
	}
	data, err := fs.ReadFile(s.source, path.String())
	if err != nil {
		return fmt.Errorf("load sound: %w", err)
	}
	decoded, err := decode(path, data)
	if err != nil {
		return err
	}
	if decoded.Length() < frameBytes {
		return fmt.Errorf("load sound %s: there is nothing in it", path)
	}
	s.files[path] = soundFile{data: data, seconds: float64(decoded.Length()/frameBytes) / sampleRate}
	return nil
}

// decode opens a file whose frames are read while it plays.
func decode(path api.SoundRef, data []byte) (*soundfile.Stream, error) {
	s, err := soundfile.Open(path.String(), data, sampleRate)
	if err != nil {
		return nil, fmt.Errorf("load sound %s: %w", path, err)
	}
	return s, nil
}

// check says what is wrong with a voice in a list.
func (s *sounds) check(v api.Voice) error {
	if err := s.load(v.File); err != nil {
		return err
	}
	if slices.ContainsFunc(s.voices, func(other *voice) bool { return other.ID == v.ID }) {
		return fmt.Errorf("%s: another voice has the ID %q", v.File, v.ID)
	}
	seconds := s.files[v.File].seconds
	for _, field := range []struct {
		name               string
		value, least, most float64
	}{
		{"Volume", v.Volume, 0, 1},
		{"Pitch", v.Pitch, 0.25, 4},
		{"Pan", v.Pan, -1, 1},
		{"At", v.At, 0, seconds},
		{"LoopFrom", v.LoopFrom, 0, seconds},
	} {
		if !(field.value >= field.least && field.value <= field.most) { // also if it is not a number
			return fmt.Errorf("%s: the %s of a voice must be from %v to %v, but is %v", v.File, field.name, field.least, field.most, field.value)
		}
	}
	if v.Loop && frameAt(v.LoopFrom) >= frameAt(seconds) {
		return fmt.Errorf("%s: the LoopFrom of a voice is the end of the file", v.File)
	}
	return nil
}

func frameAt(seconds float64) int64 { return int64(math.Round(seconds * sampleRate)) }

// follow makes a list what is heard. It returns what has gone wrong.
func (s *sounds) follow(wanted []api.Voice) (problems []error) {
	fail := func(err error) {
		if err != nil {
			problems = append(problems, err)
		}
	}
	if s.audible && s.device != nil {
		if err := s.device.Err(); err != nil {
			s.audible = false
			fail(fmt.Errorf("the game is silent: %w", err))
		}
	}
	if !s.paused {
		s.last = slices.DeleteFunc(s.last, func(o *output) bool { return !o.player.IsPlaying() })
	}
	before := s.voices
	s.voices = nil
	for _, w := range wanted {
		if !w.File.IsSet() {
			continue
		}
		if err := s.check(w); err != nil {
			fail(err)
			continue
		}
		i := slices.IndexFunc(before, func(v *voice) bool {
			return v.ID == w.ID && v.File == w.File && v.Loop == w.Loop && v.LoopFrom == w.LoopFrom
		})
		if i >= 0 {
			before[i].Voice = w
			s.voices = append(s.voices, before[i])
			before = slices.Delete(before, i, i+1)
			continue
		}
		v := &voice{Voice: w}
		fail(s.begin(v))
		s.voices = append(s.voices, v) // also if it failed, or it would try again all the time
	}
	for _, v := range before {
		s.end(v)
	}
	var loops []track
	for _, v := range s.voices {
		switch {
		case v.tape == nil:
		case v.own != nil:
			fail(v.own.problem())
			v.own.set([]track{v.track()})
		default:
			loops = append(loops, v.track())
		}
	}
	if s.loops != nil {
		fail(s.loops.problem())
		s.loops.set(loops)
	} else if len(loops) > 0 {
		var err error
		s.loops, err = s.open(&mixer{wanted: loops})
		fail(err)
	}
	return problems
}

// begin gets a voice ready, from the place it is at. Loops are heard together with all others
// that begin in the same list.
func (s *sounds) begin(v *voice) error {
	if !s.audible {
		return nil
	}
	src, err := s.decoded(v.File)
	if err != nil {
		return err
	}
	if v.tape, err = newTape(src, frameAt(v.At), v.Loop, frameAt(v.LoopFrom)); err != nil {
		return fmt.Errorf("play %s: %w", v.File, err)
	}
	if !v.Loop {
		v.own, err = s.open(&mixer{ends: true, wanted: []track{v.track()}})
	}
	return err
}

// end stops a voice that is no longer in the list, unless it was at its end: what is heard is
// a little behind the list.
func (s *sounds) end(v *voice) {
	if v.own == nil {
		return
	}
	if v.At < s.files[v.File].seconds-buffered.Seconds()*v.Pitch {
		v.own.set(nil)
	}
	s.last = append(s.last, v.own)
}

// decoded returns the decoded file, for one voice.
func (s *sounds) decoded(path api.SoundRef) (io.ReadSeeker, error) {
	file := s.files[path]
	if file.decoded == nil {
		decoded, err := decode(path, file.data)
		if err != nil || file.seconds >= longFile {
			return decoded, err
		}
		if file.decoded, err = io.ReadAll(decoded); err != nil {
			return nil, fmt.Errorf("load sound %s: %w", path, err)
		}
		s.files[path] = file
	}
	return bytes.NewReader(file.decoded), nil
}

// open lets a mixer be heard. Only a game that has sounds needs a device, and it takes a
// moment until that can say that there is none.
func (s *sounds) open(m *mixer) (*output, error) {
	if s.device == nil {
		device, _, err := oto.NewContext(&oto.NewContextOptions{SampleRate: sampleRate, ChannelCount: 2, Format: oto.FormatFloat32LE})
		if err != nil {
			s.audible = false
			return nil, fmt.Errorf("the game is silent: %w", err)
		}
		s.device = device
	}
	player := s.device.NewPlayer(m)
	player.SetBufferSize(int(buffered.Seconds()*sampleRate) * heardBytes)
	if !s.paused {
		player.Play()
	}
	return &output{m, player}, nil
}

// track returns what a mixer needs to know about a voice. In the middle both
// sides are as loud as in the file, and to one side only the other gets quieter.
func (v *voice) track() track {
	return track{v.tape, control{
		left:  v.Volume * min(1-v.Pan, 1),
		right: v.Volume * min(1+v.Pan, 1),
		pitch: v.Pitch,
		still: v.Held,
	}}
}

// outputs returns all that can be heard.
func (s *sounds) outputs() []*output {
	all := slices.Clone(s.last)
	if s.loops != nil {
		all = append(all, s.loops)
	}
	for _, v := range s.voices {
		if v.own != nil {
			all = append(all, v.own)
		}
	}
	return all
}

// pause silences everything, or lets it go on.
func (s *sounds) pause(paused bool) {
	if paused == s.paused {
		return
	}
	s.paused = paused
	for _, o := range s.outputs() {
		if paused {
			o.player.Pause()
		} else {
			o.player.Play()
		}
	}
}

// stop ends everything at once.
func (s *sounds) stop() {
	for _, o := range s.outputs() {
		o.player.Pause()
	}
	s.voices, s.loops, s.last = nil, nil, nil
}
