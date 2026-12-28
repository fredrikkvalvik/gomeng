package window

import (
	"github.com/ebitengine/purego/objc"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// A tap on a trackpad can press and release the button between two updates. On a Mac,
// raylib then only knows that it is up, so the presses are counted here as well.

// mouseDown are the events for a button that goes down, by their numbers in Cocoa.
var mouseDown = map[uint]rl.MouseButton{1: rl.MouseLeftButton, 3: rl.MouseRightButton, 25: rl.MouseMiddleButton}

var clicked map[rl.MouseButton]bool

// watchClicks begins to look at the events of the program.
func watchClicks() {
	kind := objc.RegisterName("type")
	mask := uint(0)
	for event := range mouseDown {
		mask |= 1 << event
	}
	see := objc.NewBlock(func(_ objc.Block, event objc.ID) objc.ID {
		if clicked == nil {
			clicked = map[rl.MouseButton]bool{}
		}
		clicked[mouseDown[objc.Send[uint](event, kind)]] = true
		return event
	})
	objc.ID(objc.GetClass("NSEvent")).Send(objc.RegisterName("addLocalMonitorForEventsMatchingMask:handler:"), mask, see)
}

// clicks returns the buttons that went down since the last call.
func clicks() map[rl.MouseButton]bool {
	now := clicked
	clicked = nil
	return now
}
