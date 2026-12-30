package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Entity is an entity in the running game. Keep its Ref, not the Entity itself,
// from one update to the next: it may be gone by then.
type Entity = api.Entity

// Context is how a script talks to the engine, to the entity it is on and to
// other scripts.
type Context interface {
	api.Context

	// Send gives a message to the scripts on one entity. A message is a value
	// of any type of the game's own. If the entity is gone, nothing happens.
	// Messages arrive when all scripts have run their Update.
	Send(to EntityRef, message any)
	// Announce gives a message to every script that handles its type.
	Announce(message any)

	// Store keeps a value under a name of a to z, digits, - and _, until the next
	// time the game runs. It belongs to no saved game, so it is for what outlives
	// one, like what the player has unlocked. Only exported fields are kept.
	Store(name string, v any)
	// Recall fills what into points to with a stored value, and says if there was
	// one. Fields that no longer fit stay as they are.
	Recall(name string, into any) bool

	// After gives a message to this script when some seconds have passed. The
	// script must have a handler for it. It goes on waiting when scripts reload.
	After(seconds float64, message any)
	// Cancel forgets all messages of a type that this script still waits for from
	// After. What is in the one given does not matter: ctx.Cancel(Ding{}).
	Cancel(message any)
	// Animate calls step on every update until some seconds have passed. t goes
	// from 0 to 1 the way the curve says. In the last call it is what the curve gives
	// for 1, which is exactly 1 for Linear, EaseOut and the like. An animation with
	// the same name on the same script is stopped first. When scripts reload, step
	// gets its last call at once.
	Animate(name string, seconds float64, curve func(t float64) float64, step func(ctx Context, t float64))
	// StopAnimation stops an animation where it is.
	StopAnimation(name string)
}

// Receiver is implemented by scripts that react to messages.
type Receiver interface {
	// Handlers lists the methods that take messages, each wrapped in On. It is
	// called once, when the script is made.
	Handlers() []Handler
}

// Handler is a method that takes one type of message.
type Handler struct {
	message reflect.Type
	handle  func(ctx Context, message any)
}

// On makes a Handler of a method. It gets the messages that have the type of
// its second argument, both those sent to its entity and those announced.
func On[M any](method func(ctx Context, message M)) Handler {
	return Handler{
		message: reflect.TypeFor[M](),
		handle:  func(ctx Context, message any) { method(ctx, message.(M)) },
	}
}

// scriptContext adds messages to what the engine offers.
type scriptContext struct {
	api.Context
	host     *Host
	instance *instance
}

func (c scriptContext) Send(to EntityRef, message any) {
	c.host.waiting = append(c.host.waiting, letter{to: to.String(), message: message})
}

func (c scriptContext) Announce(message any) {
	c.host.waiting = append(c.host.waiting, letter{toAll: true, message: message})
}

// letter is a message on its way.
type letter struct {
	to      string // the ID of an entity
	script  int    // the only script that gets it, from After, or 0
	toAll   bool
	quiet   bool // it is fine if nothing handles it
	message any
}

// delivery is a message that has reached one handler of one script.
type delivery struct {
	script  int
	handle  func(ctx Context, message any)
	message any
	timer   bool // it is from After
}

// Post sends a message from the engine to the scripts on one entity, or to all
// scripts if entity is empty. Its type is
// one of those in engine/api. Nothing has to handle it.
func (h *Host) Post(entity string, message any) error {
	h.waiting = append(h.waiting, letter{to: entity, toAll: entity == "", quiet: true, message: message})
	return nil
}

// Handles says if a script on an entity handles messages of the type that
// message has.
func (h *Host) Handles(entity string, message any) (bool, error) {
	kind := reflect.TypeOf(message)
	for _, id := range h.byEntity[entity] {
		if h.live[id].handles(kind) {
			return true, nil
		}
	}
	return false, nil
}

// Waiting returns how many messages have not been delivered yet.
func (h *Host) Waiting() (int, error) { return len(h.waiting) + len(h.round), nil }

// Deliver hands out the messages that are waiting, in the order they were
// sent. Messages sent meanwhile wait for the next call. It stops at a script
// that fails, which Receiving names; the next call goes on after it. The
// warnings are about messages that nothing handles, once for each type.
func (h *Host) Deliver() (warnings []string, err error) {
	defer catch(&err)
	if len(h.round) == 0 {
		letters := h.waiting
		h.waiting = nil
		for _, l := range letters {
			h.round = append(h.round, h.address(l)...)
		}
	}
	for len(h.round) > 0 {
		d := h.round[0]
		h.round = h.round[1:]
		if in, ok := h.live[d.script]; ok && !in.stopped {
			h.receiving = d.script
			d.handle(in.ctx, d.message)
		}
	}
	warnings = h.warnings
	h.warnings = nil
	return warnings, nil
}

// Receiving returns the script that got a message last.
func (h *Host) Receiving() (int, error) { return h.receiving, nil }

// Drop forgets all messages that have not been delivered.
func (h *Host) Drop() error {
	h.waiting, h.round = nil, nil
	return nil
}

// address finds the handlers for a message.
func (h *Host) address(l letter) []delivery {
	kind := reflect.TypeOf(l.message)
	var out []delivery
	if l.script != 0 {
		in, there := h.live[l.script]
		if !there {
			return nil
		}
		for _, on := range in.handlers {
			if on.message == kind {
				out = append(out, delivery{l.script, on.handle, l.message, true})
			}
		}
	} else if l.toAll {
		for _, s := range h.listeners[kind] {
			out = append(out, delivery{s.script, s.handle, l.message, false})
		}
	} else {
		scripts, there := h.byEntity[l.to]
		if !there {
			return nil
		}
		for _, id := range scripts {
			for _, on := range h.live[id].handlers {
				if on.message == kind {
					out = append(out, delivery{id, on.handle, l.message, false})
				}
			}
		}
	}
	if len(out) == 0 && !l.quiet && !h.warned[kind] {
		h.warned[kind] = true
		if l.toAll {
			h.warnings = append(h.warnings, fmt.Sprintf("%T was announced, but no script handles it", l.message))
		} else {
			h.warnings = append(h.warnings, fmt.Sprintf("%T was sent to entity %s, but no script on it handles it", l.message, l.to))
		}
	}
	return out
}

// listener is a handler and the script it belongs to.
type listener struct {
	script int
	handle func(ctx Context, message any)
}

// listen makes the handlers of a script known. Scripts get announcements in
// the order of their IDs, also when one of them is made again.
func (h *Host) listen(id int, in *instance) {
	entity := in.ctx.Ref().String()
	h.byEntity[entity] = insert(h.byEntity[entity], id, func(other int) int { return other })
	for _, on := range in.handlers {
		h.listeners[on.message] = insert(h.listeners[on.message], listener{id, on.handle}, func(l listener) int { return l.script })
	}
}

// unlisten undoes listen.
func (h *Host) unlisten(id int, in *instance) {
	entity := in.ctx.Ref().String()
	h.byEntity[entity] = without(h.byEntity[entity], id, func(other int) int { return other })
	if len(h.byEntity[entity]) == 0 {
		delete(h.byEntity, entity)
	}
	for _, on := range in.handlers {
		h.listeners[on.message] = without(h.listeners[on.message], id, func(l listener) int { return l.script })
	}
}

// insert adds v to a list in the order of script IDs. New scripts have the
// highest ID, so it is usually put last.
func insert[T any](list []T, v T, id func(T) int) []T {
	at := len(list)
	for at > 0 && id(list[at-1]) > id(v) {
		at--
	}
	list = append(list, v)
	copy(list[at+1:], list[at:])
	list[at] = v
	return list
}

// without returns the list without what belongs to a script.
func without[T any](list []T, script int, id func(T) int) []T {
	var left []T
	for _, v := range list {
		if id(v) != script {
			left = append(left, v)
		}
	}
	return left
}
