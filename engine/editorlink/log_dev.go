//go:build dev

package editorlink

import (
	"context"
	"log"
	"log/slog"
	"os"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// logHandler sends what the game logs to the editor. It does so at once, not
// from a queue, so that the last messages before a crash arrive too.
type logHandler struct {
	conn  *protocol.Conn
	attrs []slog.Attr
	lost  slog.Handler // for when the editor is gone
}

// logToEditor makes the handler the one for everything that uses slog. The log
// package keeps printing, because slog would lose its errors among the rest.
func logToEditor(conn *protocol.Conn) {
	slog.SetDefault(slog.New(logHandler{conn: conn, lost: slog.NewTextHandler(os.Stderr, nil)}))
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags)
}

func (h logHandler) Enabled(_ context.Context, level slog.Level) bool { return level >= slog.LevelInfo }

func (h logHandler) Handle(ctx context.Context, r slog.Record) error {
	m := protocol.Log{Time: r.Time, Level: r.Level}
	text := strings.Builder{}
	text.WriteString(r.Message)
	add := func(a slog.Attr) bool {
		v := a.Value.Resolve()
		e, isEntity := v.Any().(*scene.Entity)
		switch {
		case isEntity:
			m.Entity = e.ID()
		case a.Key == "script":
			m.Script = api.NewScriptName(v.String())
		case a.Key == "error" || a.Key == "detail":
			text.WriteString(": " + v.String())
		default:
			text.WriteString(" " + a.Key + "=" + v.String())
		}
		return true
	}
	for _, a := range h.attrs {
		add(a)
	}
	r.Attrs(add)
	m.Text = text.String()
	if h.conn.Send(m) != nil {
		return h.lost.WithAttrs(h.attrs).Handle(ctx, r)
	}
	return nil
}

func (h logHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	h.attrs = slices.Concat(h.attrs, attrs)
	return h
}

// WithGroup leaves the group out: the editor shows a line of text.
func (h logHandler) WithGroup(string) slog.Handler { return h }
