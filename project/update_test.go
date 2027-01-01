package project

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// hub stands in for GitHub: Git gets there instead, and Go has a cache of its own. It has a
// very small engine.
type hub struct {
	t   *testing.T
	dir string
}

func newHub(t *testing.T) hub {
	t.Helper()
	h := hub{t, filepath.Join(t.TempDir(), "engine")}
	for name, value := range map[string]string{
		"GOPROXY": "direct", "GONOPROXY": "none", "GOSUMDB": "off", "GOFLAGS": "-modcacherw", "GOMODCACHE": t.TempDir(),
		"GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull, "GIT_CONFIG_COUNT": "1",
		"GIT_CONFIG_KEY_0": "url.file://" + filepath.ToSlash(h.dir) + ".insteadOf", "GIT_CONFIG_VALUE_0": "https://" + engineModule,
	} {
		t.Setenv(name, value)
	}
	h.write("go.mod", "module "+engineModule+"\n\ngo 1.27\n")
	h.write("engine/engine.go", "package engine\n")
	h.write("cmd/gomeng/main.go", "package main\n\nfunc main() {}\n")
	h.git("init", "-q", "-b", "main")
	// Go leaves this behind when it builds a program from a commit, pushed or not.
	known := filepath.Join(os.Getenv("GOMODCACHE"), "cache", "download", filepath.FromSlash(engineModule), "@v", nowhere+".info")
	require.NoError(t, os.MkdirAll(filepath.Dir(known), 0o755))
	require.NoError(t, os.WriteFile(known, []byte(`{"Version":"`+nowhere+`","Time":"2026-01-31T12:00:00Z"}`), 0o644))
	return h
}

func (h hub) write(name, text string) {
	h.t.Helper()
	path := filepath.Join(h.dir, filepath.FromSlash(name))
	require.NoError(h.t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(h.t, os.WriteFile(path, []byte(text), 0o644))
}

func (h hub) git(args ...string) string {
	h.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = h.dir
	out, err := cmd.Output()
	require.NoError(h.t, explain(err))
	return strings.TrimSpace(string(out))
}

// commit makes a version of the engine on a day of a month, and returns how Go calls it.
func (h hub) commit(day, speaks int) string {
	h.t.Helper()
	h.write("protocol/protocol.go", "package protocol\n\n// Version is one.\nconst Version = "+strconv.Itoa(speaks)+"\n")
	h.t.Setenv("GIT_COMMITTER_DATE", fmt.Sprintf("2026-01-%02dT12:00:00Z", day))
	h.git("add", ".")
	h.git("-c", "user.name=a", "-c", "user.email=a@b", "commit", "-q", "--allow-empty", "-m", "a")
	return fmt.Sprintf("v0.0.0-202601%02d120000-%s", day, h.git("rev-parse", "HEAD")[:12])
}

func (h hub) game(version string) paths.OnDisk {
	h.t.Helper()
	dir := folder(h.t, map[paths.InGame]string{
		"main.go":   oldMain,
		"mise.toml": "[tasks.export]\nrun = \"go tool gomeng export\"\n",
	})
	require.NoError(h.t, runGo(h.t.Context(), dir, "get", "-tool", engineModule+"/cmd/gomeng@"+version))
	return dir
}

func (h hub) needs(dir paths.OnDisk) string {
	h.t.Helper()
	return read(h.t, goMod.OnDisk(dir))
}

const nowhere = "v0.0.0-20260131120000-abcdefabcdef" // a commit that nobody has pushed

func TestUpdate(t *testing.T) {
	skipIfShort(t)
	h := newHub(t)
	older := h.commit(1, protocol.Version-1)
	middle := h.commit(2, protocol.Version)
	newest := h.commit(3, protocol.Version+1)
	ctx := t.Context()

	dir := h.game(older)
	assert.ErrorContains(t, Fits(ctx, dir), "Run: gomeng update")
	_, err := Export(ctx, dir)
	assert.ErrorContains(t, err, "gomeng update", "it compares before it builds")

	// The engine of this program, although there is a newer one.
	require.Contains(t, h.needs(dir), "\ntool ")
	done, err := update(ctx, dir, middle)
	require.NoError(t, err)
	assert.Equal(t, older, done.Before)
	assert.Equal(t, middle, done.Now)
	assert.Len(t, done.Notes, 3)
	assert.Contains(t, done.Notes[0], "game.toml")
	assert.Contains(t, done.Notes[1], "take engine.Config out of main.go")
	assert.Contains(t, done.Notes[2], `to "gomeng"`)
	assert.Contains(t, h.needs(dir), engineModule+" "+middle)
	assert.NotContains(t, h.needs(dir), "tool ", "the program is no part of a game")
	assert.ErrorContains(t, Fits(ctx, dir), "take engine.Config out of main.go")
	require.NoError(t, os.WriteFile(string(dir.Join("main.go")), []byte("package main\n\nimport _ \""+engineModule+"/engine\"\n\nfunc main() {}\n"), 0o644))
	assert.NoError(t, Fits(ctx, dir))

	// Never back.
	before := h.needs(dir)
	_, err = update(ctx, dir, older)
	assert.ErrorContains(t, err, "newer than this gomeng")
	assert.ErrorContains(t, err, installCommand)
	assert.Equal(t, before, h.needs(dir))

	// What is not on GitHub.
	done, err = update(ctx, dir, middle+changed)
	require.NoError(t, err)
	assert.Equal(t, middle, done.Now)
	assert.Contains(t, done.Notes[0], "uncommitted changes")
	done, err = update(ctx, dir, nowhere)
	require.NoError(t, err)
	assert.Equal(t, newest, done.Now)
	assert.Contains(t, done.Notes[0], "is not on GitHub")
	assert.ErrorContains(t, Fits(ctx, dir), "Run: "+installCommand)

	// A failure changes nothing.
	h.write("go.mod", "module github.com/somebody/else\n")
	broken := h.commit(4, protocol.Version)
	before = h.needs(dir)
	_, err = update(ctx, dir, broken)
	assert.Error(t, err)
	assert.Equal(t, before, h.needs(dir))
}

func TestANewGameGetsTheEngineOfTheProgram(t *testing.T) {
	skipIfShort(t)
	h := newHub(t)
	older := h.commit(1, protocol.Version)
	newest := h.commit(2, protocol.Version)
	for program, want := range map[string]struct{ version, note string }{
		older:   {older, ""},
		nowhere: {newest, "not on GitHub"},
		"":      {newest, ""},
	} {
		dir := folder(t, map[paths.InGame]string{"main.go": "package main\n"})
		note, err := getEngine(context.Background(), dir, program)
		require.NoError(t, err)
		assert.Contains(t, h.needs(dir), engineModule+" "+want.version)
		assert.Contains(t, note, want.note)
		assert.Equal(t, want.note == "", note == "")
	}
}

func TestUpdateRefuses(t *testing.T) {
	_, err := Update(t.Context(), "../examples/mover")
	assert.ErrorContains(t, err, "uses the engine in the same folder")

	engine, err := filepath.Abs("..")
	require.NoError(t, err)
	_, err = Update(t.Context(), folder(t, map[paths.InGame]string{
		"go.mod": "\nrequire " + engineModule + " v0.0.0\n\nreplace " + engineModule + " => " + engine + "\n",
	}))
	assert.ErrorContains(t, err, "replaces the engine")
}

func TestWhatDoesNotFit(t *testing.T) {
	assert.NoError(t, Fits(t.Context(), "../examples/mover"), "it has the engine next to it")
	err := misfit("quest", Engine{From: "/gomeng", own: true}, protocol.Version+1)
	assert.ErrorContains(t, err, "quest has an engine that is newer than this gomeng")
	assert.ErrorContains(t, err, "Run: mise run install in /gomeng")
}
