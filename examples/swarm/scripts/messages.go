package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Come is announced by the Director: enemies are to appear out of sight.
type Come struct {
	Kind   script.Ref[EnemyKind]
	Count  int
	Tough  float64 // how many times the health of the kind they have
	Around bool    // from all sides at once
}

// Strike hurts the enemies in a circle.
type Strike struct {
	By                   string // the ID of the entity that gets Landed, or empty
	At                   script.Vec2
	Radius, Damage, Push float64
	Most                 int      // how many enemies it can hit, or 0 for all
	Spared               []string // the IDs of enemies that it does not hit
	Rest                 float64  // if above 0, an enemy is only hit again by such a strike after so many seconds
}

// Landed says which enemies a Strike has hit.
type Landed struct{ Enemies []string } // IDs

// AimAsked is announced to find out where enemies are.
type AimAsked struct {
	By     string // the ID of the entity that gets AimFound
	Weapon script.Ref[Weapon]
	From   script.Vec2
	Count  int
	Reach  float64
	Random bool // any in reach, instead of the closest
}

// AimFound is the answer, if there is at least one enemy.
type AimFound struct {
	Weapon script.Ref[Weapon]
	Places []script.Vec2
}

// Flight tells a shot or a dart where to go.
type Flight struct {
	Speed        script.Vec2 // units per second
	Damage, Push float64
	Pierce       int // how many enemies it can hit
}

// Circling tells the blades how they are now.
type Circling struct {
	Count                       int
	Radius, Speed, Damage, Push float64
}

// Sized makes an effect larger or smaller than its image.
type Sized struct{ Scale float64 }

// Written tells a new number what it is.
type Written struct{ Text string }

// Beaten is announced when an enemy has no health left.
type Beaten struct {
	Kind  script.Ref[EnemyKind]
	At    script.Vec2
	Worth int
	Heart float64 // see EnemyKind
}

// BossBeaten is announced after that, if it was the boss.
type BossBeaten struct{}

// BossHurt is announced when the boss comes and when it is hit.
type BossHurt struct{ Part float64 } // how much health it has left, from 0 to 1

// Hurt is sent to the hero by what hurts it.
type Hurt struct{ Damage float64 }

// Healed is announced when the hero gets health back.
type Healed struct{ Health float64 }

// HealthChanged is announced by the hero.
type HealthChanged struct{ Health, Most float64 }

// HeroDied is announced when the hero has no health left.
type HeroDied struct{}

// GemsTaken is announced when gems have reached the hero.
type GemsTaken struct{ Worth int }

// PointsChanged is announced when the hero is closer to the next level.
type PointsChanged struct {
	Level int
	Part  float64 // of the way to the next level, from 0 to 1
}

// LevelGained is announced when the player can choose an upgrade.
type LevelGained struct {
	Level  int
	Offers []Offer
}

// Chosen is announced when the player has chosen one.
type Chosen struct{ Offer Offer }

// Learned is announced when the hero has a new level of a weapon.
type Learned struct {
	Weapon script.Ref[Weapon]
	Level  int
}

// StatsChanged is announced when an upgrade changes what the hero can do.
type StatsChanged struct{ Stats Stats }

// SecondPassed is announced every second of the run.
type SecondPassed struct{ Seconds int }

// TallyChanged is announced when an enemy has been counted.
type TallyChanged struct{ Beaten int }

// Cried is announced when the player should know that something happens.
type Cried struct{ Words string }

// Shaken is announced when the screen should shake.
type Shaken struct{ Strength float64 } // units

// RunEnded is announced when the hero is dead or the boss is beaten.
type RunEnded struct{ Result Result }

// HelpAsked is announced when the player wants to know how to play.
type HelpAsked struct{}

// The rest are for a script itself, when something it waits for is due.

// Passed is when an effect is over.
type Passed struct{}

// EndDue is when the run has been over for a moment.
type EndDue struct{}
