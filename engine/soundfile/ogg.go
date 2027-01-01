package soundfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/jfreymuth/oggvorbis"
)

// ogg is a compressed file, which is read best from the beginning to the end.
type ogg struct {
	reader *oggvorbis.Reader
	at     int64 // the frame that the reader gives next
}

func openOGG(data []byte) (*ogg, error) {
	r, err := oggvorbis.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if n := r.Channels(); n != 1 && n != 2 {
		return nil, fmt.Errorf("the OGG file has %d channels; only 1 and 2 work", n)
	}
	return &ogg{reader: r}, nil
}

func (o *ogg) rate() int     { return o.reader.SampleRate() }
func (o *ogg) length() int64 { return o.reader.Length() }

func (o *ogg) read(from int64, into []frame) error {
	if from != o.at {
		if err := o.reader.SetPosition(from); err != nil {
			return err
		}
		o.at = from
	}
	channels := o.reader.Channels()
	samples := make([]float32, len(into)*channels)
	n := 0
	for n < len(samples) {
		more, err := o.reader.Read(samples[n:])
		if n += more; errors.Is(err, io.EOF) {
			break // a file that is shorter than it says is silent at the end
		} else if err != nil {
			return err
		}
	}
	o.at += int64(n / channels)
	for i := range into {
		into[i][0] = sample(float64(samples[i*channels]) * math.MaxInt16)
		into[i][1] = sample(float64(samples[(i+1)*channels-1]) * math.MaxInt16)
	}
	return nil
}
