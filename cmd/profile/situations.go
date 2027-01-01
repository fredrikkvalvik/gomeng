package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/pprof"
	"strings"
	"sync/atomic"
	"time"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/ui"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// situation is something that a person does with the editor.
type situation struct {
	name    string
	target  float64      // the most that the editor may take, in percent of a processor core
	still   bool         // it may draw no frames either
	playing bool         // and then the game has the focus
	entity  api.EntityID // that is selected
	effect  api.EntryKey // that is open in its workbench
}

// They are in this order because a workbench stays open.
var situations = []situation{
	{name: "idle", target: 2, still: true},
	{name: "playing", target: 5, playing: true},
	{name: "selected", target: 5, playing: true, entity: api.MustEntityID("square")},
	{name: "effect", target: 30, effect: api.NewEntryKey("fire")},
}

func names() string {
	var all []string
	for _, s := range situations {
		all = append(all, s.name)
	}
	return strings.Join(all, "|")
}

// choose returns the situation with a name, or all without one.
func choose(name string) ([]situation, error) {
	if name == "" {
		return situations, nil
	}
	for _, s := range situations {
		if s.name == name {
			return []situation{s}, nil
		}
	}
	return nil, fmt.Errorf("there is no %q, only %s", name, names())
}

const (
	measureTime = 2 * time.Second
	startTime   = time.Minute     // the most that the game may take to build and start
	settleTime  = 4 * time.Second // the same for a situation to settle
	sliceTime   = 250 * time.Millisecond
)

type profiler struct {
	driver  *ui.Driver
	details bool
	frames  atomic.Int64 // of all windows
}

func (p *profiler) measure(w *ui.Window, chosen []situation) error {
	if err := waitForStatus(w, "Paused"); err != nil {
		return err
	}
	fmt.Printf("%-10s %8s %8s %9s   %s\n", "", "editor", "game", "frames/s", "target")
	for _, s := range chosen {
		if err := s.begin(w); err != nil {
			return err
		}
		if err := p.settle(s); err != nil {
			return err
		}
		if err := p.show(s); err != nil {
			return err
		}
	}
	return nil
}

// waitFor returns when something is so, or says what is wrong with the game.
func waitFor(w *ui.Window, what string, is func() bool) error {
	for end := time.Now().Add(startTime); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		if _, problem := w.Status(); problem != "" {
			return errors.New(problem)
		}
		if is() {
			return nil
		}
	}
	return fmt.Errorf("%s: not in %v", what, startTime)
}

func waitForStatus(w *ui.Window, want string) error {
	return waitFor(w, want, func() bool { status, _ := w.Status(); return status == want })
}

func (s situation) begin(w *ui.Window) error {
	w.Select(s.entity)
	w.SetPlaying(s.playing)
	w.SetFocused(!s.playing)
	if s.effect.IsSet() {
		const effects api.TableName = "effects" // of the package particles
		w.OpenWorkbench(session.Place{Table: effects, Key: s.effect})
		return waitFor(w, "a preview of the effect", w.ShowsPreviews)
	}
	if s.playing {
		return waitForStatus(w, "Playing")
	}
	return waitForStatus(w, "Paused")
}

// settle returns when the editor and the game are done with what has just begun: together they
// take about as much as a moment ago, and what is still draws no more frames.
func (p *profiler) settle(s situation) error {
	before := math.Inf(1)
	for end := time.Now().Add(settleTime); time.Now().Before(end); {
		used, err := p.during(sliceTime)
		if err != nil {
			return err
		}
		now := used.editor + used.game
		if math.Abs(now-before) <= max(5, now/5) && !(s.still && used.frames > 0) {
			return nil
		}
		before = now
	}
	return nil // something else keeps the computer busy, and the numbers show it
}

// usage is what was used in some time.
type usage struct {
	editor, game float64 // in percent of a processor core
	frames       float64 // in a second
}

// during measures for some time.
func (p *profiler) during(d time.Duration) (used usage, err error) {
	editor, game, err := processorTimes()
	if err != nil {
		return used, err
	}
	began, frames := time.Now(), p.frames.Load()
	time.Sleep(d)
	editorNow, gameNow, err := processorTimes()
	took := time.Since(began)
	percent := func(t time.Duration) float64 { return 100 * t.Seconds() / took.Seconds() }
	return usage{percent(editorNow - editor), percent(gameNow - game), float64(p.frames.Load()-frames) / took.Seconds()}, err
}

// show measures a situation and prints a line about it.
func (p *profiler) show(s situation) error {
	var file *os.File
	if p.details {
		var err error
		if file, err = os.Create(filepath.Join(os.TempDir(), "gomeng-"+s.name+".pprof")); err != nil {
			return err
		}
		if err := pprof.StartCPUProfile(file); err != nil {
			return err
		}
	}
	seen := p.driver.InView()
	used, err := p.during(measureTime)
	if err != nil {
		return err
	}
	target, verdict := fmt.Sprintf("%.0f %%", s.target), "ok"
	if s.still {
		target += ", no frames"
	}
	if used.editor > s.target || s.still && used.frames > 0 {
		verdict = "over"
	}
	if !seen || !p.driver.InView() {
		verdict = "not known: a window is covered"
	}
	fmt.Printf("%-10s %6.1f %% %6.1f %% %9.1f   %-15s %s\n", s.name, used.editor, used.game, used.frames, target, verdict)
	if !p.details {
		return nil
	}
	pprof.StopCPUProfile()
	// What Go's own packages take counts for the functions that call them.
	top := exec.Command("go", "tool", "pprof", "-top", "-nodecount=20", "-hide", `^(runtime|syscall|reflect)\.`, file.Name())
	top.Stdout = os.Stdout
	fmt.Println(file.Name())
	return errors.Join(file.Close(), top.Run())
}
