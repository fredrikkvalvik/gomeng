// Mover is the smallest game: one sprite, moved by one script.
//
//	go run -tags dev .   scripts reload when saved
//	go run .             scripts are compiled in
package main

import (
	"image"
	"image/color"
	"log"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/examples/mover/scripts"
)

func main() {
	err := engine.Run(engine.Config{
		Title:   "Mover",
		Width:   640,
		Height:  480,
		Scripts: scripts.Host(),
		Entities: []engine.Entity{
			{Image: square(32), Position: api.Vec2{X: 320, Y: 240}, Script: "Mover"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}

func square(size int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i := range size * size {
		img.Set(i%size, i/size, color.RGBA{R: 255, G: 170, B: 60, A: 255})
	}
	return img
}
