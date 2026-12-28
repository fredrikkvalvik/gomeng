package graphics

import (
	"image"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Small pictures share the textures of pages, because the graphics card is much faster at
// drawing many things from one texture than from many. A picture gets its place when it
// is drawn, and can lose it when it has not been drawn for a while.

const (
	// pageSize is how wide and high a page is.
	pageSize = 2048
	// largestOnPage is how wide and high a picture on a page is at most.
	largestOnPage = 512
	// mostPages is how many pages there are, unless a single Submit needs more.
	mostPages = 4
)

// page is a texture with many pictures.
type page struct {
	texture  uint32 // zero until Submit makes it
	shelves  []shelf
	turn     int // how often it has been emptied
	used     int // the number of the Submit that it was last needed for
	arriving []arrival
}

// shelf is a strip of a page with pictures next to each other.
type shelf struct{ top, height, filled int }

// arrival is a picture that must still be copied to its page.
type arrival struct {
	pixels *image.RGBA
	at     image.Point
}

// pages are those of the program, for its only window.
var pages []*page

// textured is what has a texture: a page, or a source with one of its own.
type textured struct {
	page *page
	own  *source
}

// textureOf returns the texture that has a source, and where in there its corner is.
func textureOf(s *source) (textured, image.Point) {
	if s.pixels == nil || s.size.X > largestOnPage || s.size.Y > largestOnPage {
		return textured{own: s}, image.Point{}
	}
	if s.page == nil || s.turn != s.page.turn {
		s.page, s.place = placeFor(s.size)
		s.turn = s.page.turn
		s.page.arriving = append(s.page.arriving, arrival{s.pixels, s.place})
	}
	s.page.used = submits
	return textured{page: s.page}, s.place
}

// placeFor finds a place for a picture on a page.
func placeFor(size image.Point) (*page, image.Point) {
	for _, p := range pages {
		if at, ok := p.find(size); ok {
			return p, at
		}
	}
	p := &page{}
	if oldest := leastUsed(); len(pages) >= mostPages && oldest.used != submits {
		p = oldest
		p.shelves, p.arriving = nil, nil
		p.turn++
	} else {
		pages = append(pages, p)
	}
	at, _ := p.find(size)
	return p, at
}

// forgetPages gives back those that are too many, once nothing has needed them for a while.
func forgetPages() {
	for len(pages) > mostPages {
		p := leastUsed()
		if submits-p.used < patience {
			return
		}
		pages = slices.DeleteFunc(pages, func(other *page) bool { return other == p })
		p.turn++ // what is on it must find another place
		rl.UnloadTexture(rl.Texture2D{ID: p.texture})
	}
}

func leastUsed() (oldest *page) {
	for _, p := range pages {
		if oldest == nil || p.used < oldest.used {
			oldest = p
		}
	}
	return oldest
}

// find takes a place, if there is one.
func (p *page) find(size image.Point) (image.Point, bool) {
	top := 0
	for i := range p.shelves {
		s := &p.shelves[i]
		if s.height >= size.Y && s.height <= 2*size.Y+4 && s.filled+size.X <= pageSize {
			at := image.Pt(s.filled, s.top)
			s.filled += size.X
			return at, true
		}
		top = s.top + s.height
	}
	if top+size.Y > pageSize {
		return image.Point{}, false
	}
	p.shelves = append(p.shelves, shelf{top, size.Y, size.X})
	return image.Pt(0, top), true
}
