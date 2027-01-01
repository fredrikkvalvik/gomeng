package ui

import (
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// elementID is what code calls an element of a window, or a gizmo, to find it again. No two in a
// window have the same one. What is inside another element has the ID of that, and a part of its
// own after it: id + "/menu".
//
//gomeng:parts
type elementID string

const noElement elementID = ""

// IsSet says if it is the ID of something.
func (id elementID) IsSet() bool { return len(id) > 0 }

// isIn says if it begins with another one, as that of what is inside an element does.
func (id elementID) isIn(other elementID) bool { return strings.HasPrefix(string(id), string(other)) }

// focusedIn returns the element that has the focus in a window. It is empty if none has it.
func focusedIn(ui *fluidui.UI) elementID { return elementID(ui.Focused()) }
