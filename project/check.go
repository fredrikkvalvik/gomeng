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
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Problem is something that would not work in a release.
type Problem struct {
	File paths.InGame
	Line int    // 0 if there is no line to name
	In   string // which part of the file, or empty
	Text string
}

func (p Problem) String() string {
	where := string(p.File)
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
func Check(ctx context.Context, dir paths.OnDisk) ([]Problem, error) {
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
func checkFiles(dir paths.OnDisk) (*checker, error) {
	c := &checker{}
	game := os.DirFS(string(dir))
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
func realDir(dir paths.OnDisk) (paths.OnDisk, error) {
	whole, err := filepath.Abs(string(dir))
	if err != nil {
		return paths.Nowhere, err
	}
	whole, err = filepath.EvalSymlinks(whole)
	return paths.NewOnDisk(whole), err
}

type checker struct {
	game     fs.FS
	files    []paths.InGame
	problems []Problem
}

func (c *checker) checkSettings() {
	file := data.FileOf(api.SettingsTable)
	settings, err := data.LoadSettings(c.game)
	if err != nil {
		c.problems = append(c.problems, Problem{File: file, Text: err.Error()})
		return
	}
	if !settings.Start.IsSet() {
		c.problems = append(c.problems, Problem{File: file, Text: "there is no start scene"})
	}
	for _, scene := range []api.SceneRef{settings.Start, settings.Global} {
		if scene.IsSet() {
			c.need(Problem{File: file}, filekind.FileOf(scene))
		}
	}
}

// checkFile looks through a scene, a template, a file with data or a model.
func (c *checker) checkFile(file paths.InGame) {
	if modelfile.IsModel(file) {
		c.checkModel(file)
		return
	}
	if path.Ext(string(file)) != data.Ext {
		return
	}
	var err error
	switch {
	case file == data.FileOf(api.SettingsTable): // see checkSettings
	case file.IsIn(data.Dir):
		var text []byte
		var entries []api.DataEntry
		if text, err = fs.ReadFile(c.game, string(file)); err == nil {
			entries, err = data.Decode(data.NameOf(file), text)
		}
		for _, e := range entries {
			c.checkFields(Problem{File: file, In: string(e.Key)}, e.Fields)
		}
	case file.IsIn(filekind.TemplateDir):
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
func (c *checker) checkModel(file paths.InGame) {
	text, err := fs.ReadFile(c.game, string(file))
	var model modelfile.Content
	if err == nil {
		model, err = modelfile.Read(file, text)
	}
	if err != nil {
		c.problems = append(c.problems, Problem{File: file, Text: err.Error()})
	}
	for _, other := range model.Files {
		c.need(Problem{File: file}, other)
	}
}

func (c *checker) checkScene(file paths.InGame) error {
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
	if v.Kind == api.KindString {
		if file := paths.NewInGame(v.String); isFile(file) {
			c.need(at, file)
		}
	}
	c.checkFields(at, v.Fields)
	for _, item := range v.List {
		c.checkValue(at, item)
	}
}

// isFile says if what may be any text looks like the name of a file, and not only like how one
// ends.
func isFile(file paths.InGame) bool {
	return hasFormat(file) && string(file.Base()) != path.Ext(string(file))
}

// need notes a problem if a release would not have a file.
func (c *checker) need(at Problem, file paths.InGame) {
	if slices.Contains(c.files, file) {
		return
	}
	at.Text = fmt.Sprintf("%s is not there", file)
	if i := slices.IndexFunc(c.files, func(other paths.InGame) bool { return strings.EqualFold(string(other), string(file)) }); i >= 0 {
		at.Text = fmt.Sprintf("%s is called %s: capital letters count", file, c.files[i])
	} else if _, err := fs.Stat(c.game, string(file)); err == nil {
		has := make([]string, len(inRelease))
		for i, folder := range inRelease {
			has[i] = string(folder)
		}
		at.Text = fmt.Sprintf("%s is not in a release, which only has %s", file, strings.Join(has, ", "))
	}
	c.problems = append(c.problems, at)
}
