package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("weapons", func() Weapon { return Weapon{Does: shoots} })
}

// What a weapon does.
const (
	shoots  deed = "shoots"  // bolts at the closest enemies
	circles deed = "circles" // blades around the hero
	bursts  deed = "bursts"  // hurts everything around the hero
	strikes deed = "strikes" // hits any enemies in reach from above
)

type deed string

func (d deed) Choices() []string {
	return []string{string(shoots), string(circles), string(bursts), string(strikes)}
}

// Weapon is something that fires by itself. They are in data/weapons.toml. To add one
// that does what another does, a new entry is enough. Arsenal knows how to do the rest.
type Weapon struct {
	Name     string
	Icon     int // a frame of icons.png
	Does     deed
	Sound    script.SoundRef
	Template script.TemplateRef // of one bolt, blade, blast or lightning
	Levels   []WeaponLevel
}

// WeaponLevel is what a weapon is like once it has been chosen so many times.
type WeaponLevel struct {
	Words  string // what is new, for the player
	Damage float64
	Pause  float64 // seconds between two times it fires; the blades are always there
	Count  int     // of bolts, blades or strikes
	Pierce int     // how many enemies a bolt can hit
	Reach  float64 // units
	Push   float64 // units per second
}

// at returns what the weapon is like at a level, from 1. If it has lost levels, that
// is the last one.
func (w Weapon) at(level int) (WeaponLevel, bool) {
	if level = min(level, len(w.Levels)); level < 1 {
		return WeaponLevel{}, false
	}
	return w.Levels[level-1], true
}
