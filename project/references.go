package project

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/lacks"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// checkReferences looks for fields that are empty although they are not optional or refer to
// something that is not there, and for data that does not fit its type. What refers to what
// is up to the types in the code of the game.
func (c *checker) checkReferences(types api.Types) error {
	for _, problem := range types.Problems {
		c.problems = append(c.problems, Problem{File: "scripts", Text: problem})
	}
	tables, err := data.Load(c.game)
	if err != nil {
		return err
	}
	var models modelfile.Known
	has := data.Has(tables, func(to data.Target) bool {
		if to.Kind.What == api.RefModelAnimation {
			return models.Has(c.game, api.RefTo[api.ModelAnimationRef](to.Name))
		}
		file := filekind.Path(to.Kind.What, to.Name)
		return isFile(file) && !strings.HasSuffix(file, data.Ext) || // checkFile has looked for it
			to.Name == api.PixelFont.String() || slices.Contains(c.files, file)
	})
	for _, p := range slices.Concat(data.Check(types, tables), data.LacksIn(types, tables, has)) {
		file := path.Join(data.Dir, p.Table+data.Ext)
		if p.Table == api.SettingsTable {
			file = p.Table
		}
		in := append([]string{p.Key}, p.Path...)
		c.problems = append(c.problems, Problem{File: file, In: strings.Trim(strings.Join(in, ", "), ", "), Text: p.Text})
	}
	return c.checkScenes(types, tables, has)
}

// checkScenes looks through all scenes, and through the templates that something can spawn.
// One that is only placed can have fields that are set there, so what is missing in it is
// missing in that scene.
func (c *checker) checkScenes(types api.Types, tables []api.DataTable, has func(data.Target) bool) error {
	components := scene.EngineTypes().Described(types.Components)
	scenes := map[string]*scene.Scene{}
	placed, spawned := map[string]bool{}, map[string]bool{}
	note := func(known []api.FieldShape, fields []api.Field) {
		for _, r := range data.References(types, known, fields) {
			if r.To.Kind.What == api.RefTemplate {
				spawned[r.To.Name] = true
			}
		}
	}
	for _, table := range tables {
		if at := slices.IndexFunc(types.Data, func(t api.DataType) bool { return t.Name == table.Name }); at >= 0 {
			for _, e := range table.Entries {
				note(types.Structs[types.Data[at].Struct].Fields, e.Fields)
			}
		}
	}
	for _, file := range c.files {
		folder, name := path.Split(file)
		if path.Ext(file) != data.Ext || folder != "scenes/" && folder != scene.TemplateDir+"/" {
			continue
		}
		s, _, err := components.Load(c.game, file)
		if err != nil {
			return err
		}
		scenes[file] = s
		for _, e := range s.Entities() {
			if p := e.Placed(); p != nil {
				placed[p.Template] = true
			}
			for _, component := range e.Components {
				known, fields, err := lacks.FieldsOf(components, types, component)
				if err != nil {
					return fmt.Errorf("%s: %w", name, err)
				}
				note(known, fields)
			}
		}
	}
	for _, file := range c.files {
		s := scenes[file]
		name := strings.TrimSuffix(path.Base(file), data.Ext)
		if s == nil || path.Dir(file) == scene.TemplateDir && placed[name] && !spawned[name] {
			continue
		}
		for _, lack := range lacks.In(s, types, has) {
			p := Problem{File: file, In: lack.Where(), Text: lack.Text()}
			if !slices.Contains(c.problems, p) { // several can have the same name
				c.problems = append(c.problems, p)
			}
		}
	}
	return nil
}

// answersWithin is how long a game has to load its code.
const answersWithin = time.Minute

// typesOf builds the game in a folder and asks it for its types.
func typesOf(ctx context.Context, dir string) (types api.Types, err error) {
	temporary, err := os.MkdirTemp("", "gomeng-check-")
	if err != nil {
		return types, err
	}
	defer os.RemoveAll(temporary)
	program, err := Build(ctx, dir, temporary, "game")
	if err != nil {
		return types, errors.Join(err, Fits(ctx, dir))
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return types, fmt.Errorf("listen for the game: %w", err)
	}
	ctx, stop := context.WithTimeout(ctx, answersWithin)
	defer stop()
	var said bytes.Buffer
	game := exec.CommandContext(ctx, program)
	game.Dir, game.Stdout, game.Stderr = dir, io.Discard, &said
	game.Env = append(os.Environ(), protocol.AddressEnv+"="+listener.Addr().String())
	if err := game.Start(); err != nil {
		return types, errors.Join(fmt.Errorf("start the game: %w", err), listener.Close())
	}
	ended := make(chan error, 1)
	go func() {
		ended <- game.Wait()
		listener.Close() // so that nobody waits for a game that cannot start
	}()
	types, err = ask(ctx, listener)
	if gone := <-ended; err != nil {
		return types, fmt.Errorf("find out the types of the game: %w", errors.Join(err, gone, errors.New(strings.TrimSpace(said.String()))))
	}
	return types, nil
}

// ask gets the types from the game that connects.
func ask(ctx context.Context, listener net.Listener) (api.Types, error) {
	accepted, err := listener.Accept()
	if err != nil {
		return api.Types{}, errors.New("the game ended without an answer")
	}
	conn := protocol.NewConn(accepted)
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()
	if err := conn.ReceiveHello(); err != nil {
		return api.Types{}, err
	}
	if err := conn.Send(protocol.Describe{}); err != nil {
		return api.Types{}, err
	}
	for {
		m, err := conn.Receive()
		if err != nil {
			return api.Types{}, err
		}
		if types, ok := m.(protocol.Types); ok { // and not something for the log
			return types.Types, nil
		}
	}
}
