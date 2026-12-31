package project

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"text/template"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// newGame is a small game. Files that end in .tmpl are filled in, and that ending also
// keeps Go from compiling them here.
//
//go:embed newgame
var newGame embed.FS

// engineModule is what every game requires.
const engineModule = "github.com/fredrikkvalvik/gomeng"

// FolderName returns the name of the folder for a game with a title. It is also the
// name of its module and of its releases, so it has only what works everywhere.
func FolderName(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	return strings.Join(words, "-")
}

// New makes a small game with a title in dir, which must not exist yet or be empty. It
// gets the engine of this program from its repository, which takes a moment. If that one is
// not there, the game gets another, and note says so. If something fails, there is no new
// folder.
func New(ctx context.Context, dir, title string) (note string, err error) {
	err = create(ctx, dir, title, func(ctx context.Context, dir string) (err error) {
		note, err = getEngine(ctx, dir, Program())
		return err
	})
	return note, err
}

// getEngine makes a new game require the engine of a program with a version.
func getEngine(ctx context.Context, dir, program string) (note string, err error) {
	version, note, err := fitting(ctx, dir, program)
	if err == nil {
		err = runGo(ctx, dir, "get", engineModule+"@"+version)
	}
	if err != nil {
		return "", fmt.Errorf("get the engine from %s: %w", engineModule, err)
	}
	return note, nil
}

// create is New with another way to require the engine.
func create(ctx context.Context, dir, title string, require func(ctx context.Context, dir string) error) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("make a new game: %w", err)
		}
	}()
	if dir, err = filepath.Abs(dir); err != nil {
		return err
	}
	name := FolderName(title)
	if name == "" {
		return errors.New("its name needs a letter from a to z, or a digit")
	}
	if there, err := os.ReadDir(dir); len(there) > 0 {
		return fmt.Errorf("%s has files in it already", dir)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	// It is made next to its place, so that nobody ever sees half of it.
	temporary, err := os.MkdirTemp(parent, ".gomeng-new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	made := filepath.Join(temporary, name)
	if err := write(made, name, strings.TrimSpace(title)); err != nil {
		return err
	}
	if err := require(ctx, made); err != nil {
		return err
	}
	if err := runGo(ctx, made, "mod", "tidy"); err != nil {
		return fmt.Errorf("find the libraries: %w", err)
	}
	if err := os.Remove(dir); err != nil && !errors.Is(err, fs.ErrNotExist) { // only works if it is empty
		return err
	}
	return os.Rename(made, dir)
}

// write puts the files of a new game in dir.
func write(dir, module, title string) error {
	version, _, _ := strings.Cut(strings.TrimPrefix(runtime.Version(), "go"), " ")
	names := struct{ Module, Go string }{module, version}
	settings := api.NewGameSettings()
	settings.Title, settings.Version, settings.Start = title, 1, api.RefTo[api.SceneRef]("main")
	settings.PlayerFolder = module + "-" + strings.ToLower(rand.Text()[:4]) // two games can have the same title
	inFile, err := data.EncodeSettings(settings)
	if err != nil {
		return err
	}
	files := map[string][]byte{"go.mod": fmt.Appendf(nil, "module %s\n\ngo %s\n", module, version), api.SettingsTable: inFile}
	err = fs.WalkDir(newGame, "newgame", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := newGame.ReadFile(path)
		if err != nil {
			return err
		}
		name, filled := strings.CutSuffix(strings.TrimPrefix(path, "newgame/"), ".tmpl")
		if filled {
			if content, err = fill(content, names); err != nil {
				return err
			}
		}
		if name == "gitignore" {
			name = ".gitignore" // Go leaves files with a dot out of what it embeds
		}
		files[name] = content
		return nil
	})
	if err != nil {
		return err
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// fill returns the text of a file whose name ends in .tmpl, with its values in place.
func fill(pattern []byte, values any) ([]byte, error) {
	t, err := template.New("").Parse(string(pattern))
	if err != nil {
		return nil, err
	}
	var text bytes.Buffer
	err = t.Execute(&text, values)
	return text.Bytes(), err
}
