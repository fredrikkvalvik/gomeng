package trajectory

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// use lets the tool act on a trajectory that goes from the left to the right, 8 units long. It
// returns what that makes of it, and what the tool shows then.
func use(t *testing.T, w Trajectory, selected []api.MarkName, act api.ToolAct) (Trajectory, api.ToolAnswer) {
	t.Helper()
	fields, err := value.DataFields(&w)
	require.NoError(t, err)
	answer, err := script.NewHost().RunTool(api.ToolCall{
		Tool: api.NewToolID(reflect.TypeFor[Trajectory]().PkgPath() + ".Trajectory/Way"), Fields: fields, Selected: selected, Act: act,
		Handles: []api.PreviewHandle{{Name: "From", Place: api.Vec3{X: -4}}, {Name: "To", Place: api.Vec3{X: 4}}},
	})
	require.NoError(t, err)
	require.NoError(t, value.Fill(&w, answer.Changed))
	return w, answer
}

func click(id api.ControlID, at ...api.Vec3) api.ToolAct {
	return api.ToolAct{Kind: api.ToolClick, ID: id, Places: at}
}

func TestDragAPoint(t *testing.T) {
	w := Trajectory{Shape: []Point{{Along: 0.5, Arc: 0.25}}}
	w, look := use(t, w, []api.MarkName{"Point 1"}, api.ToolAct{Kind: api.ToolDrag, ID: "Point 1", Places: []api.Vec3{{X: 0.25, Y: 0.375}}})
	assert.Equal(t, []Point{{Along: 0.25, Arc: 0.375}}, w.Shape)

	handle, line := look.Marks[1], look.Marks[0]
	require.Equal(t, api.ToolHandle, handle.Kind)
	assert.Equal(t, api.Vec3{X: -2, Y: -3}, handle.Plane.At(0.25, 0.375), "up is less in 2D")
	assert.Contains(t, line.Points, api.Vec3{X: -2, Y: -3}, "the line goes through the point")
	assert.Equal(t, api.Vec3{X: 4}, line.Points[len(line.Points)-1])
	assert.Len(t, look.Marks[2].Points, 21)
}

func TestAWayFromTheMiddle(t *testing.T) {
	answer, err := script.NewHost().RunTool(api.ToolCall{
		Tool:    api.NewToolID(reflect.TypeFor[Trajectory]().PkgPath() + ".Trajectory/Way"),
		Handles: []api.PreviewHandle{{Name: "To", Place: api.Vec3{X: 4}}},
	})
	require.NoError(t, err)
	way := answer.Marks[0].Points
	assert.Equal(t, api.Vec3{}, way[0])
	assert.Equal(t, api.Vec3{X: 4}, way[len(way)-1])
}

func TestAddAndDeletePoints(t *testing.T) {
	w, look := use(t, Trajectory{}, nil, click("Way", api.Vec3{X: 2}))
	assert.Equal(t, []Point{{Along: 0.75}}, w.Shape)
	assert.Equal(t, []api.MarkName{"Point 1"}, look.Selected)
	w, look = use(t, w, nil, click("Way", api.Vec3{X: -2}))
	assert.Equal(t, []Point{{Along: 0.25}, {Along: 0.75}}, w.Shape)
	assert.Equal(t, []api.MarkName{"Point 1"}, look.Selected)

	one, look := use(t, w, []api.MarkName{"Point 2"}, api.ToolAct{Kind: api.ToolDelete})
	assert.Equal(t, []Point{{Along: 0.25}}, one.Shape)
	assert.True(t, look.Selects)
	assert.Empty(t, look.Selected)
	one, _ = use(t, w, []api.MarkName{"Point 1"}, click("Delete the point"))
	assert.Equal(t, []Point{{Along: 0.75}}, one.Shape)
}

func TestReadyMadeShapes(t *testing.T) {
	w, _ := use(t, Trajectory{Speed: 3}, nil, click("Shape/Bounce"))
	assert.Len(t, w.Shape, 3)
	w, _ = use(t, w, nil, click("Shape/Straight"))
	assert.Equal(t, 3.0, w.Speed)
	assert.Empty(t, w.Shape)
}

func TestAPaceThatDoesNotArrive(t *testing.T) {
	says := func(w Trajectory) (texts []string) {
		_, look := use(t, w, nil, api.ToolAct{})
		for _, c := range look.Controls {
			if c.Kind == api.ToolText {
				texts = append(texts, c.Label)
			}
		}
		return texts
	}
	assert.Empty(t, says(Trajectory{Pace: script.Curve{{}, {At: 1, Value: 1}}}))
	assert.Len(t, says(Trajectory{Pace: script.Curve{{}, {At: 1, Value: 0.5}}}), 1)
}
