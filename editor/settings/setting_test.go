package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestDeclarationsAreChecked(t *testing.T) {
	require.NoError(t, List{on, step, step3D, way, marks, NewFamily[bool]("workbenches.*.left.hidden", "", AnyFile)}.Check())
	for _, wrong := range []struct {
		is   Declared
		says string
	}{
		{New("code-command", "", "", UserOnly), "only letters, digits and _"},
		{New("snapping.3d", true, "", AnyFile), "no digit first"},
		{New("snapping..on", true, "", AnyFile), "only letters, digits and _"},
		{New("a.b.c.d", true, "", AnyFile), "more than 3 parts"},
		{New("marks.*", true, "", AnyFile), "must have 0 parts that are a *"},
		{NewFamily[bool]("marks", "", AnyFile), "must have 1 parts that are a *"},
		{New("size", 0.0, "", AnyFile), "size starts with 0, but must be a number above 0"},
		{New("size", 5, "", AnyFile, Between(10, 20)), "size starts with 5, but must be a number from 10 to 20"},
		{New("way", "cmyk", "", AnyFile, OneOf("rgba", "hsla")), `must be "rgba" or "hsla"`},
	} {
		assert.ErrorContains(t, List{wrong.is}.Check(), wrong.says)
	}
	for _, name := range []Name{"snapping.step", "Snapping.STEP", "snapping", "snapping.step.size"} {
		assert.ErrorContains(t, List{step, New(name, true, "", AnyFile)}.Check(), "have the same name", name)
	}
}

func TestOnlyWhatFitsIsKept(t *testing.T) {
	s, f := settingsWith(t, "", "", "")
	local := func() string { return readFile(t, editorLocalFile.OnDisk(s.dir)) }
	program := New("program", "", "What to run", UserOnly)
	s.Keep(on.To(true), program.To("sh"))
	assert.Empty(t, local(), "the file is the wrong one for the program, so nothing of it is written")
	s.Keep(on.To(true), step.To(1000))
	assert.Empty(t, local(), "the step is too large")
	f.SettingsOf(paths.Nowhere).Keep(on.To(true)) // in no game, there is no file

	assert.True(t, step.Fits(0.5))
	assert.False(t, step.Fits(0.4))
	assert.False(t, step3D.Fits(0))
	s.Keep(step.To(16))
	assert.Empty(t, local(), "it is that already")
	s.Keep(step.Starting(0).To(16))
	assert.Equal(t, "[snapping]\nstep = 16.0\n", local(), "the feature starts with something else")
}

func TestAFamily(t *testing.T) {
	const others = "[marks]\nlater = 1\n"
	s, _ := settingsWith(t, "", "", others)
	assert.Empty(t, marks.Get(s))
	s.Keep(marks.To(map[string]bool{"My own": true, "a.b": true, "*": true}))
	s.Keep(marks.Of("Areas").To(true), marks.Of("*").To(false))
	assert.Equal(t, map[string]bool{"My own": true, "a.b": true, "Areas": true}, marks.Get(s))
	s.Keep(marks.To(nil))
	assert.Empty(t, marks.Get(s))
	assert.Equal(t, others, readFile(t, editorLocalFile.OnDisk(s.dir)), "what nobody knows stays")
}

func TestAnOldNameIsRead(t *testing.T) {
	s, _ := settingsWith(t, "[snapping]\nstep-3d = 2\n", "[snapping]\nstep-3d = 3\nstep_3d = 4\n", "")
	assert.Equal(t, 4., step3D.Get(s), "the new name counts")
	assert.Empty(t, s.Problems(all))

	s, f := settingsWith(t, "[snapping]\nstep-3d = 2\n", "", "[snapping]\nstep-3d = 3\n")
	assert.Equal(t, 3., step3D.Get(s))
	shown, _ := chosenIn(s.All(all), "snapping.step_3d")
	assert.Equal(t, "3", shown.Value)
	s.Keep(step3D.To(5))
	assert.Equal(t, "[snapping]\nstep_3d = 5.0\n", readFile(t, editorLocalFile.OnDisk(s.dir)))
	s.Keep(step3D.To(2))
	assert.Empty(t, readFile(t, editorLocalFile.OnDisk(s.dir)), "the user's own file has it, with its old name")
	assert.Contains(t, readFile(t, f.ConfigFile()), "step-3d = 2")
}
