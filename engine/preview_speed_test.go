package engine

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// BenchmarkPreview changes one piece of a quilt, whose preview shows each of its pieces in 3D
// and sends all of them a message. Only the changed one makes another mesh. Besides the whole
// time for a change it gives that of its parts: edit is the real game taking the data, update
// the preview taking it and its scripts seeing it, and draw the picture.
func BenchmarkPreview(b *testing.B) {
	if testing.Short() {
		b.Skip("it needs a window")
	}
	for _, c := range []struct{ wide, high, quilts int }{{12, 9, 1}, {15, 15, 1}, {15, 15, 10}} {
		b.Run(fmt.Sprintf("Pieces=%d/Quilts=%d", c.wide*c.high, c.quilts), func(b *testing.B) {
			changeQuilt(b, c.wide, c.high, c.quilts)
		})
	}
}

// changeQuilt changes a quilt in a game that has some of the same size.
func changeQuilt(b *testing.B, wide, high, quilts int) {
	g, v := previewed(b, "testdata/world")
	edit := func(e data.Edit) { require.NoError(b, g.EditData(e)) }
	field := func(name api.FieldName, to any) api.Field {
		v, err := value.Of(to)
		require.NoError(b, err)
		return api.Field{Name: name, Value: v}
	}
	pieces := make([]scripts.QuiltPiece, wide*high)
	for i := range pieces {
		pieces[i] = scripts.QuiltPiece{Cloth: "wool", Height: float64(i%5) / 10}
	}
	for i := range quilts - 1 {
		edit(data.Add{Table: "quilts", Entry: api.DataEntry{
			Key: api.NewEntryKey(fmt.Sprint("other-", i)), Fields: []api.Field{field("Wide", wide), field("Pieces", pieces)},
		}})
	}
	set := func(f api.Field) data.Edit {
		return data.SetField{Table: "quilts", Key: "one", Field: f.Name, Value: f.Value}
	}
	edit(set(field("Wide", wide)))
	var changes [2]data.Edit
	for i := range changes {
		pieces[len(pieces)/2].Height = 1 + float64(i)
		changes[i] = set(field("Pieces", pieces))
	}
	edit(changes[0])
	v.ask("quilts", "one")
	v.wants.Surface, v.wants.Size = true, image.Pt(1280, 720)
	waitForPreview(b, g)

	parts := []struct {
		name string
		do   func(times int)
		took time.Duration
	}{
		{name: "edit", do: func(times int) { edit(changes[times%2]) }},
		{name: "update", do: func(int) { g.previews.update(g) }},
		{name: "draw", do: func(int) { require.True(b, window.Do(func() { g.previews.draw(g) })) }},
	}
	times := 0
	change := func() {
		times++
		next := *v.wants // it is another one for every message
		next.Data++
		v.wants = &next
		for i := range parts {
			from := time.Now()
			parts[i].do(times)
			parts[i].took += time.Since(from)
		}
	}
	change() // loads what is shown for the first time
	for i := range parts {
		parts[i].took = 0
	}
	for b.Loop() {
		change()
	}
	for _, part := range parts {
		b.ReportMetric(part.took.Seconds()*1000/float64(b.N), part.name+"-ms")
	}
	require.Empty(b, strings.Join(v.problems, ""))
	require.Len(b, g.previews.of(0).game.current.scene.Entities(), len(pieces)+1)
}
