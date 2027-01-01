package project

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// startsWith is what main.go does with the scripts, for messages.
const startsWith = "engine.Run(scripts.Host())"

// HasSettings says what to do if a game has no game.toml, or if its code has the settings
// itself, as games had them once.
func HasSettings(dir paths.OnDisk) error {
	name := dir.Base()
	inCode, oldErr := settingsInCode(dir)
	isOld := !errors.Is(oldErr, errNoConfig)
	if _, err := os.Stat(string(data.FileOf(api.SettingsTable).OnDisk(dir))); errors.Is(err, fs.ErrNotExist) {
		missing := fmt.Sprintf("%s has no %s, which has the settings of a game.", name, api.SettingsTable)
		switch {
		case oldErr == nil:
			text, err := data.EncodeSettings(inCode)
			if err != nil {
				return err
			}
			return fmt.Errorf("%s Run gomeng update, or make it with this text:\n\n%s\nThen %s", missing, text, changeMain)
		case isOld:
			return fmt.Errorf("%s Make it with what engine.Config has in the code, one line for each, such as title = \"My Game\" and start = \"main\" (%w). Then %s", missing, oldErr, changeMain)
		}
		return errors.New(missing)
	} else if err != nil {
		return err
	}
	if isOld {
		return fmt.Errorf("the settings of %s are in %s: %s", name, api.SettingsTable, changeMain)
	}
	return nil
}

const changeMain = "take engine.Config out of main.go, and start the game with " + startsWith + ". Tests start it with gametest.Start(t, scripts.Host())."

// moveSettings writes game.toml with the settings that the code of an older game has, and
// reports if it did. It never replaces one, and does not touch the code.
func moveSettings(dir paths.OnDisk) (moved bool, err error) {
	path := string(data.FileOf(api.SettingsTable).OnDisk(dir))
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	settings, err := settingsInCode(dir)
	if err != nil {
		return false, nil //nolint:nilerr // HasSettings says what to do
	}
	text, err := data.EncodeSettings(settings)
	if err != nil {
		return false, err
	}
	return true, os.WriteFile(path, text, 0o644)
}

var errNoConfig = errors.New("the code has no engine.Config")

// settingsInCode reads the engine.Config of an older game. It returns an error if a value in
// it is more than a plain one.
func settingsInCode(dir paths.OnDisk) (api.GameSettings, error) {
	settings := api.NewGameSettings()
	files, err := filepath.Glob(filepath.Join(string(dir), "*.go"))
	if err != nil {
		return settings, err
	}
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if file == nil {
			return settings, err
		}
		var config *ast.CompositeLit
		ast.Inspect(file, func(n ast.Node) bool {
			if literal, ok := n.(*ast.CompositeLit); ok && config == nil && isConfig(literal.Type) {
				config = literal
			}
			return config == nil
		})
		if config == nil {
			continue
		}
		for _, e := range config.Elts {
			field, ok := e.(*ast.KeyValueExpr)
			if !ok {
				return settings, errors.New("its engine.Config does not name the fields")
			}
			name := field.Key.(*ast.Ident).Name
			if !setOld(&settings, name, field.Value) {
				return settings, fmt.Errorf("%s in engine.Config is not a plain value", name)
			}
		}
		return settings, nil
	}
	return settings, errNoConfig
}

func isConfig(typ ast.Expr) bool {
	of, ok := typ.(*ast.SelectorExpr)
	if !ok || of.Sel.Name != "Config" {
		return false
	}
	in, ok := of.X.(*ast.Ident)
	return ok && in.Name == "engine"
}

// setOld takes over a field of engine.Config. It returns false for one that it cannot read.
func setOld(settings *api.GameSettings, name string, value ast.Expr) bool {
	var text string
	switch value := value.(type) {
	case *ast.BasicLit:
		text = value.Value
	case *ast.Ident:
		text = value.Name
	case *ast.SelectorExpr:
		text = value.Sel.Name
	}
	var err error
	switch name {
	case "Scripts":
	case "Title":
		settings.Title, err = strconv.Unquote(text)
	case "ID":
		settings.PlayerFolder, err = strconv.Unquote(text)
	case "Version":
		settings.Version, err = strconv.Atoi(text)
	case "Width":
		settings.Width, err = strconv.Atoi(text)
	case "Height":
		settings.Height, err = strconv.Atoi(text)
	case "UnitPixels":
		settings.UnitPixels, err = strconv.ParseFloat(text, 64)
	case "Filter":
		old := map[string]api.Filter{"Crisp": api.Crisp, "Smooth": api.Smooth} // the constants of Go
		settings.Filter = old[text]
		return settings.Filter != api.NoFilter
	case "SmallScreen":
		settings.SmallScreen, err = strconv.ParseBool(text)
	case "WholeSteps":
		settings.WholeSteps, err = strconv.ParseBool(text)
	case "Scene", "Global":
		if text, err = strconv.Unquote(text); name == "Scene" {
			settings.Start = api.RefTo[api.SceneRef](text)
		} else {
			settings.Global = api.RefTo[api.SceneRef](text)
		}
	default:
		return false
	}
	return err == nil
}
