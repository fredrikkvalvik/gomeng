//go:build !dev

package scripting

// compiledSource serves the scripts built into the binary.
type compiledSource struct{ host Host }

func newSource(_ string, compiled Host) source { return compiledSource{compiled} }

func (s compiledSource) load() (Host, error) { return s.host, nil }

func (s compiledSource) poll() (Host, error) { return nil, nil }

func (s compiledSource) dataChanged() bool { return false }
