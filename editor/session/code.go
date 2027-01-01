package session

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

// CodeCommand is what the editor runs to open code, see codeCommand. The files of a game can come
// from somebody else, who must not choose what runs on this computer, so it may be in neither.
var CodeCommand = settings.New("code_command", "", "The command that opens code", settings.UserOnly)

// CodeLine is a line in a file of Go code.
type CodeLine struct {
	File paths.OnDisk // relative to the game's directory, unless it is outside of that
	Line int
}

func (c CodeLine) String() string { return fmt.Sprintf("%s:%d", c.File, c.Line) }

// The path must have no spaces, or it would not be clear where it begins.
var codeLine = regexp.MustCompile(`((?:[A-Za-z]:)?[^\s:"'()]+\.go):(\d+)`)

// CodeIn finds the first line of code that a text names, such as an error of the compiler.
func CodeIn(text string) (at CodeLine, ok bool) {
	found := codeLine.FindStringSubmatch(text)
	if found == nil {
		return at, false
	}
	line, err := strconv.Atoi(found[2])
	return CodeLine{File: paths.NewOnDisk(filepath.Clean(filepath.FromSlash(found[1]))), Line: line}, err == nil
}

// ScriptCode returns where the type of a script is in the code of the game. The code need
// not compile.
func (s *Session) ScriptCode(name api.ScriptName) (at CodeLine, err error) {
	file, line, err := project.FindScript(s.dir, name)
	if err == nil && !file.IsSet() {
		err = fmt.Errorf("the script %s is not in the code of this game", name)
	}
	if err != nil {
		return CodeLine{}, err
	}
	return CodeLine{File: file.OnDisk(paths.Here), Line: line}, nil
}

// failsWithin is how long a command can take to show that it does not work. What an editor
// says later, when the user closes it, is not about opening a file.
const failsWithin = 10 * time.Second

// OpenCode opens a line of code with a command of the user, see codeCommand. It returns when
// that has ended, which for some editors is when the user closes them. The log says what it
// starts, because an editor can open where the user does not see it.
func (s *Session) OpenCode(command string, at CodeLine) (err error) {
	defer func() {
		if err != nil {
			s.log.add(LogLine{Time: time.Now(), Level: slog.LevelError, Text: err.Error()})
		}
	}()
	if !filepath.IsAbs(string(at.File)) {
		at.File = s.dir.Join(at.File)
	}
	if _, err := os.Stat(string(at.File)); err != nil {
		return fmt.Errorf("open code: %w", err)
	}
	words, err := codeCommand(command, s.dir, at)
	if err != nil {
		return err
	}
	// A file rather than a pipe, which would end an editor that writes after Gomeng closes.
	said, err := os.CreateTemp("", "gomeng-open-")
	if err != nil {
		return fmt.Errorf("open code: %w", err)
	}
	defer os.Remove(said.Name())
	defer said.Close()
	s.log.add(LogLine{Time: time.Now(), Level: slog.LevelInfo, Text: "Opening code with: " + strings.Join(words, " ")})
	cmd := exec.Command(words[0], words[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = string(s.dir), said, said
	began := time.Now()
	if err := cmd.Run(); err != nil && time.Since(began) < failsWithin {
		if _, seek := said.Seek(0, io.SeekStart); seek == nil {
			if text, _ := io.ReadAll(io.LimitReader(said, 2000)); len(bytes.TrimSpace(text)) > 0 {
				err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(text))
			}
		}
		return fmt.Errorf("the command that opens code failed: %w", err)
	}
	return nil
}

// EditConfig returns a command that opens the user's own settings, and makes the file if
// there is none. It takes the terminal's editor, by VISUAL or EDITOR in env, or else the
// command that opens code.
func EditConfig(f settings.Folders, env func(string) string) (*exec.Cmd, error) {
	if err := f.MakeConfigFile(); err != nil {
		return nil, err
	}
	path, command := f.ConfigFile(), env("VISUAL")
	if command == "" {
		command = env("EDITOR")
	}
	var words []string
	var err error
	if strings.TrimSpace(command) == "" {
		words, err = codeCommand(CodeCommand.Get(f.SettingsOf(paths.Nowhere)), f.Settings, CodeLine{File: path, Line: 1})
	} else {
		words, err = wordsOf(command)
		words = append(words, string(path))
	}
	if err != nil {
		return nil, fmt.Errorf("%w: set EDITOR to the name of your editor, or open the file yourself: %s", err, path)
	}
	return exec.Command(words[0], words[1:]...), nil
}

// codeCommand returns the words of a command that opens a line of code. These parts of a
// word are filled in: {file}, {line}, {project} for the game's directory and {name} for that
// of the directory alone. Quotes hold a word with spaces together. There is no shell.
func codeCommand(command string, dir paths.OnDisk, at CodeLine) ([]string, error) {
	words, err := wordsOf(command)
	if err != nil {
		return nil, err
	}
	if len(words) == 0 {
		return nil, errors.New("there is no command to open code with")
	}
	if !strings.Contains(command, "{file}") {
		words = append(words, "{file}")
	}
	fill := strings.NewReplacer("{file}", string(at.File), "{line}", strconv.Itoa(max(1, at.Line)), "{project}", string(dir), "{name}", string(dir.Base()))
	for i := range words {
		words[i] = fill.Replace(words[i])
	}
	if below, ok := strings.CutPrefix(words[0], "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			words[0] = filepath.Join(home, below)
		}
	}
	return words, nil
}

// wordsOf splits a command at its spaces, except between quotes. A backslash is nothing
// special, because Windows has them in paths.
func wordsOf(command string) (words []string, err error) {
	var word strings.Builder
	var quote rune
	in := false
	for _, r := range command {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(r)
		case r == '"' || r == '\'':
			quote, in = r, true
		case r == ' ' || r == '\t' || r == '\n':
			if in {
				words = append(words, word.String())
			}
			word.Reset()
			in = false
		default:
			word.WriteRune(r)
			in = true
		}
	}
	if quote != 0 {
		return nil, fmt.Errorf("the command has a %c without another one", quote)
	}
	if in {
		words = append(words, word.String())
	}
	return words, nil
}
