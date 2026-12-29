package scene

import "math"

// Limits says between which values a number can be, or each number of a vector.
type Limits struct {
	Least, Most float64
	Above       bool // it has to be more than Least
	Whole       bool // it can only be a whole number, also in a field for others
}

const (
	// WidestAngle is the largest angle that a Camera3D can see. At 180 degrees there is no
	// picture.
	WidestAngle = 170
	// LargestView is how many pixels the picture of a View3D has at most in each direction.
	LargestView = 4096
)

var (
	notNegative = Limits{Most: math.Inf(1)}
	positive    = Limits{Most: math.Inf(1), Above: true}
)

// componentLimits has the limits of fields by the component and the field. The game checks
// what a component is as a whole, and a test compares the two.
var componentLimits = map[string]map[string]Limits{
	"Area":     {"Size": notNegative},
	"Button":   {"Size": notNegative, "Edge": notNegative},
	"Camera":   {"Zoom": positive},
	"Camera3D": {"Angle": {Most: WidestAngle}, "Far": positive, "Height": positive},
	"Light":    {"Strength": notNegative, "Reach": notNegative},
	"Music":    {"Volume": {Most: 1}},
	"Panel":    {"Size": notNegative, "Edge": notNegative},
	"Shape":    {"Size": notNegative},
	"Text":     {"Size": notNegative, "Width": notNegative},
	"Theme":    {"TextSize": notNegative},
	// The Size is that of its Rows, see ResizeTiles.
	"Tilemap": {"Size": {Least: 1, Most: mostTiles, Whole: true}, "CellSize": {Least: 1, Most: math.Inf(1), Whole: true}},
	"View3D":  {"Size": positive, "Pixels": {Most: LargestView}},
}

// LimitsOf returns the limits of a field of a component. Most have none.
func LimitsOf(component, field string) Limits {
	if l, ok := componentLimits[component][field]; ok {
		return l
	}
	return Limits{Least: math.Inf(-1), Most: math.Inf(1)}
}
