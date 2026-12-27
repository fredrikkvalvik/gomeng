package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Painter changes its Sprite, and writes down what it knows about the sheet.
type Painter struct {
	Play  string // an animation to start; empty to leave it
	Sheet string // for the Sprite; empty to leave it

	Rate   float64 // of the first animation of the sheet
	Copied bool    // if a change to that stays with the script
	All    []string
}

func (p *Painter) ScriptName() string { return "Painter" }

func (p *Painter) Update(ctx script.Context, dt float64) {
	sprite, _ := script.Get[script.Sprite](ctx)
	if p.Sheet != "" {
		sprite.Sheet = script.SheetRef(p.Sheet)
	}
	if p.Play != "" {
		sprite.Play(p.Play)
	}
	script.Set(ctx, sprite)

	p.All = nil
	for _, ref := range script.AllData[script.Sheet]() {
		p.All = append(p.All, string(ref))
	}
	sheet, ok := script.Data[script.Sheet](string(sprite.Sheet))
	if !ok || len(sheet.Animations) == 0 {
		return
	}
	p.Rate = sheet.Animations[0].Rate
	sheet.Animations[0].Rate = 99
	again, _ := script.Data[script.Sheet](string(sprite.Sheet))
	p.Copied = again.Animations[0].Rate == p.Rate
}
