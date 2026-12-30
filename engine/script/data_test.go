package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// lamp is wrong: it is a script and data.
type lamp struct{ Bright bool }

func (l *lamp) ScriptName() string { return "Lamp" }

func (l *lamp) Update(ctx Context, dt float64) {}

func TestATypeIsAScriptOrData(t *testing.T) {
	defer delete(registry, "Lamp")
	defer delete(dataTables, typeOf[lamp]())
	const problem = "script: github.com/fredrikkvalvik/gomeng/engine/script.lamp is registered as the script Lamp and as the type of data lamps: use two types"
	asScript, asData := func() { Register(func() Script { return &lamp{} }) }, func() { RegisterData("lamps", func() lamp { return lamp{} }) }
	asScript()
	assert.PanicsWithValue(t, problem, asData)
	delete(registry, "Lamp")
	asData()
	assert.PanicsWithValue(t, problem, asScript)
}

func TestDataWithAKeyOfItsOwn(t *testing.T) {
	type door struct{ Key string }
	assert.PanicsWithValue(t, "script: the type of data doors cannot have a field Key, because files have the key of an entry there",
		func() { RegisterData("doors", func() door { return door{} }) })
}
