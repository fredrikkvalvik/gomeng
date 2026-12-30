//go:build !dev

package scripting

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Guard runs code that may have functions of the scripts. Only an interpreter needs it.
func Guard(run func()) { run() }

// compiledSource serves the scripts built into the binary.
type compiledSource struct{ host Host }

func newSource(_ string, compiled Host) source { return compiledSource{compiled} }

func (s compiledSource) load() (Host, error) { return s.host, nil }

// copy shares the data with the first host, because that is in variables of a package.
func (s compiledSource) copy() (Host, error) {
	systems, err := s.host.Systems()
	return script.NewHost(systems...), err
}

func (s compiledSource) poll() (Host, error) { return nil, nil }

func (s compiledSource) dataChanged() bool { return false }
