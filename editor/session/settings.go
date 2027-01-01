package session

import "github.com/fredrikkvalvik/gomeng/editor/settings"

// Settings are those that the session declares, in the order that gomeng config shows them in. Only
// the session changes them, because the game has to hear of it.
var Settings = settings.List{overlaysOn, hidePictures, overlay}
