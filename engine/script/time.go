package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// timer is a message that a script has put off.
type timer struct {
	left    float64 // seconds
	message any
}

// animation is a function that runs for a while.
type animation struct {
	name        string
	at, seconds float64
	curve       func(t float64) float64
	step        func(ctx Context, t float64)
	over        bool
}

func (c scriptContext) After(seconds float64, message any) {
	c.host.changes()
	kind := reflect.TypeOf(message)
	if !c.instance.handles(kind) {
		panic(fmt.Sprintf("After: this script has no handler for %T", message))
	}
	if _, err := value.Of(message); err != nil {
		panic(fmt.Sprintf("After: %T would not survive a reload: %v", message, err))
	}
	c.instance.timers = append(c.instance.timers, &timer{seconds, message})
}

func (c scriptContext) Cancel(message any) {
	c.host.changes()
	kind := reflect.TypeOf(message)
	if !c.instance.handles(kind) {
		panic(fmt.Sprintf("Cancel: this script has no handler for %T", message))
	}
	var timers []*timer
	for _, t := range c.instance.timers {
		if reflect.TypeOf(t.message) != kind {
			timers = append(timers, t)
		}
	}
	c.instance.timers = timers

	// One that is due has already left, but may not have arrived.
	var waiting []letter
	for _, l := range c.host.waiting {
		if c.host.live[l.script] != c.instance || reflect.TypeOf(l.message) != kind {
			waiting = append(waiting, l)
		}
	}
	c.host.waiting = waiting
	var round []delivery
	for _, d := range c.host.round {
		if !d.timer || c.host.live[d.script] != c.instance || reflect.TypeOf(d.message) != kind {
			round = append(round, d)
		}
	}
	c.host.round = round
}

func (c scriptContext) Animate(name string, seconds float64, curve func(t float64) float64, step func(ctx Context, t float64)) {
	c.StopAnimation(name)
	if curve == nil {
		curve = Linear
	}
	c.instance.animations = append(c.instance.animations, &animation{name: name, seconds: seconds, curve: curve, step: step})
}

func (c scriptContext) StopAnimation(name string) {
	c.host.changes()
	for _, a := range c.instance.animations {
		if a.name == name {
			a.over = true
		}
	}
}

func (in *instance) handles(kind reflect.Type) bool {
	for _, on := range in.handlers {
		if on.message == kind {
			return true
		}
	}
	return false
}

// advance moves the animations and timers of a script on by dt seconds. What
// they start begins in the next update.
func (h *Host) advance(id int, in *instance, dt float64) {
	for _, a := range in.animations {
		if a.over {
			continue
		}
		if a.at += dt; a.at >= a.seconds {
			a.over = true
			a.step(in.ctx, a.curve(1))
		} else {
			a.step(in.ctx, a.curve(a.at/a.seconds))
		}
	}
	var running []*animation
	for _, a := range in.animations {
		if !a.over {
			running = append(running, a)
		}
	}
	in.animations = running

	var waiting []*timer
	for _, t := range in.timers {
		if t.left -= dt; t.left > 0 {
			waiting = append(waiting, t)
		} else {
			h.waiting = append(h.waiting, letter{script: id, message: t.message})
		}
	}
	in.timers = waiting
}

// Settle takes all animations of a script to their end, because they cannot go
// on in another host. It does the same for those that they start, but only once
// for each name, or an animation that starts itself again would never end.
func (h *Host) Settle(id int) (err error) {
	defer catch(&err)
	in, err := h.get(id)
	if err != nil {
		return err
	}
	settled := map[string]bool{}
	for len(in.animations) > 0 {
		running := in.animations
		in.animations = nil
		for _, a := range running {
			if a.over || settled[a.name] {
				continue
			}
			settled[a.name] = true
			a.over = true
			a.step(in.ctx, a.curve(1))
		}
	}
	return nil
}

// saveTimers returns the timers as plain data.
func (in *instance) saveTimers() ([]api.Timer, error) {
	var timers []api.Timer
	for _, t := range in.timers {
		v, err := value.Of(t.message)
		if err != nil {
			return nil, err
		}
		timers = append(timers, api.Timer{Left: t.left, Type: reflect.TypeOf(t.message).String(), Message: v})
	}
	return timers, nil
}

// restoreTimers does the opposite. The type of a message is found among those
// that the script handles.
func (in *instance) restoreTimers(timers []api.Timer) (warnings []string) {
	for _, t := range timers {
		restored := false
		for _, on := range in.handlers {
			if on.message.String() != t.Type {
				continue
			}
			message := reflect.New(on.message)
			if err := value.Into(t.Message, message.Interface()); err != nil {
				break
			}
			in.timers = append(in.timers, &timer{t.Left, message.Elem().Interface()})
			restored = true
			break
		}
		if !restored {
			warnings = append(warnings, fmt.Sprintf("the %s it was waiting for no longer fits", t.Type))
		}
	}
	return warnings
}
