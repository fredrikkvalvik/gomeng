package ui

func (s *screen) shown(id string) bool {
	s.t.Helper()
	for ; id != ""; id = s.widget(id).Parent {
		if s.widget(id).Hidden {
			return false
		}
	}
	return true
}
