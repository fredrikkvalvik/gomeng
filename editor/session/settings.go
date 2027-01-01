package session

import "github.com/fredrikkvalvik/gomeng/editor/settings"

// Settings are those that only the session changes, because its views and the game have to hear of
// it, in the order that gomeng config shows them in. The window changes CodeCommand.
var Settings = settings.List{
	sceneUnder, templateUnder,
	overlaysOn, hidePictures, overlay,
	sceneOpenLast,
}
