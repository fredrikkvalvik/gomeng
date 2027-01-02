package scripting

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Manager runs the scripts attached to entities and swaps in new versions
// when they change. Use it from the game loop's goroutine only.
type Manager struct {
	source        source
	host          Host
	names         []api.ScriptName // of the scripts in host
	systems       []api.Loader     // of host
	replace       SystemReplacer
	attached      []*attachment // in the order they run
	lastID        int
	reloadProblem string // why the newest scripts are not in use

	files       fs.FS           // of the game, for its data
	models      modelfile.Known // in files
	types       *api.Types      // of host
	data        []api.DataTable // also what the scripts cannot use
	hasData     bool            // there is none before FollowData or SetData
	follows     bool            // the data is what the files have
	dataProblem string          // why the newest data is not in use
	watcher     func([]api.DataTable)

	log     *slog.Logger // nil for the usual one
	partial bool         // most of the game is not there, so messages can go unheard
	borrows bool         // references find its data only during Within, and else that of the real game
}

// Copy loads the scripts once more, as they are now, for a Manager of its own that
// shares nothing with this one. It is for running a part of the game, so it does not
// mind messages that nobody handles. Its scripts stay as they are when files change. It
// takes a while and can be called from any goroutine. Give it data with SetData, and use it
// inside of Within.
func (m *Manager) Copy(log *slog.Logger) (*Manager, error) {
	host, err := m.source.copy()
	if err != nil {
		return nil, fmt.Errorf("load scripts: %w", err)
	}
	c := &Manager{source: fixedSource{}, files: m.files, log: log, partial: true, borrows: true, types: m.types}
	if err := c.feed(host); err != nil {
		return nil, err
	}
	c.use(host)
	return c, nil
}

// Within runs a function that uses the Manager. If that takes longer than limit, the scripts
// are stopped in the middle of what they do, and it returns false. Compiled scripts cannot be
// stopped.
func (m *Manager) Within(limit time.Duration, run func()) (inTime bool) {
	if m.borrows {
		defer api.UseData(api.DataInUse())
		m.useData()
	}
	if host, ok := m.host.(interface {
		within(time.Duration, func()) bool
	}); ok {
		return host.within(limit, run)
	}
	run()
	return true
}

// Close ends the scripts that are in use.
func (m *Manager) Close() { closeHost(m.host) }

func closeHost(host Host) {
	if host, ok := host.(io.Closer); ok {
		host.Close()
	}
}

func (m *Manager) logger() *slog.Logger { return cmp.Or(m.log, slog.Default()) }

// attachment is one script on one entity.
type attachment struct {
	id      int
	ctx     api.Context
	started bool
	problem string       // why it is skipped until the next reload, if it is
	last    api.Snapshot // what to restore from if the script is not running
}

// source provides the scripts. Release builds have one that never changes.
type source interface {
	// load returns the first host.
	load() (Host, error)
	// copy returns another host with the same scripts, on any goroutine.
	copy() (Host, error)
	// poll reports a newer host, or why it could not be loaded. It returns
	// nil, nil when nothing changed, and never blocks.
	poll() (Host, error)
	// dataChanged says if data files have changed since the last time. It never
	// blocks.
	dataChanged() bool
}

// fixedSource is for scripts that never change. They are there already.
type fixedSource struct{}

func (fixedSource) load() (Host, error) { return nil, errors.New("there is nothing to load") }

func (fixedSource) copy() (Host, error) { return nil, errors.New("there is nothing to copy") }

func (fixedSource) poll() (Host, error) { return nil, nil }

func (fixedSource) dataChanged() bool { return false }

// NewManager loads the scripts of the game in dir, whose data is in files. Give them their data before any
// of them starts, with FollowData or SetData. Release builds use
// compiled; dev builds ignore it and interpret the scripts directory in dir.
func NewManager(dir paths.OnDisk, files fs.FS, compiled Host) (*Manager, error) {
	src := newSource(dir, compiled)
	host, err := src.load()
	if err != nil {
		return nil, fmt.Errorf("load scripts: %w", err)
	}
	m := &Manager{source: src, files: files}
	if err := m.feed(host); err != nil {
		return nil, err
	}
	m.use(host)
	return m, nil
}

// feed gives a host the data, and finds out what types the host has if it is not in use yet.
func (m *Manager) feed(host Host) error {
	types := m.types
	if host != m.host {
		var err error
		if types, err = typesOf(host); err != nil {
			return err
		}
	}
	if m.hasData {
		if err := m.give(host); err != nil {
			return fmt.Errorf("load data: %w", err)
		}
	}
	news := m.types != nil && !slices.Equal(m.types.Problems, types.Problems)
	m.types = types
	if news {
		m.LogProblems()
	}
	if m.follows {
		for _, problem := range data.Check(*types, m.data) {
			m.logger().Warn("data not used", "detail", problem.String())
		}
		for _, problem := range data.LacksIn(*types, m.data, m.Has) {
			m.logger().Warn("something in the data is missing", "detail", problem.String())
		}
	}
	return nil
}

// typesOf describes all types that the scripts and data of a host can have.
func typesOf(host Host) (*api.Types, error) {
	types, err := host.Types()
	if err != nil {
		return nil, err
	}
	// These are compiled, so the host does not know them.
	types.Components = api.ComponentTypes()
	if err := data.AddSettings(&types); err != nil {
		return nil, err
	}
	return &types, nil
}

// LogProblems logs what in the code of the scripts has no effect. After a reload that happens
// by itself, but the first time is up to the game, when somebody can see its log.
func (m *Manager) LogProblems() {
	for _, problem := range m.types.Problems {
		m.logger().Warn("mistake in the code", "detail", problem)
	}
}

// Has says if a file or an entry of data is there that a reference points to.
func (m *Manager) Has(to data.Target) bool {
	return data.Has(m.data, func(to data.Target) bool {
		if to == data.TargetOf(api.PixelFont) {
			return true
		}
		if to.Kind.What == api.RefModelAnimation {
			return m.models.Has(m.files, api.RefTo[api.ModelAnimationRef](string(to.Name)))
		}
		_, err := fs.Stat(m.files, string(filekind.Path(to.Kind.What, to.Name)))
		return err == nil
	})(to)
}

// give lets a host load the data.
func (m *Manager) give(host Host) error {
	if err := host.LoadData(m.data); err != nil {
		return err
	}
	if m.watcher != nil {
		m.watcher(m.data)
	}
	return nil
}

// WatchData calls watcher with the data whenever the scripts get it, which is after
// every change. It replaces the watcher from before.
func (m *Manager) WatchData(watcher func([]api.DataTable)) { m.watcher = watcher }

// SystemReplacer makes the systems of a game again, because the scripts are about to be
// replaced. If that fails, the old scripts go on. Otherwise it returns what puts the new
// systems in the place of the old ones.
type SystemReplacer func([]api.Loader) (use func(), err error)

// WatchSystems sets what makes the systems again. It replaces the one from before.
func (m *Manager) WatchSystems(replace SystemReplacer) { m.replace = replace }

// Systems returns what makes the systems of the game.
func (m *Manager) Systems() []api.Loader { return m.systems }

// Types describes the types of data and the fields of the scripts. The result is
// another one whenever the scripts are.
func (m *Manager) Types() *api.Types { return m.types }

// FollowData gives the scripts the data in the game's files, now and whenever
// they change.
func (m *Manager) FollowData() error {
	fresh, err := data.Load(m.files)
	if err != nil {
		return err
	}
	m.data, m.hasData, m.follows = fresh, true, true
	return m.feed(m.host)
}

// SetData gives the scripts the data of the editor. From then on, the files do not
// count, and it is the editor that says what does not fit.
func (m *Manager) SetData(tables []api.DataTable) error {
	m.data, m.hasData, m.follows, m.dataProblem = tables, true, false, ""
	return m.feed(m.host)
}

// EditData makes an edit to the data.
func (m *Manager) EditData(edit data.Edit) error {
	edited, _, err := data.Apply(m.data, edit)
	if err != nil {
		return err
	}
	m.data = edited
	return m.give(m.host)
}

// Data returns all data, also what the scripts cannot use. Do not change it.
func (m *Manager) Data() []api.DataTable { return m.data }

// UseData makes references find the data of this game. Several games can be in a process, as in
// tests, so each does so when it starts.
func (m *Manager) UseData() {
	if !m.borrows {
		m.useData()
	}
}

func (m *Manager) useData() {
	if err := m.host.UseData(); err != nil {
		m.logger().Error("data not used", "error", err)
	}
}

// RunTool lets a tool of the editor act, and says what it looks like then.
func (m *Manager) RunTool(call api.ToolCall) (api.ToolAnswer, error) { return m.host.RunTool(call) }

// Attach creates the named script for the entity behind ctx and sets its
// fields. The script starts at the next Begin or Update. The other methods know it by
// the ID this returns.
func (m *Manager) Attach(name api.ScriptName, fields []api.Field, ctx api.Context) (id int, err error) {
	return m.attach(m.host.Create, name, fields, ctx)
}

// AttachPreview is Attach for a script of which only the preview runs, see
// script.ScenePreviewer.
func (m *Manager) AttachPreview(name api.ScriptName, fields []api.Field, ctx api.Context) (id int, err error) {
	return m.attach(m.host.CreatePreview, name, fields, ctx)
}

// Started says if a script has begun to run.
func (m *Manager) Started(id int) bool {
	a := m.find(id)
	return a != nil && a.started
}

func (m *Manager) attach(create func(int, api.ScriptName, api.Context) error, name api.ScriptName, fields []api.Field, ctx api.Context) (id int, err error) {
	a := &attachment{id: m.lastID + 1, ctx: ctx, last: api.Snapshot{Script: name, Fields: fields}}
	if err := create(a.id, name, ctx); err != nil {
		return 0, err
	}
	for _, f := range fields {
		if err := m.host.SetField(a.id, f.Name, f.Value); err != nil {
			m.logger().Warn("value not used", "script", name, "entity", ctx, "error", err)
		}
	}
	m.lastID = a.id
	m.attached = append(m.attached, a)
	return a.id, nil
}

// Remove takes a script off its entity.
func (m *Manager) Remove(id int) {
	for i, a := range m.attached {
		if a.id == id {
			m.attached = append(m.attached[:i], m.attached[i+1:]...)
			break
		}
	}
	if err := m.host.Remove(id); err != nil {
		m.logger().Warn("script not removed", "error", err)
	}
}

// Fields returns the exported fields of an attached script as they are now.
func (m *Manager) Fields(id int) ([]api.Field, error) { return m.host.Fields(id) }

// SetField changes one exported field of an attached script. A value without a
// kind brings back the default from the script's code.
func (m *Manager) SetField(id int, name api.FieldName, v api.Value) error {
	if v.Kind == 0 {
		var err error
		if v, err = m.defaultOf(id, name); err != nil {
			return err
		}
	}
	return m.host.SetField(id, name, v)
}

// defaultOf looks at a new script of the same kind, which nothing has changed.
func (m *Manager) defaultOf(id int, name api.FieldName) (v api.Value, err error) {
	a := m.find(id)
	if a == nil {
		return v, fmt.Errorf("there is no script %d", id)
	}
	fresh := m.lastID + 1 // not in use, and free again when this returns
	if err := m.host.Create(fresh, a.last.Script, a.ctx); err != nil {
		return v, err
	}
	defer func() { _ = m.host.Remove(fresh) }() // it was made just above
	fields, err := m.host.Fields(fresh)
	if err != nil {
		return v, err
	}
	for _, f := range fields {
		if f.Name == name {
			return f.Value, nil
		}
	}
	return v, fmt.Errorf("script %s has no field %s", a.last.Script, name)
}

// Overlay lets an attached script draw its overlay, if it has one and has not failed. What goes
// wrong there does not stop the script.
func (m *Manager) Overlay(id int, lines api.Lines) error {
	if a := m.find(id); a == nil || a.problem != "" {
		return nil
	}
	return m.host.Overlay(id, lines)
}

// Post sends a message from the engine to the scripts on an entity, or to all
// scripts if entity is empty. It arrives in
// the next Update, before what scripts send. Its type is one of those in
// engine/api.
func (m *Manager) Post(entity api.EntityID, message any) {
	if err := m.host.Post(entity, message); err != nil {
		m.logger().Error("message to scripts not sent", "entity", entity, "error", err)
	}
}

// Assign keeps the messages that are waiting for the scripts that are attached now. Call it
// before the scripts of another scene are attached: its entities can have the same IDs.
func (m *Manager) Assign() {
	if err := m.host.Assign(); err != nil {
		m.logger().Error("messages of scripts not assigned", "error", err)
	}
}

// Handles says if a script on an entity handles messages of the type that
// message has.
func (m *Manager) Handles(entity api.EntityID, message any) bool {
	handles, err := m.host.Handles(entity, message)
	if err != nil {
		m.logger().Error("scripts not asked what they handle", "entity", entity, "error", err)
	}
	return handles
}

// Names returns the names of all scripts there are, sorted.
func (m *Manager) Names() []api.ScriptName { return m.names }

// use makes host the one that runs the scripts.
func (m *Manager) use(host Host) {
	m.host = host
	m.UseData()
	var err error
	if m.names, err = host.Names(); err != nil {
		m.logger().Warn("names of the scripts not found", "error", err)
	}
	if m.systems, err = host.Systems(); err != nil {
		m.logger().Error("systems of the game not found", "error", err)
	}
}

// Save captures an attached script. It reports false for one that has not
// started, because there is nothing to continue from.
func (m *Manager) Save(id int) (snap api.Snapshot, started bool) {
	a := m.find(id)
	if a == nil || !a.started {
		return snap, false
	}
	m.save(a)
	return a.last, true
}

// Restore lets an attached script continue from a snapshot.
func (m *Manager) Restore(id int, snap api.Snapshot) {
	if a := m.find(id); a != nil {
		a.started = true
		a.last = snap
		m.restore(a)
	}
}

// Problem says what is wrong with the scripts now, or nothing.
func (m *Manager) Problem() string {
	var problems []string
	if m.reloadProblem != "" {
		problems = append(problems, m.reloadProblem)
	}
	if m.dataProblem != "" {
		problems = append(problems, m.dataProblem)
	}
	for _, a := range m.attached {
		if a.problem != "" {
			problems = append(problems, a.problem)
		}
	}
	return strings.Join(problems, "\n")
}

// maxRounds is how often scripts can answer each other's messages in one
// update, or make entities that make more. Scripts that go on for longer might
// never stop.
const maxRounds = 100

// Update runs every script once: first Start for new ones, then the messages that
// wait, which are what the user did, then Update, and then the messages that the
// scripts sent. dt says how many seconds pass for the script with
// that context; for 0, it does not update. Before each round of messages it calls attach,
// which attaches the scripts of new entities and says if there were any. A
// script that fails is reported and skipped until the next reload.
func (m *Manager) Update(dt func(api.Context) float64, attach func() bool) {
	m.Begin(attach)
	for _, a := range m.attached {
		if a.problem != "" {
			continue
		}
		seconds := dt(a.ctx)
		if seconds == 0 {
			continue
		}
		if err := m.host.Update(a.id, seconds); err != nil {
			m.fail(a, "update", err)
		}
	}
	m.deliver(attach)
}

// Begin starts the scripts that have not started, and delivers the messages that
// wait. No time passes. attach is as in Update.
func (m *Manager) Begin(attach func() bool) {
	m.start()
	m.deliver(attach)
}

// Settle takes all animations to their end, because they cannot move to another
// host. attach is as in Update.
func (m *Manager) Settle(attach func() bool) {
	for _, a := range m.attached {
		if a.problem != "" {
			continue
		}
		if err := m.host.Settle(a.id); err != nil {
			m.fail(a, "an animation", err)
		}
	}
	m.deliver(attach)
}

func (m *Manager) start() {
	for _, a := range m.attached {
		if a.started || a.problem != "" {
			continue
		}
		a.started = true
		if err := m.host.Start(a.id); err != nil {
			m.fail(a, "start", err)
		}
	}
}

// deliver hands out messages until there are no more. New scripts start first,
// so that they are ready for theirs.
func (m *Manager) deliver(attach func() bool) {
	for rounds := 0; ; {
		attached := attach()
		if attached {
			m.start()
		}
		waiting, err := m.host.Waiting()
		if err != nil {
			m.logger().Error("messages of scripts not delivered", "error", err)
			return
		}
		if waiting == 0 {
			if attached && rounds < maxRounds {
				rounds++
				continue // they may have made more
			}
			return
		}
		if rounds == maxRounds {
			m.failReceiving(fmt.Errorf("scripts keep answering each other's messages"))
			if err := m.host.Drop(); err != nil {
				m.logger().Error("messages of scripts not dropped", "error", err)
			}
			return
		}
		warnings, err := m.host.Deliver()
		if err != nil {
			m.failReceiving(err)
			continue // with the rest of the round
		}
		for _, w := range warnings {
			if !m.partial {
				m.logger().Warn(w)
			}
		}
		rounds++
	}
}

// failReceiving reports the script that got a message last.
func (m *Manager) failReceiving(err error) {
	id, idErr := m.host.Receiving()
	if a := m.find(id); idErr == nil && a != nil {
		m.fail(a, "a message", err)
		return
	}
	m.logger().Error("message of a script not delivered", "error", err)
}

// Reload picks up changed scripts, if there are any. Call it every tick, also
// when the scripts are paused. attach is as in Update.
func (m *Manager) Reload(attach func() bool) {
	if m.follows && m.source.dataChanged() {
		m.reloadData()
	}
	next, err := m.source.poll()
	replaceSystems := func() {}
	if err == nil && next != nil && m.replace != nil {
		var systems []api.Loader
		if systems, err = next.Systems(); err == nil {
			replaceSystems, err = m.replace(systems)
		}
	}
	if err == nil && next != nil {
		err = m.feed(next)
	}
	switch {
	case err != nil:
		m.reloadProblem = err.Error()
		m.logger().Error("scripts not reloaded, keeping the old ones", "error", err)
	case next != nil:
		m.reloadProblem = ""
		m.Settle(attach)
		replaceSystems()
		m.swap(next)
	}
}

// reloadData reads the data files again. What scripts have asked for before stays
// as it is.
func (m *Manager) reloadData() {
	if err := m.FollowData(); err != nil {
		m.dataProblem = err.Error()
		m.logger().Error("data not reloaded, keeping the old", "error", err)
		return
	}
	m.dataProblem = ""
	m.logger().Info("data reloaded")
}

// swap moves every script to the next host, with its fields and state.
func (m *Manager) swap(next Host) {
	for _, a := range m.attached {
		m.save(a)
	}
	old := m.host
	m.use(next)
	for _, a := range m.attached {
		m.restore(a)
	}
	closeHost(old)
	m.logger().Info("scripts reloaded")
}

func (m *Manager) save(a *attachment) {
	if snap, err := m.host.Save(a.id); err == nil {
		a.last = snap
	} else {
		m.logger().Warn("script not saved, using its last known state", "script", a.last.Script, "entity", a.ctx, "error", err)
	}
}

// restore makes the script again, from its last snapshot.
func (m *Manager) restore(a *attachment) {
	warnings, err := m.host.Restore(a.id, a.last, a.ctx)
	for _, w := range warnings {
		m.logger().Warn("script changed", "script", a.last.Script, "entity", a.ctx, "detail", w)
	}
	a.problem = ""
	if err != nil {
		m.fail(a, "restore", err)
	}
}

func (m *Manager) find(id int) *attachment {
	for _, a := range m.attached {
		if a.id == id {
			return a
		}
	}
	return nil
}

// fail reports a script, which is skipped from now on.
func (m *Manager) fail(a *attachment, during string, err error) {
	a.problem = fmt.Sprintf("script %s stopped during %s: %v", a.last.Script, during, err)
	m.logger().Error("script failed during "+during, "script", a.last.Script, "entity", a.ctx, "error", err)
	if err := m.host.Stop(a.id); err != nil {
		m.logger().Error("script not stopped", "script", a.last.Script, "entity", a.ctx, "error", err)
	}
}
