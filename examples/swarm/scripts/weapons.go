package scripts

// What a weapon does.
const (
	shoots  = "shoots"  // bolts at the closest enemies
	circles = "circles" // blades around the hero
	bursts  = "bursts"  // hurts everything around the hero
	strikes = "strikes" // hits any enemies in reach from above
)

// weapon is something that fires by itself. To add one that does what another
// does, a new entry in weapons is enough. Arsenal knows how to do the rest.
type weapon struct {
	Name   string
	Icon   int // a frame of icons.png
	Does   string
	Sound  string
	Levels []weaponLevel
}

// weaponLevel is what a weapon is like once it has been chosen so many times.
type weaponLevel struct {
	Words  string // what is new, for the player
	Damage float64
	Pause  float64 // seconds between two times it fires; the blades are always there
	Count  int     // of bolts, blades or strikes
	Pierce int     // how many enemies a bolt can hit
	Reach  float64 // pixels
	Push   float64 // pixels per second
}

// firstWeapon is the one that the hero starts with.
const firstWeapon = "Bolt"

var weapons = []weapon{
	{Name: firstWeapon, Icon: 0, Does: shoots, Sound: "assets/shoot.wav", Levels: []weaponLevel{
		{Words: "Flies at the closest enemy", Damage: 6, Pause: 0.75, Count: 1, Pierce: 1, Reach: 130, Push: 60},
		{Words: "Two bolts at once", Damage: 6, Pause: 0.75, Count: 2, Pierce: 1, Reach: 130, Push: 60},
		{Words: "More damage", Damage: 10, Pause: 0.7, Count: 2, Pierce: 1, Reach: 140, Push: 70},
		{Words: "Goes through two enemies", Damage: 11, Pause: 0.7, Count: 3, Pierce: 2, Reach: 140, Push: 70},
		{Words: "Four bolts, and faster", Damage: 13, Pause: 0.6, Count: 4, Pierce: 2, Reach: 150, Push: 80},
		{Words: "Six bolts through four enemies", Damage: 18, Pause: 0.55, Count: 6, Pierce: 4, Reach: 160, Push: 90},
	}},
	{Name: "Blades", Icon: 1, Does: circles, Levels: []weaponLevel{
		{Words: "Two blades circle around you", Damage: 6, Count: 2, Reach: 28, Push: 90},
		{Words: "A third blade", Damage: 7, Count: 3, Reach: 30, Push: 90},
		{Words: "More damage", Damage: 12, Count: 3, Reach: 32, Push: 100},
		{Words: "A fourth blade, further out", Damage: 14, Count: 4, Reach: 38, Push: 110},
		{Words: "A fifth blade", Damage: 18, Count: 5, Reach: 40, Push: 120},
		{Words: "Six blades that hurt a lot", Damage: 26, Count: 6, Reach: 44, Push: 130},
	}},
	{Name: "Blast", Icon: 2, Does: bursts, Sound: "assets/blast.wav", Levels: []weaponLevel{
		{Words: "Hurts everything around you", Damage: 9, Pause: 3.6, Reach: 44, Push: 170},
		{Words: "Reaches further", Damage: 11, Pause: 3.4, Reach: 54, Push: 180},
		{Words: "More damage", Damage: 18, Pause: 3.2, Reach: 56, Push: 190},
		{Words: "More often", Damage: 20, Pause: 2.5, Reach: 60, Push: 200},
		{Words: "Reaches further, more damage", Damage: 28, Pause: 2.4, Reach: 72, Push: 210},
		{Words: "Almost the whole screen", Damage: 40, Pause: 2.1, Reach: 86, Push: 230},
	}},
	{Name: "Lightning", Icon: 3, Does: strikes, Sound: "assets/zap.wav", Levels: []weaponLevel{
		{Words: "Strikes an enemy from above", Damage: 18, Pause: 2.4, Count: 1, Reach: 140, Push: 40},
		{Words: "Two strikes", Damage: 20, Pause: 2.3, Count: 2, Reach: 140, Push: 40},
		{Words: "More damage", Damage: 32, Pause: 2.2, Count: 2, Reach: 145, Push: 50},
		{Words: "Four strikes", Damage: 34, Pause: 2, Count: 4, Reach: 150, Push: 50},
		{Words: "More often", Damage: 40, Pause: 1.4, Count: 4, Reach: 150, Push: 60},
		{Words: "A thunderstorm", Damage: 55, Pause: 1.2, Count: 7, Reach: 160, Push: 60},
	}},
}

// weaponNamed returns nil if there is none.
func weaponNamed(name string) *weapon {
	for i := range weapons {
		if weapons[i].Name == name {
			return &weapons[i]
		}
	}
	return nil
}
