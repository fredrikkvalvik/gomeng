package draw

import (
	_ "embed"
	"fmt"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed smooth.kage
var smoothSource []byte

// smoothShader blends pixels itself, because the filter of Ebitengine also reads
// pixels next to a piece and leaves gaps between pieces that touch.
var smoothShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(smoothSource)
	if err != nil {
		panic(fmt.Sprintf("draw: smooth.kage: %v", err))
	}
	return shader
})

func smooth(target, img *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale, pieces []Piece) {
	if !place.IsInvertible() {
		return // it is flat
	}
	vertices := make([]ebiten.Vertex, 0, 4*len(pieces))
	indices := make([]uint32, 0, 6*len(pieces))
	for _, p := range pieces {
		if p.From.Empty() || !p.Picture.In(img.Bounds()) || p.To.Max.X <= p.To.Min.X || p.To.Max.Y <= p.To.Min.Y {
			continue
		}
		n := uint32(len(vertices))
		vertices = append(vertices, corners(p, img, place, tint)...)
		indices = append(indices, n, n+1, n+2, n+1, n+2, n+3)
	}
	if len(indices) == 0 {
		return
	}
	target.DrawTrianglesShader32(vertices, indices, smoothShader(), &ebiten.DrawTrianglesShaderOptions{Images: [4]*ebiten.Image{img}})
}

// corners returns the corners of a piece for the shader. The edges of a picture
// reach a pixel further, where the shader lets them fade out.
func corners(p Piece, img *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale) []ebiten.Vertex {
	a, b, c, d := place.Element(0, 0), place.Element(0, 1), place.Element(1, 0), place.Element(1, 1)
	area := math.Abs(a*d - b*c)
	outX, outY := math.Hypot(b, d)/area, math.Hypot(a, c)/area // a pixel of the target

	at := img.Bounds().Min // the shader counts from the corner of a part of an image
	from, picture := p.From.Sub(at), p.Picture.Sub(at)
	scaleX := float64(from.Dx()) / (p.To.Max.X - p.To.Min.X)
	scaleY := float64(from.Dy()) / (p.To.Max.Y - p.To.Min.Y)
	reach := func(edge, joined bool, out float64) float64 {
		if edge && !joined {
			return out
		}
		return 0
	}
	left := -reach(from.Min.X == picture.Min.X, p.Joined.Left, outX)
	right := reach(from.Max.X == picture.Max.X, p.Joined.Right, outX)
	top := -reach(from.Min.Y == picture.Min.Y, p.Joined.Top, outY)
	bottom := reach(from.Max.Y == picture.Max.Y, p.Joined.Bottom, outY)

	// A quarter or three quarters survive the rounding on the way to the shader.
	side := func(at int, joined bool) float32 {
		if joined {
			return float32(at) + 0.75
		}
		return float32(at) + 0.25
	}
	corner := func(toX, fromX, moreX, toY, fromY, moreY float64) ebiten.Vertex {
		x, y := place.Apply(toX+moreX, toY+moreY)
		return ebiten.Vertex{
			DstX: float32(x), DstY: float32(y),
			SrcX: float32(float64(at.X) + fromX + moreX*scaleX), SrcY: float32(float64(at.Y) + fromY + moreY*scaleY),
			ColorR: tint.R(), ColorG: tint.G(), ColorB: tint.B(), ColorA: tint.A(),
			Custom0: side(picture.Min.X, p.Joined.Left), Custom1: side(picture.Min.Y, p.Joined.Top),
			Custom2: side(picture.Max.X, p.Joined.Right), Custom3: side(picture.Max.Y, p.Joined.Bottom),
		}
	}
	fromLeft, fromRight := float64(from.Min.X), float64(from.Max.X)
	fromTop, fromBottom := float64(from.Min.Y), float64(from.Max.Y)
	return []ebiten.Vertex{
		corner(p.To.Min.X, fromLeft, left, p.To.Min.Y, fromTop, top),
		corner(p.To.Max.X, fromRight, right, p.To.Min.Y, fromTop, top),
		corner(p.To.Min.X, fromLeft, left, p.To.Max.Y, fromBottom, bottom),
		corner(p.To.Max.X, fromRight, right, p.To.Max.Y, fromBottom, bottom),
	}
}
