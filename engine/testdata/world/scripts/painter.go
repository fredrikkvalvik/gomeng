package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Painter changes its Sprite, and writes down what it knows about the sheet.
type Painter struct {
	Play  script.AnimationRef `optional:"true"` // to start; empty to leave it
	Sheet script.SheetRef     `optional:"true"` // for the Sprite; empty to leave it

	Rate   float64 // of the first animation of the sheet
	Copied bool    // if a change to that stays with the script
	All    []string
}

func (p *Painter) ScriptName() string { return "Painter" }

func (p *Painter) Update(ctx script.Context, dt float64) {
	sprite, _ := script.Get[script.Sprite](ctx)
	if p.Sheet.IsSet() {
		sprite.Sheet = p.Sheet
	}
	if p.Play.IsSet() {
		sprite.Play(p.Play)
	}
	script.Set(ctx, sprite)

	p.All = nil
	for _, ref := range script.AllData[script.Sheet]() {
		p.All = append(p.All, ref.String())
	}
	sheet, ok := script.SheetOf(sprite.Shown())
	if !ok || len(sheet.Animations) == 0 {
		return
	}
	p.Rate = sheet.Animations[0].Rate
	sheet.Animations[0].Rate = 99
	again, _ := script.SheetOf(sprite.Shown())
	p.Copied = again.Animations[0].Rate == p.Rate
}
