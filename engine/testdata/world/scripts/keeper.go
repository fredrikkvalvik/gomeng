package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Unlocked is what a Keeper stores.
type Unlocked struct {
	Cards map[string]int
	Best  float64
}

// Keeper does what Do says, once, and then forgets it.
type Keeper struct {
	Do      string
	Next    script.SceneRef `optional:"true"` // to go to after saving
	Heard   string
	Updates int
}

func (k *Keeper) ScriptName() string { return "Keeper" }

func (k *Keeper) Handlers() []script.Handler { return []script.Handler{script.On(k.Miss)} }

func (k *Keeper) Miss(ctx script.Context, lost script.GameNotLoaded) {
	k.Heard = fmt.Sprintf("no %s, newer: %t", lost.Name, lost.Newer)
}

func (k *Keeper) Update(ctx script.Context, dt float64) {
	k.Updates++
	do := k.Do
	k.Do = ""
	switch do {
	case "save":
		ctx.SaveGame("run")
		ctx.SwitchScene(k.Next)
	case "load":
		ctx.LoadGame("run")
	case "load nothing":
		ctx.LoadGame("nothing")
	case "look":
		k.Heard = fmt.Sprint(ctx.HasGame("run"))
	case "delete":
		ctx.DeleteGame("run")
	case "store":
		ctx.Store("unlocked", Unlocked{Cards: map[string]int{"Moat": 2}, Best: 1.5})
	case "recall":
		got := Unlocked{Best: 7}
		k.Heard = fmt.Sprint(ctx.Recall("unlocked", &got), got.Cards["Moat"], got.Best)
	}
}
