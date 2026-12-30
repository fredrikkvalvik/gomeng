package engine

import (
	"fmt"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// useData takes what the engine itself needs from the game's data, whenever that has
// changed.
func (g *game) useData(tables []api.DataTable) {
	g.useSettings(tables)
	g.useSheets(tables)
	g.useActions(tables)
}

// useActions takes the actions from the game's data. An entry without inputs, as one is
// when it is new in the editor, leaves an action as it is.
func (g *game) useActions(tables []api.DataTable) {
	g.actions = api.NewActions(g.lacksAction)
	at := slices.IndexFunc(tables, func(t api.DataTable) bool { return t.Name == api.ActionTable })
	if at < 0 {
		return
	}
	for _, e := range tables[at].Entries {
		var action api.Action
		if err := value.Fill(&action, e.Fields); err != nil {
			g.logger().Error("action not used", "action", e.Key, "error", err)
			continue
		}
		if ref := api.RefTo[api.ActionRef](e.Key); len(e.Fields) > 0 || !g.actions.Knows(ref) {
			g.actions.Set(ref, action.Inputs)
		}
	}
}

// lacksAction warns once about an action that a script asks for.
func (g *game) lacksAction(action api.ActionRef) {
	if problem := fmt.Sprintf("there is no action %q", action.String()); !g.warned[problem] {
		g.warned[problem] = true
		g.logger().Warn(problem)
	}
}

// does says if an action is held as far as an entity can know. A click on a Button is
// none.
func (g *game) does(action api.ActionRef, e *scene.Entity) bool {
	return slices.ContainsFunc(g.actions.Inputs(action), func(key api.Key) bool {
		return !g.focus.clicked[key] && g.holds(key, e)
	})
}

func (c scriptContext) Held(action api.ActionRef) bool { return c.game.does(action, c.entity) }

func (c scriptContext) Axis(less, more api.ActionRef) (way float64) {
	if c.Held(less) {
		way--
	}
	if c.Held(more) {
		way++
	}
	return way
}

func (c scriptContext) Direction(left, right, up, down api.ActionRef) api.Vec2 {
	way := api.Vec2{X: c.Axis(left, right), Y: c.Axis(up, down)}
	if way.X != 0 && way.Y != 0 {
		return way.Mul(math.Sqrt2 / 2)
	}
	return way
}
