package scripting

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// These stand for what a compiled package can list.

type Mine struct{ Other *Theirs }

type Theirs struct{}

type Doing struct{}

func (*Doing) Do(func(map[string][]Theirs)) {}

func Fine(script.Subject, script.Vec2, func(time.Duration) error) script.Loader {
	return script.Loader{}
}

func WithContext(script.Context) {}

func WithTheirs(...Theirs) {}

type VoiceRef struct{ script.Ref[script.Voice] }

func WithRef([]script.Ref[script.Voice]) {}

func TestTypesThatExistTwice(t *testing.T) {
	check := func(one any) error {
		path, name, err := api.Exported(one)
		require.NoError(t, err)
		return checkShared(path+"."+name, api.TypeGiven(one), func(typ reflect.Type) bool {
			return typ.PkgPath() == apiPath || !strings.Contains(typ.PkgPath(), ".")
		})
	}
	assert.NoError(t, check(Fine))
	assert.NoError(t, check(Theirs{}), "the type itself is shared by listing it")
	assert.NoError(t, check(VoiceRef{}))
	for problem, one := range map[string]any{
		"scripting.WithContext has a script.Context: a compiled package takes a script.Subject or a script.InGame": WithContext,
		"scripting.WithTheirs has a scripting.Theirs: its package must call script.Compile too":                    WithTheirs,
		"scripting.Mine has a scripting.Theirs":                                                                    Mine{},
		"scripting.Doing has a scripting.Theirs":                                                                   Doing{},
		"]: give that a name in its package, as in type ThingRef struct{ script.Ref[Thing] }":                      WithRef,
	} {
		assert.ErrorContains(t, check(one), problem)
	}
}

func TestWhatCannotBeCompiled(t *testing.T) {
	for problem, one := range map[string]any{
		"nil has no type":                           nil,
		"string is not a type with a name":          "text",
		"func1 is not a function with a name":       func() {},
		"Host).Names is not a function with a name": (*script.Host).Names,
	} {
		_, _, err := api.Exported(one)
		assert.ErrorContains(t, err, problem)
	}
	assert.Panics(t, func() { script.Compile(Fine, nil) })
	assert.Empty(t, api.Compiled(), "not even a part of it")
	path, name, err := api.Exported((*script.System)(nil))
	assert.NoError(t, err)
	assert.Equal(t, []string{apiPath, "System"}, []string{path, name})
}
