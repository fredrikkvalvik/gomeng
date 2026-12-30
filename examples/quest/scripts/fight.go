package scripts

import (
	"fmt"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

func init() {
	script.Register(func() script.Script { return &Fight{Pause: 0.8, Slots: 4} })
}

// The parts of a fight.
const (
	choosing = "choosing" // what to do
	skilling = "skilling" // which skill
	throwing = "throwing" // which item
	waiting  = "waiting"  // for somebody's move to end
	won      = "won"
	lost     = "lost"
	fled     = "fled"
)

// Where the two stand, in the window.
var (
	heroPlace = script.Vec2{X: -80, Y: 2}
	foePlace  = script.Vec2{X: 80, Y: -4}
)

// Fight is a window in which the hero and a foe take turns. The story keeps the
// hero's health; that of the foe is only here.
type Fight struct {
	Pause float64 // seconds after each move
	Slots int     // how many buttons there are for skills and items, named 1, 2 and so on

	Tune  script.Ref[Tune]
	Hit   script.SoundRef // the foe is hit
	Miss  script.SoundRef
	Hurt  script.SoundRef // the hero is hit
	Level script.SoundRef // the hero gets to a new level
	Home  script.SceneRef // where the hero wakes up after losing

	state fightState
}

type fightState struct {
	Tale Tale

	Foe     string // an ID
	Kind    string
	Health  int // the foe's
	Part    string
	Turn    int
	Guard   bool          // the hero holds up the shield
	WoundUp bool          // the foe hits harder this time
	Luck    random.Source // at the start of a game always the same: the same moves give the same fight
}

func (f *Fight) ScriptName() string { return "Fight" }

func (f *Fight) Handlers() []script.Handler {
	return []script.Handler{
		script.On(f.Begin), script.On(f.Follow), script.On(f.Press), script.On(f.Type), script.On(f.FoeMoves), script.On(f.HeroMoves),
	}
}

func (f *Fight) Update(ctx script.Context, dt float64) {}

func (f *Fight) Begin(ctx script.Context, asked FightAsked) {
	if f.state.Foe != "" {
		return // another foe was faster
	}
	kind, number := foeOf(asked.Kind)
	f.state.Foe, f.state.Kind, f.state.Health = asked.Foe, asked.Kind, kind.Health
	f.state.Turn, f.state.Guard, f.state.WoundUp = 0, false, false
	if foe, ok := ctx.Child("Foe"); ok {
		sprite, _ := script.Get[script.Sprite](foe)
		sprite.Frame = number
		script.Set(foe, sprite)
		foe.SetTint(script.White())
		foe.SetPosition(foePlace)
	}
	if hero, ok := ctx.Child("Fighter"); ok {
		hero.SetTint(script.White())
		hero.SetPosition(heroPlace)
	}
	write(ctx, "Foe name", kind.Name)
	fill(ctx, "Foe health", kind.Health, kind.Health)
	f.showHero(ctx)
	ctx.Announce(TuneAsked{Tune: f.Tune, Briefly: true})
	open(ctx)
	f.choose(ctx, "The "+kind.Name+" wants a fight!")
}

func (f *Fight) Follow(ctx script.Context, changed StoryChanged) {
	before := f.state.Tale
	f.state.Tale = changed.Tale
	if f.state.Foe == "" {
		return
	}
	f.showHero(ctx)
	switch {
	case f.state.Part == won && changed.Tale.Level > before.Level:
		ctx.Play(f.Level)
		write(ctx, "Words", fmt.Sprintf("%s\nYou are now level %d! You feel strong and rested.", f.prize(), changed.Tale.Level))
	case changed.Tale.Health == 0 && f.state.Part != lost:
		f.lose(ctx)
	}
}

func (f *Fight) showHero(ctx script.Context) {
	tale := f.state.Tale
	write(ctx, "Hero name", fmt.Sprintf("Level %d  %d/%d", tale.Level, tale.Health, tale.MostHealth()))
	write(ctx, "Spirit", fmt.Sprintf("Spirit %d/%d", tale.Spirit, tale.MostSpirit()))
	fill(ctx, "Hero health", tale.Health, tale.MostHealth())
}

// The menus

func (f *Fight) Press(ctx script.Context, pressed script.Pressed) {
	switch f.state.Part {
	case choosing:
		f.command(ctx, pressed.Button)
	case skilling, throwing:
		number, err := strconv.Atoi(pressed.Button)
		if pressed.Button == back {
			f.choose(ctx, "What will you do?")
		} else if err == nil && f.state.Part == skilling {
			f.useSkill(ctx, number-1)
		} else if err == nil {
			f.useItem(ctx, number-1)
		}
	case won, lost, fled:
		if pressed.Button == next {
			f.leave(ctx)
		}
	}
}

func (f *Fight) Type(ctx script.Context, pressed script.KeyPressed) {
	if goesBack(ctx, pressed) && (f.state.Part == skilling || f.state.Part == throwing) {
		f.choose(ctx, "What will you do?")
	}
}

func (f *Fight) command(ctx script.Context, button string) {
	switch button {
	case "Attack":
		f.strike(ctx, "You attack.", 1, false)
	case "Skill":
		f.part(ctx, skilling)
		for i, s := range skills {
			f.slot(ctx, i, fmt.Sprintf("%s (%d)", s.Name, s.Cost), s.Cost > f.state.Tale.Spirit)
		}
		offer(ctx, back, "Back")
		write(ctx, "Words", "A power blow hits twice as hard and never misses. A shield takes most of the next hit. The number is what it costs in spirit.")
	case "Item":
		f.part(ctx, throwing)
		for i, held := range f.usable() {
			f.slot(ctx, i, fmt.Sprintf("%s x%d", held.Item, held.Count), false)
		}
		offer(ctx, back, "Back")
		write(ctx, "Words", "What do you take out of your bag?")
	case "Flee":
		f.flee(ctx)
	}
}

// choose lets the player choose what to do.
func (f *Fight) choose(ctx script.Context, words string) {
	f.part(ctx, choosing)
	for _, name := range []string{"Attack", "Skill", "Item", "Flee"} {
		offer(ctx, name, name)
	}
	if button, ok := ctx.Child("Item"); ok {
		button.SetDisabled(len(f.usable()) == 0)
	}
	write(ctx, "Words", words)
}

// part goes on to another part of the fight, without any options yet.
func (f *Fight) part(ctx script.Context, part string) {
	f.state.Part = part
	for _, name := range []string{"Attack", "Skill", "Item", "Flee", back, next} {
		offer(ctx, name, "")
	}
	for i := range f.Slots {
		offer(ctx, strconv.Itoa(i+1), "")
	}
}

func (f *Fight) slot(ctx script.Context, i int, text string, disabled bool) {
	name := strconv.Itoa(i + 1)
	offer(ctx, name, text)
	if button, ok := ctx.Child(name); ok {
		button.SetDisabled(disabled)
	}
}

// usable returns what the hero can use in a fight, as far as there are buttons.
func (f *Fight) usable() []Held {
	var usable []Held
	for _, held := range f.state.Tale.Bag {
		if i := itemNamed(held.Item); (i.Heals > 0 || i.Hurts > 0) && len(usable) < f.Slots {
			usable = append(usable, held)
		}
	}
	return usable
}

// The hero's moves

func (f *Fight) strike(ctx script.Context, words string, times int, sure bool) {
	kind, _ := foeOf(f.state.Kind)
	f.busy(ctx, words)
	lunge(ctx, "Fighter", heroPlace, 24)
	if !sure && f.state.Luck.Int(100) < kind.Dodges {
		ctx.Play(f.Miss)
		write(ctx, "Words", words+" The "+kind.Name+" dodges!")
		f.pop(ctx, "Miss", foePlace)
		return
	}
	f.hurt(ctx, (f.state.Tale.Power()+f.state.Luck.Int(3))*times)
}

func (f *Fight) useSkill(ctx script.Context, i int) {
	if i >= len(skills) || skills[i].Cost > f.state.Tale.Spirit {
		return
	}
	s := skills[i]
	ctx.Announce(Happened{Spirit: -s.Cost})
	if s.Guard {
		f.state.Guard = true
		f.busy(ctx, "You hold up your shield.")
		return
	}
	f.strike(ctx, "You put all your weight into it!", s.Times, true)
}

func (f *Fight) useItem(ctx script.Context, i int) {
	usable := f.usable()
	if i >= len(usable) {
		return
	}
	chosen := itemNamed(usable[i].Item)
	f.busy(ctx, "You use the "+chosen.Name+".")
	ctx.Announce(Happened{Take: []string{chosen.Name}, Health: chosen.Heals})
	if chosen.Heals > 0 {
		f.pop(ctx, fmt.Sprintf("+%d", chosen.Heals), heroPlace)
	}
	if chosen.Hurts > 0 {
		f.hurt(ctx, chosen.Hurts)
	}
}

func (f *Fight) flee(ctx script.Context) {
	kind, _ := foeOf(f.state.Kind)
	switch {
	case kind.Boss:
		write(ctx, "Words", "There is no way out!")
	case f.state.Luck.Chance(0.7):
		f.end(ctx, fled, "You run as fast as you can.")
	default:
		f.busy(ctx, "You try to run, but the "+kind.Name+" is faster.")
	}
}

// hurt takes health from the foe.
func (f *Fight) hurt(ctx script.Context, damage int) {
	kind, _ := foeOf(f.state.Kind)
	f.state.Health = max(f.state.Health-damage, 0)
	fill(ctx, "Foe health", f.state.Health, kind.Health)
	f.pop(ctx, strconv.Itoa(damage), foePlace)
	flash(ctx, "Foe")
	ctx.Play(f.Hit)
	if f.state.Health > 0 {
		return
	}
	f.end(ctx, won, f.prize())
	ctx.Animate("fall", 0.5, script.EaseIn, func(ctx script.Context, t float64) {
		if foe, ok := ctx.Child("Foe"); ok {
			foe.SetTint(script.Color{R: 1, G: 1, B: 1, A: 1 - t})
		}
	})
	ctx.Announce(Happened{
		Learn: append([]string{f.state.Foe}, kind.Learn...), Give: kind.Loot,
		Coins: kind.Coins, Experience: kind.Experience, Spirit: 1, Quietly: true,
	})
}

func (f *Fight) prize() string {
	kind, _ := foeOf(f.state.Kind)
	words := fmt.Sprintf("You win! %d experience and %d coins.", kind.Experience, kind.Coins)
	for _, name := range kind.Loot {
		words += " You got the " + name + "!"
	}
	return words
}

// busy shows a move, after which the foe has its turn.
func (f *Fight) busy(ctx script.Context, words string) {
	f.part(ctx, waiting)
	write(ctx, "Words", words)
	ctx.After(f.Pause, FoeDue{})
}

// The foe's moves

func (f *Fight) FoeMoves(ctx script.Context, due FoeDue) {
	kind, _ := foeOf(f.state.Kind)
	f.state.Turn++
	ctx.After(f.Pause, TurnDue{})
	if kind.WindsUp > 0 && f.state.Turn%kind.WindsUp == kind.WindsUp-1 {
		f.state.WoundUp, f.state.Guard = true, false
		write(ctx, "Words", "The "+kind.Name+" draws back its arm...")
		return
	}
	damage := kind.Hits + f.state.Luck.Int(3)
	words := "The " + kind.Name + " hits you."
	if f.state.WoundUp {
		damage *= 2
		words = "The " + kind.Name + " hits you with all its might!"
	}
	if f.state.Guard {
		damage = (damage + 3) / 4
		words = "Your shield takes most of it."
	}
	f.state.WoundUp, f.state.Guard = false, false
	write(ctx, "Words", words)
	lunge(ctx, "Foe", foePlace, -24)
	flash(ctx, "Fighter")
	f.pop(ctx, strconv.Itoa(damage), heroPlace)
	ctx.Play(f.Hurt)
	ctx.Announce(Happened{Health: -damage})
}

func (f *Fight) HeroMoves(ctx script.Context, due TurnDue) {
	if f.state.WoundUp {
		f.choose(ctx, "Something big is coming. What will you do?")
	} else {
		f.choose(ctx, "What will you do?")
	}
}

// The end

func (f *Fight) lose(ctx script.Context) {
	f.end(ctx, lost, "Everything goes dark...")
	if hero, ok := ctx.Child("Fighter"); ok {
		hero.SetTint(script.Color{R: 0.4, G: 0.4, B: 0.5, A: 1})
	}
}

func (f *Fight) end(ctx script.Context, part, words string) {
	ctx.Cancel(FoeDue{}) // nobody has another turn
	ctx.Cancel(TurnDue{})
	f.part(ctx, part)
	offer(ctx, next, "Continue")
	write(ctx, "Words", words)
}

func (f *Fight) leave(ctx script.Context) {
	foe := f.state.Foe
	f.state.Foe = ""
	shut(ctx)
	ctx.Announce(TuneAsked{})
	switch f.state.Part {
	case fled:
		ctx.Send(foe, Escaped{})
	case lost:
		ctx.Announce(Happened{Rest: true, Quietly: true})
		ctx.Announce(TravelAsked{Scene: f.Home, Entrance: "Home"})
		return
	}
	ctx.Announce(FightEnded{})
}

// pop lets a number rise from who it is about.
func (f *Fight) pop(ctx script.Context, text string, from script.Vec2) {
	ctx.Animate("pop", 0.6, script.EaseOut, func(ctx script.Context, t float64) {
		if number, ok := ctx.Child("Number"); ok {
			number.SetText(text)
			number.SetHidden(t == 1)
			number.SetPosition(from.Sub(script.Vec2{Y: 20 + 12*t}))
		}
	})
}

// lunge lets a fighter jump forward and back.
func lunge(ctx script.Context, name string, from script.Vec2, far float64) {
	ctx.Animate("lunge "+name, 0.3, script.EaseOut, func(ctx script.Context, t float64) {
		if fighter, ok := ctx.Child(name); ok {
			fighter.SetPosition(from.Add(script.Vec2{X: far * 4 * t * (1 - t)}))
		}
	})
}

// flash turns a fighter red for a moment.
func flash(ctx script.Context, name string) {
	ctx.Animate("flash "+name, 0.3, script.Linear, func(ctx script.Context, t float64) {
		if fighter, ok := ctx.Child(name); ok {
			fighter.SetTint(script.Color{R: 1, G: 0.3, B: 0.3, A: 1}.Mix(script.White(), t))
		}
	})
}
