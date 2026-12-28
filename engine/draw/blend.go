package draw

import (
	_ "embed"
	"fmt"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed blend.kage
var blendSource []byte

// blendShader blends pixels itself, because the filter of Ebitengine also reads
// pixels next to a piece and leaves gaps between pieces that touch.
var blendShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(blendSource)
	if err != nil {
		panic(fmt.Sprintf("draw: blend.kage: %v", err))
	}
	return shader
})

// keep and mix are the uniforms of the shader for each style.
var keep, mix = map[string]any{"Crisp": 1.0}, map[string]any{"Crisp": 0.0}

// farthest is more than any distance in an image. The shader has half of it.
const farthest = 16384

func blend(target, img *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale, crisp bool, pieces []Piece) {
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
		vertices = append(vertices, corners(p, place, tint)...)
		indices = append(indices, n, n+1, n+2, n+1, n+2, n+3)
	}
	if len(indices) == 0 {
		return
	}
	uniforms := mix
	if crisp {
		uniforms = keep
	}
	target.DrawTrianglesShader32(vertices, indices, blendShader(), &ebiten.DrawTrianglesShaderOptions{Images: [4]*ebiten.Image{img}, Uniforms: uniforms})
}

// corners returns the corners of a piece for the shader. The edges of a picture
// reach a pixel further, where the shader lets them fade out.
func corners(p Piece, place ebiten.GeoM, tint ebiten.ColorScale) []ebiten.Vertex {
	a, b, c, d := place.Element(0, 0), place.Element(0, 1), place.Element(1, 0), place.Element(1, 1)
	area := math.Abs(a*d - b*c)
	outX, outY := math.Hypot(b, d)/area, math.Hypot(a, c)/area // a pixel of the target

	from, picture := p.From, p.Picture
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

	side := func(distance float64, joined bool) float32 {
		if joined {
			distance += farthest
		}
		return float32(distance)
	}
	corner := func(toX, fromX, moreX, toY, fromY, moreY float64) ebiten.Vertex {
		x, y := place.Apply(toX+moreX, toY+moreY)
		fromX, fromY = fromX+moreX*scaleX, fromY+moreY*scaleY
		return ebiten.Vertex{
			DstX: float32(x), DstY: float32(y),
			SrcX: float32(fromX), SrcY: float32(fromY),
			ColorR: tint.R(), ColorG: tint.G(), ColorB: tint.B(), ColorA: tint.A(),
			Custom0: side(fromX-float64(picture.Min.X), p.Joined.Left), Custom1: side(fromY-float64(picture.Min.Y), p.Joined.Top),
			Custom2: side(float64(picture.Max.X)-fromX, p.Joined.Right), Custom3: side(float64(picture.Max.Y)-fromY, p.Joined.Bottom),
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
