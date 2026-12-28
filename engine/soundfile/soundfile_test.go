package soundfile

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wavOf returns a WAV file.
func wavOf(rate, channels, bits int, samples []byte) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF\x00\x00\x00\x00WAVE")
	b.WriteString("LIST\x03\x00\x00\x00odd\x00") // with a byte to make it even
	b.WriteString("fmt \x10\x00\x00\x00")
	for _, v := range []any{uint16(1), uint16(channels), uint32(rate), uint32(rate * channels * bits / 8), uint16(channels * bits / 8), uint16(bits)} {
		_ = binary.Write(&b, binary.LittleEndian, v)
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(samples)))
	b.Write(samples)
	return b.Bytes()
}

// tone returns a sine wave of 16 bits.
func tone(rate, count int) (samples []byte) {
	for i := range count {
		samples = binary.LittleEndian.AppendUint16(samples, uint16(wave(rate, float64(i))))
	}
	return samples
}

func wave(rate int, at float64) int16 {
	return int16(8000 * math.Sin(2*math.Pi*440*at/float64(rate)))
}

func frames(t *testing.T, s io.Reader) (all []frame) {
	t.Helper()
	data, err := io.ReadAll(s)
	require.NoError(t, err)
	require.Zero(t, len(data)%FrameBytes)
	for i := 0; i < len(data); i += FrameBytes {
		all = append(all, frame{int16(binary.LittleEndian.Uint16(data[i:])), int16(binary.LittleEndian.Uint16(data[i+2:]))})
	}
	return all
}

func TestWAV(t *testing.T) {
	s, err := Open("a.WAV", wavOf(48000, 2, 16, []byte{1, 0, 2, 0, 0xff, 0xff, 0, 0x80}), 48000)
	require.NoError(t, err)
	assert.EqualValues(t, 8, s.Length())
	assert.Equal(t, []frame{{1, 2}, {-1, math.MinInt16}}, frames(t, s))

	s, err = Open("a.wav", wavOf(48000, 1, 8, []byte{0, 128, 255}), 48000)
	require.NoError(t, err)
	assert.Equal(t, []frame{{math.MinInt16, math.MinInt16}, {128, 128}, {math.MaxInt16, math.MaxInt16}}, frames(t, s))
}

// A tone stays the same tone at another rate, also where one block follows another.
func TestRates(t *testing.T) {
	for _, rate := range []int{16000, 22050, 44100, 96000} {
		s, err := Open("a.wav", wavOf(rate, 1, 16, tone(rate, rate)), 48000)
		require.NoError(t, err)
		all := frames(t, s)
		require.Len(t, all, 48000)
		for i := 100; i < len(all)-100; i++ {
			require.InDelta(t, wave(48000, float64(i)), all[i][0], 90, "%d a second, frame %d", rate, i)
		}
	}
}

func TestSeek(t *testing.T) {
	s, err := Open("a.wav", wavOf(22050, 1, 16, tone(22050, 22050)), 48000)
	require.NoError(t, err)
	all := frames(t, s)
	at, err := s.Seek(30000*FrameBytes+1, io.SeekStart)
	require.NoError(t, err)
	assert.EqualValues(t, 30000*FrameBytes, at, "the start of a frame")
	assert.Equal(t, all[30000:], frames(t, s))
	_, err = s.Seek(-2*FrameBytes, io.SeekEnd)
	require.NoError(t, err)
	assert.Len(t, frames(t, s), 2)
	_, err = s.Seek(-1, io.SeekStart)
	assert.Error(t, err)
}

func TestBrokenFiles(t *testing.T) {
	good := wavOf(48000, 1, 16, tone(48000, 10))
	for name, data := range map[string][]byte{
		"a.mp3": good, "empty.wav": nil, "cut.wav": good[:30], "a.ogg": good,
		"three.wav": wavOf(48000, 3, 16, nil), "deep.wav": wavOf(48000, 1, 24, nil), "none.wav": wavOf(0, 1, 16, nil),
	} {
		_, err := Open(name, data, 48000)
		assert.Error(t, err, name)
	}
}
