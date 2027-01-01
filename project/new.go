package project

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"text/template"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// embedded has a small game, and what every new game gets besides its own files. Those are
// filled in, and end in .tmpl.
//
//go:embed newgame everygame
var embedded embed.FS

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
func New(ctx context.Context, dir paths.OnDisk, title string) (note string, err error) {
	return NewFrom(ctx, dir, title, "")
}

// NewFrom is New with a copy of an example of the engine, by its name, instead of the small
// game. Without a name, it is the small one.
func NewFrom(ctx context.Context, dir paths.OnDisk, title, example string) (note string, err error) {
	err = create(ctx, dir, title, example, func(ctx context.Context, dir paths.OnDisk) (err error) {
		note, err = getEngine(ctx, dir, Program())
		return err
	})
	return note, err
}

// getEngine makes a new game require the engine of a program with a version.
func getEngine(ctx context.Context, dir paths.OnDisk, program string) (note string, err error) {
	version, note, err := fitting(ctx, dir, program)
	if err == nil {
		err = runGo(ctx, dir, "get", engineModule+"@"+version)
	}
	if err != nil {
		return "", fmt.Errorf("get the engine from %s: %w", engineModule, err)
	}
	return note, nil
}

// create is NewFrom with another way to require the engine.
func create(ctx context.Context, dir paths.OnDisk, title, example string, require func(ctx context.Context, dir paths.OnDisk) error) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("make a new game: %w", err)
		}
	}()
	whole, err := filepath.Abs(string(dir))
	if err != nil {
		return err
	}
	name := FolderName(title)
	if name == "" {
		return errors.New("its name needs a letter from a to z, or a digit")
	}
	if there, err := os.ReadDir(whole); len(there) > 0 {
		return fmt.Errorf("%s has files in it already", whole)
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	parent := filepath.Dir(whole)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	// It is made next to its place, so that nobody ever sees half of it.
	temporary, err := os.MkdirTemp(parent, ".gomeng-new-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	made := paths.NewOnDisk(temporary).Join(paths.NewOnDisk(name))
	if err := writeFiles(made, map[paths.InGame][]byte{goMod: fmt.Appendf(nil, "module %s\n\ngo %s\n", name, goVersion())}); err != nil {
		return err
	}
	if err := require(ctx, made); err != nil {
		return err
	}
	from, err := smallGame()
	if example != "" {
		from, err = exampleOf(ctx, made, example)
	}
	if err != nil {
		return err
	}
	if err := write(made, name, strings.TrimSpace(title), from); err != nil {
		return err
	}
	if err := runGo(ctx, made, "mod", "tidy"); err != nil {
		return fmt.Errorf("find the libraries: %w", err)
	}
	if err := os.Remove(whole); err != nil && !errors.Is(err, fs.ErrNotExist) { // only works if it is empty
		return err
	}
	return os.Rename(string(made), whole)
}

// goVersion returns the version of Go that this program was made with.
func goVersion() string {
	version, _, _ := strings.Cut(strings.TrimPrefix(runtime.Version(), "go"), " ")
	return version
}

// original is a game that a new one is a copy of.
type original struct {
	files  fs.FS
	module string // what the import paths of its packages begin with
}

func smallGame() (original, error) {
	files, err := fs.Sub(embedded, "newgame")
	return original{files, engineModule + "/project/newgame"}, err
}

// exampleOf returns an example of the engine that the game in a folder requires, so that the
// two fit.
func exampleOf(ctx context.Context, dir paths.OnDisk, name string) (original, error) {
	e, err := EngineOf(ctx, dir)
	if err != nil {
		return original{}, err
	}
	examples := e.folder.Join(exampleDir)
	there, err := os.ReadDir(string(examples))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return original{}, err
	}
	var names []string
	for _, entry := range there {
		if entry.IsDir() && Is(examples.Join(paths.NewOnDisk(entry.Name()))) == nil {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return original{}, errors.New("this engine has no examples")
	}
	if !slices.Contains(names, name) { // so a name cannot lead out of the folder either
		return original{}, fmt.Errorf("there is no example %q, only %s", name, strings.Join(names, ", "))
	}
	return original{os.DirFS(filepath.Join(string(examples), name)), engineModule + "/examples/" + name}, nil
}

// write puts the files of a new game in dir, all but go.mod.
func write(dir paths.OnDisk, module, title string, from original) error {
	files := map[paths.InGame][]byte{}
	err := fs.WalkDir(from.files, ".", func(name string, entry fs.DirEntry, err error) error {
		file := paths.NewInGame(name)
		switch {
		case err != nil:
			return err
		case entry.IsDir() && file == Dir:
			return fs.SkipDir
		case !entry.Type().IsRegular() || entry.Name() == ".DS_Store":
			return nil
		case strings.HasSuffix(name, ".local.toml"): // one person's settings of the editor
			return nil
		}
		content, err := fs.ReadFile(from.files, name)
		if err == nil && path.Ext(name) == ".go" {
			content, err = withModule(content, from.module, module)
		}
		if err != nil {
			return fmt.Errorf("copy %s: %w", name, err)
		}
		files[file] = content
		return nil
	})
	if err != nil {
		return err
	}

	for file, pattern := range map[paths.InGame]string{".gitignore": "gitignore", miseFile: "mise.toml"} {
		text, err := embedded.ReadFile("everygame/" + pattern + ".tmpl")
		if err != nil {
			return err
		}
		if files[file], err = fill(text, struct{ Go string }{goVersion()}); err != nil {
			return err
		}
	}

	settings, err := data.LoadSettings(from.files)
	if err != nil {
		return err
	}
	settings.Title, settings.Version = title, 1
	settings.PlayerFolder = module + "-" + strings.ToLower(rand.Text()[:4]) // two games can have the same title
	if files[data.FileOf(api.SettingsTable)], err = data.EncodeSettings(settings); err != nil {
		return err
	}
	return writeFiles(dir, files)
}

// withModule returns code that imports packages of its own game from another module.
func withModule(code []byte, from, to string) ([]byte, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "", code, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	changed := false
	for _, spec := range slices.Backward(file.Imports) { // so that the places of the others stay right
		imported, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		if below, ok := strings.CutPrefix(imported, from+"/"); ok {
			at := files.Position(spec.Path.Pos()).Offset
			code = slices.Concat(code[:at], []byte(strconv.Quote(to+"/"+below)), code[at+len(spec.Path.Value):])
			changed = true
		}
	}
	if !changed {
		return code, nil
	}
	return format.Source(code) // which also sorts them again
}

// writeFiles puts files in the folder of a game.
func writeFiles(dir paths.OnDisk, files map[paths.InGame][]byte) error {
	for file, content := range files {
		path := string(file.OnDisk(dir))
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
