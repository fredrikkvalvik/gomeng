package script

import (
	"iter"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// InGame is what is in a running game: the Context of a script, an Entity or the Game itself.
type InGame interface{ Game() Game }

// Find returns the entity that has a script or a component of a type, or false if there is
// none. One in the current scene comes before one in the global scene. It is for what there is
// one of: if there are more, it returns the first and warns.
//
//	hero, ok := script.Find[Hero](ctx)
func Find[T any](in InGame) (Entity, bool) { return in.Game().One(wanted[T]()) }

// All goes through all entities that have a script or a component of a type. Do not keep the
// entities: look again in the next update, or keep their Refs.
//
//	for enemy := range script.All[Enemy](ctx) {
//		ctx.Send(enemy.Ref(), Damage{Amount: 1})
//	}
//
// The pointer is to the component itself, so a system can change it. For components of the
// engine it is to a copy: change those with Set. For a script it is nil, because only the
// script changes itself: send it a message.
func All[T any](in InGame) iter.Seq2[Entity, *T] {
	return func(yield func(Entity, *T) bool) {
		in.Game().Each(wanted[T](), func(on Entity, component any) bool {
			c, _ := component.(*T)
			return yield(on, c)
		})
	}
}

// wanted says what a type is: a script has the methods of one.
func wanted[T any]() api.Wanted {
	if s, ok := any(new(T)).(Script); ok {
		return api.Wanted{Script: s.ScriptName()}
	}
	var like T
	return api.Wanted{Component: like}
}
