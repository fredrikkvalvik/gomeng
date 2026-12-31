package ui

import "github.com/ebitengine/purego/objc"

// hearReleases makes keys count as released while Command is held. macOS does not tell a window
// about those, so an arrow would repeat for ever, and Space would go on moving the view. FluidUI
// does this itself from Wails 3.3.0: remove these files then. Call it on the main thread.
func hearReleases() {
	const (
		keyUp   = 1 << 11 // a mask of events
		command = 1 << 20 // a flag of a key
	)
	flags, shared := objc.RegisterName("modifierFlags"), objc.RegisterName("sharedApplication")
	keyWindow, send := objc.RegisterName("keyWindow"), objc.RegisterName("sendEvent:")
	app := objc.ID(objc.GetClass("NSApplication"))
	tell := objc.NewBlock(func(_ objc.Block, event objc.ID) objc.ID {
		if objc.Send[uint](event, flags)&command != 0 {
			app.Send(shared).Send(keyWindow).Send(send, event)
		}
		return event
	})
	objc.ID(objc.GetClass("NSEvent")).Send(objc.RegisterName("addLocalMonitorForEventsMatchingMask:handler:"), uint(keyUp), tell)
}
