package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func ofHero(name string) AnimationRef { return AnimationOf(RefTo[SheetRef]("hero"), name) }

func TestAnimationRef(t *testing.T) {
	walk := ofHero("walk")
	assert.Equal(t, "hero/walk", walk.String())
	assert.Equal(t, "walk", walk.own())
	assert.Equal(t, "up/down", ofHero("up/down").own(), "only a key has no slash")
	other := RefTo[SheetRef]("other")
	assert.Equal(t, RefTo[SheetRef]("hero"), (&Sprite{Sheet: other, Animation: walk}).Shown())
	assert.Equal(t, other, (&Sprite{Sheet: other}).Shown())
	assert.False(t, AnimationRef{}.Sheet().IsSet())
	assert.Equal(t, RefName("villain/walk"), walk.RefersTo().In("villain", walk.name))
}

func TestModelAnimationRef(t *testing.T) {
	whale, rock := RefTo[ModelRef]("assets/sea/whale.glb"), RefTo[ModelRef]("rock.glb")
	swim := ModelAnimationOf(whale, "Fin|up: 1/2")
	assert.Equal(t, "assets/sea/whale.glb:Fin|up: 1/2", swim.String())
	assert.Equal(t, "Fin|up: 1/2", swim.Name(), "only a path has no colon")
	assert.Equal(t, whale, swim.Model())
	assert.Equal(t, whale, (&Model{File: rock, Animation: swim}).Shown())
	assert.Equal(t, rock, (&Model{File: rock}).Shown())
	assert.False(t, ModelAnimationRef{}.Model().IsSet())
	assert.False(t, swim.RefersTo().IsFile())
}

func TestSpritePlays(t *testing.T) {
	frames := func(s Sprite, a Animation, dt float64) (got []int) {
		for range 6 {
			s.Advance(a, dt)
			got = append(got, s.Frame)
		}
		return got
	}
	assert.Equal(t, []int{0, 1, 1, 2, 2, 0}, frames(Sprite{}, Animation{Frames: 3, Rate: 10}, 0.05))
	assert.Equal(t, []int{0, 1, 1, 2, 2, 2}, frames(Sprite{}, Animation{Frames: 3, Rate: 10, Once: true}, 0.05))
	assert.Equal(t, []int{1, 2, 0, 1, 2, 0}, frames(Sprite{}, Animation{Frames: 3, Rate: 10}, 0.4), "several at once")
	for name, still := range map[string]Animation{
		"no rate": {Frames: 3}, "back in time": {Frames: 3, Rate: -10}, "one frame": {Frames: 1, Rate: 10}, "no frames": {Rate: 10},
	} {
		assert.Equal(t, []int{2, 2, 2, 2, 2, 2}, frames(Sprite{Frame: 2}, still, 1), name)
	}
}

func TestPlay(t *testing.T) {
	walk, run := Animation{Frames: 4, Rate: 10}, Animation{Frames: 2, Rate: 10}
	s := Sprite{Animation: ofHero("stand"), Frame: 1}
	s.Play(ofHero("walk"))
	assert.Zero(t, s.Frame, "it starts from the beginning")
	s.Advance(walk, 0.25)
	s.Play(ofHero("walk"))
	s.Advance(walk, 0.05)
	assert.Equal(t, 3, s.Frame, "it plays already")

	s.Advance(walk, 0.05)
	s.Play(ofHero("run"))
	s.Advance(run, 0.05)
	assert.Zero(t, s.Frame, "with no time left over from the other")

	s = Sprite{Animation: ofHero("walk"), Frame: 3}
	s.Animation = ofHero("white")
	assert.Equal(t, 3, s.Frame, "only Play starts over")
	s.Advance(run, 0.05)
	assert.Zero(t, s.Frame, "it has become shorter")
}

func TestTheRateChangesWhilePlaying(t *testing.T) {
	s := Sprite{Animation: ofHero("walk")}
	s.Advance(Animation{Frames: 9, Rate: 1}, 0.9)
	s.Advance(Animation{Frames: 9, Rate: 100}, 0.001)
	assert.Equal(t, 1, s.Frame, "it does not jump")
}
