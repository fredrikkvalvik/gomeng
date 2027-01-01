// Package project does things with the folder of a whole game: it makes and finds one, runs,
// tests and checks it, and makes releases of it. The command gomeng and the editor use it.
package project

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Problem is something that would not work in a release.
type Problem struct {
	File string // relative to the game's folder
	Line int    // 0 if there is no line to name
	In   string // which part of the file, or empty
	Text string
}

func (p Problem) String() string {
	where := p.File
	if p.Line > 0 {
		where += ":" + strconv.Itoa(p.Line)
	}
	if p.In != "" {
		where += ": " + p.In
	}
	return where + ": " + p.Text
}

// Check looks for what a game lacks: first for files that it names but does not have, and if
// they are all there and can be read, for fields that refer to nothing. That needs the types
// in its code, so it builds the game.
func Check(ctx context.Context, dir string) ([]Problem, error) {
	dir, err := realDir(dir)
	if err != nil {
		return nil, err
	}
	if err := HasSettings(dir); err != nil {
		return nil, err
	}
	c, err := checkFiles(dir)
	if err != nil || len(c.problems) > 0 {
		return c.problems, err
	}
	types, err := typesOf(ctx, dir)
	if err == nil {
		err = c.checkReferences(types)
	}
	return c.problems, err
}

// checkFiles looks for files that a game names in its settings, data, scenes and templates but
// does not have. It goes by texts that end like a file.
func checkFiles(dir string) (*checker, error) {
	c := &checker{}
	game := os.DirFS(dir)
	files, problems, err := filesOf(game)
	if err != nil {
		return c, err
	}
	*c = checker{game: game, files: files, problems: problems}
	c.checkSettings()
	for _, file := range files {
		c.checkFile(file)
	}
	return c, nil
}

// realDir returns the whole path of a folder, without links, as Go writes it.
func realDir(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(dir)
}

type checker struct {
	game     fs.FS
	files    []string
	problems []Problem
}

func (c *checker) checkSettings() {
	settings, err := data.LoadSettings(c.game)
	if err != nil {
		c.problems = append(c.problems, Problem{File: api.SettingsTable, Text: err.Error()})
		return
	}
	if !settings.Start.IsSet() {
		c.problems = append(c.problems, Problem{File: api.SettingsTable, Text: "there is no start scene"})
	}
	for _, scene := range []api.SceneRef{settings.Start, settings.Global} {
		if scene.IsSet() {
			c.need(Problem{File: api.SettingsTable}, filekind.Path(api.RefScene, scene.String()))
		}
	}
}

// checkFile looks through a scene, a template, a file with data or a model.
func (c *checker) checkFile(file string) {
	if modelfile.IsModel(file) {
		c.checkModel(file)
		return
	}
	if path.Ext(file) != data.Ext {
		return
	}
	var err error
	switch folder, _, _ := strings.Cut(file, "/"); folder {
	case api.SettingsTable: // see checkSettings
	case data.Dir:
		var text []byte
		var entries []api.DataEntry
		if text, err = fs.ReadFile(c.game, file); err == nil {
			entries, err = data.Decode(data.NameOf(file), text)
		}
		for _, e := range entries {
			c.checkFields(Problem{File: file, In: e.Key}, e.Fields)
		}
	case scene.TemplateDir:
		if _, _, err = scene.EngineTypes().LoadTemplate(c.game, file); err == nil {
			err = c.checkScene(file)
		}
	default:
		err = c.checkScene(file)
	}
	if err != nil {
		c.problems = append(c.problems, Problem{File: file, Text: err.Error()})
	}
}

// checkModel looks for the files beside a model.
func (c *checker) checkModel(file string) {
	text, err := fs.ReadFile(c.game, file)
	var model modelfile.Content
	if err == nil {
		model, err = modelfile.Read(text)
	}
	if err != nil {
		c.problems = append(c.problems, Problem{File: file, Text: err.Error()})
	}
	for _, name := range model.Files {
		c.need(Problem{File: file}, path.Join(path.Dir(file), name))
	}
}

func (c *checker) checkScene(file string) error {
	s, _, err := scene.EngineTypes().Load(c.game, file)
	if err != nil {
		return err
	}
	for _, problem := range s.LinkProblems() {
		c.problems = append(c.problems, Problem{File: file, Text: problem})
	}
	// What comes from a template is looked at there.
	for _, e := range s.Entities() {
		for i, component := range e.Components {
			fields, err := component.Fields()
			if err != nil {
				return err
			}
			if script, ok := component.Data.(*scene.Script); ok && e.Placed() != nil {
				fields = script.Fields.Fields
			}
			c.checkFields(Problem{File: file, In: e.Name + ", " + string(component.Type)}, e.OwnFields(i, fields))
		}
	}
	return nil
}

func (c *checker) checkFields(at Problem, fields []api.Field) {
	for _, f := range fields {
		c.checkValue(at, f.Value)
	}
}

func (c *checker) checkValue(at Problem, v api.Value) {
	if v.Kind == api.KindString && isFile(v.String) {
		c.need(at, v.String)
	}
	c.checkFields(at, v.Fields)
	for _, item := range v.List {
		c.checkValue(at, item)
	}
}

// isFile says if a text looks like the name of a file, and not only like how one ends.
func isFile(text string) bool { return hasFormat(text) && path.Base(text) != path.Ext(text) }

// need notes a problem if a release would not have a file.
func (c *checker) need(at Problem, file string) {
	if slices.Contains(c.files, file) {
		return
	}
	at.Text = file + " is not there"
	if i := slices.IndexFunc(c.files, func(other string) bool { return strings.EqualFold(other, file) }); i >= 0 {
		at.Text = fmt.Sprintf("%s is called %s: capital letters count", file, c.files[i])
	} else if _, err := fs.Stat(c.game, file); err == nil {
		at.Text = file + " is not in a release, which only has " + strings.Join(inRelease, ", ")
	}
	c.problems = append(c.problems, at)
}
