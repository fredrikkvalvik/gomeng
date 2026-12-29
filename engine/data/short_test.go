package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func TestShort(t *testing.T) {
	type stop struct {
		At   float64
		Rest bool
	}
	type trip struct {
		Stops []stop
		Speed float64
		Calm  bool
	}
	of := func(v any) api.Value {
		is, err := value.Of(v)
		require.NoError(t, err)
		return is
	}
	start := of(trip{Speed: 5})
	assert.Zero(t, Short(of(trip{Speed: 5}), start), "it is as it starts")

	short := Short(of(trip{Stops: []stop{{At: 1}, {Rest: true}}}), start)
	assert.Equal(t, api.Value{Kind: api.KindStruct, Fields: []api.Field{
		{Name: "Stops", Value: api.Value{Kind: api.KindList, List: []api.Value{
			{Kind: api.KindStruct, Fields: []api.Field{{Name: "At", Value: of(1.)}}},
			{Kind: api.KindStruct, Fields: []api.Field{{Name: "Rest", Value: of(true)}}},
		}}},
		{Name: "Speed", Value: of(0.)}, // or else it would be 5
	}}, short)
	back := trip{Speed: 5}
	require.NoError(t, value.Into(short, &back))
	assert.Equal(t, trip{Stops: []stop{{At: 1}, {Rest: true}}}, back)

	assert.Equal(t, of(0), Short(of(0), of(0)), "a value that is no struct stays")
	block := api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: api.BlockKindField, Value: of("burn")}, {Name: "Seconds", Value: of(0.)}}}
	list := api.Value{Kind: api.KindList, List: []api.Value{block}}
	assert.Equal(t, list, Short(list, api.Value{}), "a block can start with something else")
}
