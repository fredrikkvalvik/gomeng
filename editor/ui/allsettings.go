package ui

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
)

// AllSettings are all settings of the editor, in the order that gomeng config shows them in.
var AllSettings = slices.Concat(
	settings.List{session.CodeCommand, updateUnfocused},
	layoutSettings(),
	settings.List{
		snapOn, snapStep, snapStep3D,
		colorWaySetting,
	},
	session.Settings,
)
