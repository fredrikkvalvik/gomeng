// Package icon has the icons that a component can have in the editor. They are those of Lucide:
// lucide.dev/icons shows them all.
package icon

// Icon is one of the variables of this package. The zero value is no icon.
type Icon struct{ name string }

// Name returns what Lucide calls it, such as arrow-up. It is empty for no icon.
func (i Icon) Name() string { return i.name }
