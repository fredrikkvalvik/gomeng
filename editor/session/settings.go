package session

import "github.com/fredrikkvalvik/gomeng/editor/settings"

// Settings are those that the session declares, in the order that gomeng config shows them in. Only
// the session changes them, because its views and the game have to hear of it.
var Settings = settings.List{
	sceneUnder, templateUnder,
	overlaysOn, hidePictures, overlay,
	sceneOpenLast,
}
