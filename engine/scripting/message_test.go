package scripting_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
)

// talk is a set of entities with a Talker each.
type talk struct {
	t       *testing.T
	manager *scripting.Manager
	logs    bytes.Buffer // of the engine
}

func newTalk(t *testing.T) *talk {
	k := &talk{t: t, manager: newManager(t)}
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&k.logs, nil)))
	return k
}

func (k *talk) add(id, say, to string) (*entity, int) {
	k.t.Helper()
	e := &entity{id: id}
	script, err := k.manager.Attach("Talker", []api.Field{
		{Name: "Say", Value: valueOf(k.t, say)}, {Name: "To", Value: api.RefTo[api.EntityRef](to).Value()},
	}, e)
	require.NoError(k.t, err)
	k.t.Cleanup(func() { k.manager.Remove(script) })
	return e, script
}

func TestSendReachesOneEntity(t *testing.T) {
	k := newTalk(t)
	a, _ := k.add("a", "ping", "b")
	b, _ := k.add("b", "", "")
	c, _ := k.add("c", "", "")
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, []string{"updated", "pong from b"}, a.logs, "the answer comes in the same update")
	assert.Equal(t, []string{"updated", "ping from a"}, b.logs, "messages come after all updates")
	assert.Equal(t, []string{"updated"}, c.logs)
}

func TestAnnounceReachesEveryone(t *testing.T) {
	k := newTalk(t)
	a, _ := k.add("a", "ping all", "")
	b, _ := k.add("b", "", "")
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, []string{"updated", "ping from a", "pong from a", "pong from b"}, a.logs)
	assert.Equal(t, []string{"updated", "ping from a"}, b.logs)
}

func TestMessageToNobody(t *testing.T) {
	k := newTalk(t)
	k.add("a", "ping", "b")
	_, b := k.add("b", "", "")
	k.manager.Remove(b)
	k.manager.Update(steady(1), nobodyNew)
	assert.Empty(t, k.logs.String(), "a message to an entity that is gone is dropped")

	k.add("c", "unheard", "a")
	k.manager.Update(steady(1), nobodyNew)
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, 1, strings.Count(k.logs.String(), "level=WARN"), k.logs.String())
	assert.Contains(t, k.logs.String(), "scripts.Unheard was sent to entity a, but no script on it handles it")
}

func TestMessagesFromTheEngine(t *testing.T) {
	k := newTalk(t)
	a, _ := k.add("a", "", "")
	k.manager.Post("a", api.Clicked{Position: api.Vec2{X: 1, Y: 2}})
	k.manager.Post("a", api.Dropped{Entity: api.RefTo[api.EntityRef]("b")})
	k.manager.Post("a", api.PointerLeft{})
	k.manager.Post("gone", api.Clicked{})
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, []string{"clicked at {1 2}", "got b", "updated"}, a.logs)
	assert.Empty(t, k.logs.String(), "nothing has to handle them")
	assert.True(t, k.manager.Handles("a", api.Clicked{}))
	assert.False(t, k.manager.Handles("a", api.Dragged{}))
	assert.False(t, k.manager.Handles("gone", api.Clicked{}))
}

func TestScriptFailingOnAMessage(t *testing.T) {
	k := newTalk(t)
	k.add("a", "ping all", "")
	b, _ := k.add("b", "panic", "")
	c, _ := k.add("c", "", "")
	k.manager.Update(steady(1), nobodyNew)
	assert.Contains(t, k.manager.Problem(), "script Talker stopped during a message: script panic: no pings")
	assert.Contains(t, c.logs, "ping from a", "the others still get the message")
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, []string{"updated"}, b.logs, "it is skipped from then on")
	assert.Equal(t, 1, strings.Count(k.logs.String(), "level=ERROR"), k.logs.String())
}

func TestEndlessConversationIsStopped(t *testing.T) {
	k := newTalk(t)
	k.add("a", "forever", "")
	b, _ := k.add("b", "", "")
	k.manager.Update(steady(1), nobodyNew)
	assert.Contains(t, k.manager.Problem(), "script Talker stopped during a message: scripts keep answering each other's messages")
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, []string{"updated", "updated"}, b.logs, "the other scripts carry on")
}

// A script that is made again, as after a reload, still gets its messages, and
// only once.
func TestMessagesAfterRestore(t *testing.T) {
	k := newTalk(t)
	a, id := k.add("a", "ping all", "")
	b, _ := k.add("b", "", "")
	k.manager.Update(steady(1), nobodyNew)
	snap, started := k.manager.Save(id)
	require.True(t, started)
	k.manager.Restore(id, snap)
	a.logs, b.logs = nil, nil
	k.manager.Update(steady(1), nobodyNew)
	assert.Equal(t, []string{"updated", "ping from a", "pong from a", "pong from b"}, a.logs)
	assert.Equal(t, []string{"updated", "ping from a"}, b.logs)
}
