package engine

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// counting returns a decoded file in which every frame says where it is: the left side
// counts up, and the right side is its negative.
func counting(frames int) []byte {
	var b []byte
	for i := range frames {
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(i)))
		b = binary.LittleEndian.AppendUint16(b, uint16(int16(-i)))
	}
	return b
}

func tapeOf(t *testing.T, frames, at int, loop bool, loopFrom int) *tape {
	t.Helper()
	made, err := newTape(bytes.NewReader(counting(frames)), int64(at), loop, int64(loopFrom))
	require.NoError(t, err)
	return made
}

var plain = control{left: 1, right: 1, pitch: 1}

// heard reads frames from a mixer, in the numbers of the file.
func heard(t *testing.T, m *mixer, frames int) (left, right []float64) {
	t.Helper()
	b := make([]byte, frames*heardBytes)
	n, err := m.Read(b)
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	require.NoError(t, err)
	require.Len(t, b, n)
	for i := 0; i < n; i += heardBytes {
		left = append(left, float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i:])))*(1<<15))
		right = append(right, float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i+4:])))*(1<<15))
	}
	return left, right
}

func TestASoundIsHeardAsInTheFile(t *testing.T) {
	m := &mixer{ends: true}
	m.set([]track{{tapeOf(t, 3000, 0, false, 0), plain}})
	left, right := heard(t, m, 2900)
	for i := range left {
		require.InDelta(t, i, left[i], 1e-3)
		require.InDelta(t, -i, right[i], 1e-3)
	}
	left, _ = heard(t, m, 200)
	assert.InDelta(t, 2999, left[99], 1e-3, "the last one")
	assert.Zero(t, left[100])
	left, _ = heard(t, m, 200)
	assert.Nil(t, left, "it is over")
}

func TestLoopWithAnIntro(t *testing.T) {
	m := &mixer{}
	m.set([]track{{tapeOf(t, 3000, 0, true, 1000), plain}})
	left, _ := heard(t, m, 6000)
	assert.InDelta(t, 2999, left[2999], 1e-3)
	assert.InDelta(t, 1000, left[3000], 1e-3)
	assert.InDelta(t, 2999, left[4999], 1e-3)
	assert.InDelta(t, 1000, left[5000], 1e-3)
}

func TestPitchAndPan(t *testing.T) {
	m := &mixer{}
	m.set([]track{{tapeOf(t, 30000, 0, true, 0), control{left: 1, right: 0.25, pitch: 1.5}}})
	left, right := heard(t, m, 1000)
	assert.InDelta(t, 1.5, left[1], 1e-3, "between two frames")
	assert.InDelta(t, 1498.5, left[999], 1e-2)
	assert.InDelta(t, -1498.5/4, right[999], 1e-2)

	m.wanted[0].pitch = 0.5
	left, _ = heard(t, m, 20000)
	biggest := 0.
	for i := range len(left) - 1 {
		biggest = max(biggest, math.Abs(left[i+1]-left[i]))
	}
	assert.Less(t, biggest, 1.51, "it does not jump")
	assert.InDelta(t, 0.5, left[19999]-left[19998], 1e-2)
}

// What starts in the same moment stays together, whatever happens to it, and
// however the computer reads.
func TestLayersStayTogether(t *testing.T) {
	one, two := tapeOf(t, 20000, 0, true, 0), tapeOf(t, 20000, 0, true, 0)
	m := &mixer{}
	say := func(still bool, quiet float64) {
		m.set([]track{{one, control{left: 1, pitch: 1, still: still}}, {two, control{right: quiet, pitch: 1, still: still}}})
	}
	for i, size := range []int{700, 1300, 64, 5000, 333, 4096, 12000} {
		say(i%3 == 1, 1/float64(i+1))
		heard(t, m, size)
		require.Equal(t, one.now, two.now)
		require.Equal(t, one.between, two.between)
	}
}

func TestStandingStillAndStopping(t *testing.T) {
	loud := func(left []float64) (last int) {
		for i, v := range left {
			if v != 0 {
				last = i
			}
		}
		return last
	}
	song := tapeOf(t, 30000, 5000, true, 0)
	m := &mixer{}
	m.set([]track{{song, plain}})
	left, _ := heard(t, m, 1000)
	assert.Less(t, left[1], 100., "it comes in without a click")
	assert.InDelta(t, 5999, left[999], 1e-2)

	still := plain
	still.still = true
	m.set([]track{{song, still}})
	left, _ = heard(t, m, 1000)
	assert.InDelta(t, rampFrames, loud(left), 2)
	place := song.now
	heard(t, m, 1000)
	assert.Equal(t, place, song.now, "it waits")

	m.set([]track{{song, plain}})
	heard(t, m, 1000)
	assert.Greater(t, song.now[0], place[0])
	m.set(nil)
	left, _ = heard(t, m, 1000)
	assert.InDelta(t, rampFrames, loud(left), 2)
	assert.Empty(t, func() []track { heard(t, m, 10); return m.playing }())
}

type brokenFile struct{ *bytes.Reader }

func (brokenFile) Read([]byte) (int, error) { return 0, errors.New("no more") }

func TestABrokenFileEnds(t *testing.T) {
	made, err := newTape(brokenFile{bytes.NewReader(nil)}, 0, true, 0)
	require.NoError(t, err)
	m := &mixer{}
	m.set([]track{{made, plain}})
	heard(t, m, 100)
	assert.ErrorContains(t, m.problem(), "no more")
	heard(t, m, 100)
	assert.NoError(t, m.problem(), "it is said once")
}

// Decoders can go to a place in a file, also when they change its sample rate.
func TestGoingToAPlaceInAFile(t *testing.T) {
	path := wavFile(t, "tone.wav", 22050, 22050, func(i int) int16 { return int16(8000 * math.Sin(float64(i)/20)) })
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	whole, err := decode(api.RefTo[api.SoundRef](path), data)
	require.NoError(t, err)
	all, err := io.ReadAll(whole)
	require.NoError(t, err)
	again, err := decode(api.RefTo[api.SoundRef](path), data)
	require.NoError(t, err)
	middle := int64(len(all) / 2 / frameBytes * frameBytes)
	_, err = again.Seek(middle, io.SeekStart)
	require.NoError(t, err)
	rest, err := io.ReadAll(again)
	require.NoError(t, err)
	assert.Equal(t, all[middle:], rest)
}
