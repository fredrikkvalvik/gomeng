package soundfile

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// wav is a file whose frames are there as they are.
type wav struct {
	samples []byte
	perSec  int
	stereo  bool
	bytes   int // of a sample: 1 or 2
}

// openWAV finds the samples in a file. It has chunks, each with a name of four letters and
// its length: "fmt " says how the samples are written, and "data" has them.
func openWAV(data []byte) (*wav, error) {
	if len(data) < 12 || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return nil, errors.New("this is not a WAV file")
	}
	var w *wav
	for rest := data[12:]; len(rest) >= 8; {
		name, length := string(rest[:4]), int64(binary.LittleEndian.Uint32(rest[4:]))
		rest = rest[8:]
		chunk := rest[:min(length, int64(len(rest)))]
		switch name {
		case "fmt ":
			var err error
			if w, err = readFormat(chunk); err != nil {
				return nil, err
			}
		case "data":
			if w == nil {
				return nil, errors.New("the WAV file does not say how its samples are written")
			}
			w.samples = chunk
			return w, nil
		}
		rest = rest[min(length+length%2, int64(len(rest))):] // a chunk has an even length
	}
	return nil, errors.New("the WAV file has no samples")
}

func readFormat(chunk []byte) (*wav, error) {
	if len(chunk) < 16 {
		return nil, errors.New("the WAV file is cut off")
	}
	kind, channels := binary.LittleEndian.Uint16(chunk), binary.LittleEndian.Uint16(chunk[2:])
	rate, bits := binary.LittleEndian.Uint32(chunk[4:]), binary.LittleEndian.Uint16(chunk[14:])
	switch {
	case kind != 1:
		return nil, errors.New("the WAV file is compressed or has fractions; only PCM works")
	case channels != 1 && channels != 2:
		return nil, fmt.Errorf("the WAV file has %d channels; only 1 and 2 work", channels)
	case bits != 8 && bits != 16:
		return nil, fmt.Errorf("the WAV file has samples of %d bits; only 8 and 16 work", bits)
	case rate == 0 || rate > 1<<20:
		return nil, fmt.Errorf("the WAV file has %d samples a second", rate)
	}
	return &wav{perSec: int(rate), stereo: channels == 2, bytes: int(bits / 8)}, nil
}

func (w *wav) rate() int { return w.perSec }

func (w *wav) frameBytes() int64 {
	if w.stereo {
		return int64(2 * w.bytes)
	}
	return int64(w.bytes)
}

func (w *wav) length() int64 { return int64(len(w.samples)) / w.frameBytes() }

func (w *wav) read(from int64, into []frame) error {
	for i := range into {
		at := w.samples[(from+int64(i))*w.frameBytes():]
		into[i][0] = w.sample(at)
		into[i][1] = into[i][0]
		if w.stereo {
			into[i][1] = w.sample(at[w.bytes:])
		}
	}
	return nil
}

func (w *wav) sample(at []byte) int16 {
	if w.bytes == 1 {
		return int16(int(at[0])*0x101 - 1<<15) // 0 to 255, with silence in the middle
	}
	return int16(binary.LittleEndian.Uint16(at))
}
