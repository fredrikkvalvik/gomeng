package session

import (
	"reflect"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// gameData is the data of the game. The game has it from here, and does not read
// the files itself.
type gameData struct {
	tables []api.DataTable
	types  api.Types // from the newest game that has run
	broken string    // why the files cannot be read, if they cannot
	late   bool      // it has changed since the game that takes over got it
}

// followData takes over data files that have changed. While one cannot be read,
// everything stays as it was.
func (s *Session) followData() {
	tables, err := data.Load(s.dir)
	s.mu.Lock()
	same := textOf(err) == s.data.broken && (err != nil || reflect.DeepEqual(tables, s.data.tables))
	s.mu.Unlock()
	if same {
		return
	}
	s.update(func() {
		if s.data.broken = textOf(err); err == nil {
			s.data.tables, s.data.late = tables, true
			s.send(protocol.LoadData{Tables: tables})
		}
		s.checkData()
	})
}

// checkData finds out what is wrong with the data. Call it with mu held when the
// data or its types have changed.
func (s *Session) checkData() {
	var all []string
	if s.data.broken != "" {
		all = append(all, s.data.broken)
	}
	if s.game != nil {
		for _, problem := range data.Check(s.data.types, s.data.tables) {
			all = append(all, problem.String())
		}
	}
	s.problems.data = strings.Join(all, "\n")
}
