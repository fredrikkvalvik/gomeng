//go:build dev

package engine

// keepLog does nothing: whoever makes the game sees the log in the terminal or the
// editor.
func keepLog(string, Config) error { return nil }
