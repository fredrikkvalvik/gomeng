package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Here this package is one that calls Compile.

// Stone is data of a package.
type Stone struct{ Weight float64 }

type StoneRef struct{ Ref[Stone] }

// Sling is a component that refers to it.
type Sling struct{ Stone StoneRef }

// heap is data that refers to it as nobody should.
type heap struct{ Stones []Ref[Stone] }

func TestAPackageThatBreaksARule(t *testing.T) {
	Compile(Stone{}, StoneRef{})
	addSling := func() { RegisterComponent(func() Sling { return Sling{} }) }
	assert.PanicsWithValue(t, "script: component script.Sling: Stone: it refers to Stone, which is not registered as data: call RegisterData for it first", addSling)

	defer delete(dataTables, typeOf[Stone]())
	RegisterData("stones", func() Stone { return Stone{Weight: 1} })
	assert.NotPanics(t, addSling)
	h := NewHost()
	_, err := h.Types()
	require.NoError(t, err)

	defer delete(dataTables, typeOf[heap]())
	RegisterData("heaps", func() heap { return heap{} })
	_, err = h.Types()
	assert.ErrorContains(t, err, "type of data heaps: field Stones: it refers to Stone of a compiled package: use the reference that the package has, such as type StoneRef struct{ script.Ref[Stone] }")

	defer delete(registry, "Lamp")
	Register(func() Script { return &lamp{} })
	assert.Equal(t, []api.ScriptName{"Lamp"}, Bring().Scripts, "which scripting refuses")
}

// A dev build hands over only what is from a compiled package.
func TestTakingOverWhatPackagesBring(t *testing.T) {
	Compile(Stone{}, StoneRef{})
	RegisterData("stones", func() Stone { return Stone{Weight: 1} })
	brought := Bring()
	delete(dataTables, typeOf[Stone]())
	at := -1
	for i, d := range brought.Data {
		if d.Name == "stones" {
			at = i
		}
	}
	require.GreaterOrEqual(t, at, 0)
	brought.Data, brought.Blocks = brought.Data[at:at+1], nil
	defer delete(dataTables, typeOf[Stone]())
	takeOver(brought)

	const problem = "script.Ref[script.Stone] is only for the package of Stone: use the reference that it has, such as type StoneRef struct{ script.Ref[Stone] }, and a function of it for all entries"
	assert.PanicsWithValue(t, problem, func() { AllData[Stone]() })
	assert.PanicsWithValue(t, problem, func() { refTo[Stone]("pebble") })
	assert.PanicsWithValue(t, tooSoon, func() { StoneRef{}.Get() })
}

// The scripts of the game know nothing of a preview that runs in the package.
func TestWhatThePreviewOfAPackageCannotDo(t *testing.T) {
	p := previewContext{compiledContext{}, &preview{}}
	assert.PanicsWithValue(t, "the preview of a package that calls script.Compile cannot use Add, because it has no scripts", func() { p.Add(&lamp{}, Vec2{}) })
	assert.PanicsWithValue(t, "the preview of a package that calls script.Compile cannot use Announce: use Send or Show", func() { p.Announce("hello") })
}
