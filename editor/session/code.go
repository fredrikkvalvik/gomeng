package session

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// CodeLine is a line in a file of Go code.
type CodeLine struct {
	File string // relative to the game's directory, unless it is outside of that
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
	return CodeLine{File: filepath.Clean(filepath.FromSlash(found[1])), Line: line}, err == nil
}

// ScriptCode returns where the type of a script is in the code of the game. The code need
// not compile.
func (s *Session) ScriptCode(name string) (at CodeLine, err error) {
	err = s.walkCode(func(path string, code []byte) error {
		if strings.HasSuffix(path, "_test.go") || !bytes.Contains(code, []byte(strconv.Quote(name))) {
			return nil
		}
		files := token.NewFileSet()
		file, _ := parser.ParseFile(files, path, code, parser.SkipObjectResolution) // it has what could be read
		if file == nil {
			return nil
		}
		if pos := scriptIn(file, name); pos.IsValid() {
			at = CodeLine{File: path, Line: files.Position(pos).Line}
			return fs.SkipAll
		}
		return nil
	})
	if err == nil && at.File == "" {
		err = fmt.Errorf("the script %s is not in the code of this game", name)
	}
	return at, err
}

// scriptIn returns the place of the type whose method ScriptName returns a name, or that of
// the method if the type is in another file.
func scriptIn(file *ast.File, name string) token.Pos {
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Name.Name != "ScriptName" || f.Recv == nil || len(f.Recv.List) != 1 || f.Body == nil {
			continue
		}
		named := false
		ast.Inspect(f.Body, func(n ast.Node) bool {
			text, ok := n.(*ast.BasicLit)
			named = named || ok && text.Value == strconv.Quote(name)
			return true
		})
		if !named {
			continue
		}
		of := f.Recv.List[0].Type
		if star, ok := of.(*ast.StarExpr); ok {
			of = star.X
		}
		for _, d := range file.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range g.Specs {
				if t, ok := spec.(*ast.TypeSpec); ok {
					if receiver, ok := of.(*ast.Ident); ok && receiver.Name == t.Name.Name {
						return t.Pos()
					}
				}
			}
		}
		return f.Pos()
	}
	return token.NoPos
}

// walkCode calls do with every file of Go code in the game's directory, with its path
// relative to that.
func (s *Session) walkCode(do func(path string, code []byte) error) error {
	return filepath.WalkDir(s.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(s.dir, path)
		if err != nil {
			return err
		}
		return do(name, code)
	})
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
	if !filepath.IsAbs(at.File) {
		at.File = filepath.Join(s.dir, at.File)
	}
	if _, err := os.Stat(at.File); err != nil {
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
	cmd.Dir, cmd.Stdout, cmd.Stderr = s.dir, said, said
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

// codeCommand returns the words of a command that opens a line of code. These parts of a
// word are filled in: {file}, {line}, {project} for the game's directory and {name} for that
// of the directory alone. Quotes hold a word with spaces together. There is no shell.
func codeCommand(command, dir string, at CodeLine) ([]string, error) {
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
	fill := strings.NewReplacer("{file}", at.File, "{line}", strconv.Itoa(max(1, at.Line)), "{project}", dir, "{name}", filepath.Base(dir))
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

// CodeCommand returns the command that the user opens code with, or nothing.
func (w *Workspace) CodeCommand() string {
	w.settings.Lock()
	defer w.settings.Unlock()
	return readAs[string](w.codeFile)
}

// KeepCodeCommand remembers it for all games, on this computer.
func (w *Workspace) KeepCodeCommand(command string) error {
	w.settings.Lock()
	defer w.settings.Unlock()
	if err := writeAs(w.codeFile, command); err != nil {
		return fmt.Errorf("remember how to open code: %w", err)
	}
	return nil
}
