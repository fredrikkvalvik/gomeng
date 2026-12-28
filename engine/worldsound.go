package engine

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// This is what sounds have to do with scenes and entities.

// groupVolume is the volume that a scene has given to a group of sounds.
type groupVolume struct {
	now, target float64
	left        float64 // seconds until it is there
}

func (v *groupVolume) pass(dt float64) {
	if dt >= v.left {
		v.now, v.left = v.target, 0
		return
	}
	v.now += (v.target - v.now) * dt / v.left
	v.left -= dt
}

// groupVolume returns how loud a group is, with what all running scenes say.
func (g *game) groupVolume(name string) float64 {
	volume := 1.
	for _, w := range g.worlds() {
		if group := w.groups[name]; group != nil {
			volume *= group.now
		}
	}
	return volume
}

// hear lets dt seconds of the player's time pass for all sounds.
func (g *game) hear(dt float64) {
	if err := g.sounds.want(g.music); err != nil {
		g.logger().Error("music not played", "error", err)
		g.music = nil // or it would be said on every update
	}
	worlds := g.worlds()
	for _, w := range worlds {
		for _, group := range w.groups {
			group.pass(dt)
		}
	}
	for _, v := range g.sounds.voices {
		if v.leaving {
			continue // it stays as it was, whatever the next scene says
		}
		if v.world != nil && !slices.Contains(worlds, v.world) {
			if v.sound.Loop {
				v.leave()
			}
			continue
		}
		v.group = g.groupVolume(v.sound.Group)
		if v.world == nil || !v.sound.Loop {
			continue
		}
		if e := v.world.scene.Entity(v.entity); e == nil {
			v.leave()
		} else {
			v.still = g.speed == 0 && !e.IsRealtime()
		}
	}
	if err := g.sounds.update(dt); err != nil {
		g.logger().Error("sound not played", "error", err)
	}
}

// saveSounds adds to a state what a world has to do with sounds.
func (g *game) saveSounds(w *world, state *scene.State) {
	for _, v := range g.sounds.voices {
		if v.world == w && v.sound.Loop && !v.leaving {
			state.Loops = append(state.Loops, scene.LoopState{ID: v.id, Entity: v.entity, Sound: v.sound, At: v.at, Level: v.level})
		}
	}
	if len(w.groups) > 0 {
		state.Groups = map[string]float64{}
	}
	for name, group := range w.groups {
		state.Groups[name] = group.target
	}
}

// resumeSounds lets the loops of a state go on in the world that was made from
// it.
func (g *game) resumeSounds(w *world) {
	for _, loop := range w.loops {
		sound, err := g.sounds.check(loop.Sound)
		if err == nil && w.scene.Entity(loop.Entity) != nil {
			// The file may be shorter now.
			if loop.At >= g.sounds.files[sound.File].seconds {
				loop.At = sound.LoopFrom
			}
			err = g.sounds.begin(&voice{id: loop.ID, sound: sound, world: w, entity: loop.Entity, at: loop.At, level: loop.Level, group: 1})
		}
		if err != nil {
			g.logger().Warn("a sound does not go on", "error", err)
		}
	}
	w.loops = nil
}

func groupsOf(state scene.State) map[string]*groupVolume {
	groups := map[string]*groupVolume{}
	for name, volume := range state.Groups {
		groups[name] = &groupVolume{now: volume, target: volume}
	}
	return groups
}
