//go:build !dev

package editorlink

// Connect returns a link to nothing, because release builds have no editor.
func Connect(Game) (Link, error) { return noEditor{}, nil }
