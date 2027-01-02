package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Quilt is data whose preview shows many things: a Patch for each of its pieces.
type Quilt struct {
	Patch  script.TemplateRef `optional:"true"` // what a piece is made of
	Wide   int                // how many pieces are in a row
	Pieces []QuiltPiece
}

// QuiltPiece is one piece of a Quilt.
type QuiltPiece struct {
	Cloth  string
	Height float64
}

func init() {
	script.RegisterData("quilts", func() Quilt { return Quilt{} })
	script.RegisterPreview(func(p script.Preview, key script.Ref[Quilt]) {
		quilt, _ := key.Get()
		for i, piece := range quilt.Pieces {
			at := script.Vec3{X: float64(i % quilt.Wide), Z: float64(i / quilt.Wide)}
			p.Show3D(fmt.Sprint(i), quilt.Patch, at, Sewn{Cloth: piece.Cloth, Height: piece.Height})
		}
	})
}

// Sewn tells a Patch what it is.
type Sewn struct {
	Cloth  string
	Height float64
}

// Patch makes its mesh again when it becomes something else.
type Patch struct {
	Heard int // how many messages it got
	Made  int // how many meshes it made

	is Sewn
}

func (p *Patch) ScriptName() string { return "Patch" }

func (p *Patch) Handlers() []script.Handler { return []script.Handler{script.On(p.Sew)} }

func (p *Patch) Sew(ctx script.Context, to Sewn) {
	p.Heard++
	if p.Made > 0 && to == p.is {
		return
	}
	p.is = to
	p.Made++
	mesh := ground(4)
	for i := range mesh.Points {
		at := mesh.Points[i].At
		mesh.Points[i].At = script.Vec3{X: at.X/4 - 0.5, Y: to.Height, Z: at.Z/4 - 0.5}
	}
	mesh.Smooth()
	shape, _ := script.Get[script.MeshShape](ctx)
	shape.Show(mesh)
	script.Set(ctx, shape)
}
