package protocol

import (
	"fmt"
	"image"
	"io"
	"sync"
)

// MaxPictureSide is the most pixels a Picture can have in either direction.
const MaxPictureSide = 8192

// pixels are large, so they are used again.
var pixels sync.Pool // of *[]byte

// Release says that a received picture is no longer used.
func (p Picture) Release() {
	if p.Pixels != nil {
		pixels.Put(&p.Pixels)
	}
}

// pictureIn returns the picture that a message is or has, or false if there is none.
func pictureIn(m Message) (Picture, bool) {
	switch m := m.(type) {
	case Picture:
		return m, true
	case PreviewPicture:
		return m.Picture, m.Problem == ""
	}
	return Picture{}, false
}

// withPicture returns the message with another picture in it.
func withPicture(m Message, picture Picture) Message {
	if preview, ok := m.(PreviewPicture); ok {
		preview.Picture = picture
		return preview
	}
	return picture
}

// pixelBytes returns how many bytes a picture of this size has.
func pixelBytes(size image.Point) (int, error) {
	if size.X <= 0 || size.Y <= 0 || size.X > MaxPictureSide || size.Y > MaxPictureSide {
		return 0, fmt.Errorf("a picture cannot be %d by %d pixels", size.X, size.Y)
	}
	return 4 * size.X * size.Y, nil
}

// receivePixels reads what Send writes after a Picture.
func receivePixels(from io.Reader, size image.Point) ([]byte, error) {
	n, err := pixelBytes(size)
	if err != nil {
		return nil, err
	}
	var data []byte
	if old, ok := pixels.Get().(*[]byte); ok && cap(*old) >= n {
		data = (*old)[:n]
	} else {
		data = make([]byte, n)
	}
	_, err = io.ReadFull(from, data)
	return data, err
}
