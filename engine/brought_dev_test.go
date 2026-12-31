//go:build dev

package engine

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// The game of these scripts has data with the name of one that the scripts of this program
// have, which do not count.
const teller = `package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
)

func Host() *script.Host { return script.NewHost(breeze.New(breeze.Settings{})) }

func init() {
	script.Register(func() script.Script { return &Teller{} })
	script.RegisterData("days", func() Day { return Day{Name: "a day"} })
}

type Day struct {
	Name string
	Gust breeze.GustRef
}

type Teller struct {
	Day  script.Ref[Day]
	Says string
	Way  script.Vec2
}

func (t *Teller) ScriptName() string { return "Teller" }

func (t *Teller) Update(ctx script.Context, dt float64) {
	day, _ := t.Day.Get()
	t.Says, t.Way = day.Name, breeze.WayOf(day.Gust)
}
`

const tellerScene = `format = 1

[[entity]]
id = "teller"
name = "Teller"

[[entity.component]]
type = "Script"
name = "Teller"
fields = { Day = "monday" }

[[entity.component]]
type = "breeze.Fan"
gust = "puff"
`

func TestDataOfAPackageOverAReload(t *testing.T) {
	skipIfShort(t)
	w := newWindy(t)
	w.write("scenes/main.toml", tellerScene)
	w.write("scripts/scripts.go", teller)
	w.write("data/gusts.toml", gusts)
	w.write("data/days.toml", days)
	require.NoError(t, w.start(), w.logs.String())
	is := func(name string) api.Value { return field(t, w.game, w.Entity("teller"), name) }
	until := func(done func() bool) {
		t.Helper()
		require.Eventually(t, func() bool { w.scripts.Reload(w.spawnWished); w.step(1. / 60); return done() }, 20*time.Second, 5*time.Millisecond, w.logs.String())
	}
	w.step(1)
	assert.Equal(t, textValue("a day"), is("Says"))
	assert.Equal(t, way(1, 0), is("Way"))
	assert.Equal(t, 1., placeOf(w.game, "teller"))

	w.write("scripts/scripts.go", strings.Replace(teller, `"a day"`, `"another day"`, 1))
	until(func() bool { return is("Says").String == "another day" })
	assert.Equal(t, way(1, 0), is("Way"))

	w.write("data/gusts.toml", strings.Replace(gusts, "way = [1.0, 0.0]", "way = [0.0, 7.0]", 1))
	until(func() bool { return is("Way").List[1].Float == 7 })
	before := w.Entity("teller").Transform.Position
	w.step(1)
	assert.Equal(t, before.Add(api.Vec2{Y: 7}), w.Entity("teller").Transform.Position, "the system has the new data too")
	assert.Empty(t, w.ScriptProblem())

	// A script cannot make a reference to it.
	w.write("scripts/scripts.go", strings.Replace(teller, "t.Says, t.Way", "all := script.AllData[breeze.Gust]()\n\tday.Gust = breeze.GustRef{Ref: all[0]}\n\tt.Says, t.Way", 1))
	until(func() bool { return w.ScriptProblem() != "" })
	assert.Contains(t, w.ScriptProblem(), "script.Ref[breeze.Gust] is only for the package of Gust: use the reference that it has")
	assert.NotContains(t, w.logs.String(), "level=WARN")
}
