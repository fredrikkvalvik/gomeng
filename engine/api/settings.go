package api

// SettingsTable is the name of the DataTable that has the GameSettings. Unlike others, it
// has one entry, whose key is SettingsKey, and its file is in the game's directory itself.
const SettingsTable TableName = "game.toml"

// SettingsKey is the key of the only entry of the SettingsTable.
const SettingsKey EntryKey = "settings"

// GameSettings is what the engine needs to know of a game before anything in it runs.
type GameSettings struct {
	Title string // what the window of the game is called
	// PlayerFolder is the name of the folder on the player's computer for all that the game
	// and its packages keep there. It has only the letters a to z, digits, - and _. If it
	// changes, the game does not find those files any more.
	PlayerFolder string `hidden:"true"`
	// Version is a number to raise with every version that players get. It is in the log.
	Version int `least:"0"`
	Width   int `least:"1"` // the width of the game's screen, in pixels of the game
	Height  int `least:"1"` // the height of the game's screen, in pixels of the game
	// UnitPixels is how many pixels make one unit in the world. Positions are in units,
	// except on what is Fixed. Sizes in components are in pixels, like those of images.
	UnitPixels float64 `above:"0"`
	// Filter is how images are drawn larger than they are: crisp keeps their pixels, and smooth
	// blends them. A sheet can have another one.
	Filter Filter
	// SmallScreen draws the game on a screen of exactly Width by Height pixels, and then
	// enlarges that. Everything is moved to its pixels. Without it, the game is drawn with
	// all the pixels of the window.
	SmallScreen bool
	// WholeSteps enlarges the game only by whole numbers to fill the window, with black
	// around it.
	WholeSteps bool
	Start      SceneRef // the scene that the game begins with
	// Global is a scene that stays when others come and go, if the game has one.
	Global SceneRef `optional:"true"`
}

// NewGameSettings returns what counts where a file says nothing.
func NewGameSettings() GameSettings {
	return GameSettings{Width: 640, Height: 360, UnitPixels: 1, Filter: Crisp}
}
