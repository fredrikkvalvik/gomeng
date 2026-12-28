// Package soundfile reads the files of sounds, WAV and OGG, while they play.
package soundfile

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"path"
	"strings"
)

// FrameBytes is how long a moment of a Stream is: the left and the right side, each with
// 16 bits, the low ones first.
const FrameBytes = 4

// frame is one moment of a file: the left and the right side.
type frame [2]int16

// file is a sound that can be read from any place.
type file interface {
	// length is how many frames it has.
	length() int64
	// rate is how many of them are a second.
	rate() int
	// read fills all of into with the frames from a place on, which are there.
	read(from int64, into []frame) error
}

// Stream is a sound that is read from its file bit by bit.
type Stream struct {
	file   file
	at     int64 // the next byte
	frames int64 // of the stream
	speed  *speed
	blocks [2]block // of the file; a frame of the stream can need two that follow each other
}

// block is a part of a file.
type block struct {
	number int64
	frames []frame // empty if there is nothing in it yet
}

const blockFrames = 4096

// Open reads the beginning of a file, whose name says of which kind it is. The stream has
// so many frames a second, whatever the file has.
func Open(name string, data []byte, rate int) (*Stream, error) {
	var f file
	var err error
	switch strings.ToLower(path.Ext(name)) {
	case ".wav":
		f, err = openWAV(data)
	case ".ogg":
		f, err = openOGG(data)
	default:
		return nil, errors.New("only WAV and OGG files work")
	}
	if err != nil {
		return nil, err
	}
	s := &Stream{file: f, frames: f.length()}
	if f.rate() != rate {
		s.speed = newSpeed(f.rate(), rate)
		s.frames = f.length() * int64(rate) / int64(f.rate())
	}
	return s, nil
}

// Length returns how many bytes the stream has.
func (s *Stream) Length() int64 { return s.frames * FrameBytes }

// Read implements io.Reader. It gives whole frames only.
func (s *Stream) Read(p []byte) (int, error) {
	first := s.at / FrameBytes
	count := min(int64(len(p)/FrameBytes), s.frames-first)
	if count <= 0 {
		if first < s.frames && len(p) > 0 {
			return 0, io.ErrShortBuffer
		}
		return 0, io.EOF
	}
	for i := range count {
		f, err := s.frame(first + i)
		if err != nil {
			return int(i) * FrameBytes, err
		}
		binary.LittleEndian.PutUint16(p[i*FrameBytes:], uint16(f[0]))
		binary.LittleEndian.PutUint16(p[i*FrameBytes+2:], uint16(f[1]))
	}
	s.at = (first + count) * FrameBytes
	return int(count) * FrameBytes, nil
}

// Seek implements io.Seeker. It goes to the start of a frame.
func (s *Stream) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += s.at
	case io.SeekEnd:
		offset += s.Length()
	}
	if offset < 0 {
		return 0, fmt.Errorf("there is nothing at byte %d of a sound", offset)
	}
	s.at = offset / FrameBytes * FrameBytes
	return s.at, nil
}

// frame returns a frame of the stream.
func (s *Stream) frame(n int64) (frame, error) {
	if s.speed == nil {
		return s.fromFile(n)
	}
	from, weights := s.speed.at(n)
	var left, right float64
	for i, weight := range weights {
		f, err := s.fromFile(from + int64(i))
		if err != nil {
			return frame{}, err
		}
		left += float64(f[0]) * weight
		right += float64(f[1]) * weight
	}
	return frame{sample(left), sample(right)}, nil
}

func sample(v float64) int16 { return int16(min(max(v, -math.MaxInt16), math.MaxInt16)) }

// fromFile returns a frame of the file. It is silent before and after that.
func (s *Stream) fromFile(n int64) (frame, error) {
	length := s.file.length()
	if n < 0 || n >= length {
		return frame{}, nil
	}
	number := n / blockFrames
	b := &s.blocks[number%2]
	if len(b.frames) == 0 || b.number != number {
		first := number * blockFrames
		b.number, b.frames = number, make([]frame, min(blockFrames, length-first))
		if err := s.file.read(first, b.frames); err != nil {
			b.frames = nil
			return frame{}, err
		}
	}
	return b.frames[n%blockFrames], nil
}
