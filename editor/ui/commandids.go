package ui

// commandID says which command is meant. It stays the same when the label does not.
//
//gomeng:parts
type commandID string

// The commands. Those of verbs can be about many kinds of things.
const (
	newProjectCommand  commandID = "new-project"
	openCommand        commandID = "open"
	newSceneCommand    commandID = "new-scene"
	newScene3DCommand  commandID = "new-scene-3d"
	newTemplateCommand commandID = "new-template" // where a new scene has the shortcut
	saveCommand        commandID = "save"
	exportCommand      commandID = "export"
	settingsCommand    commandID = "settings"
	closeCommand       commandID = "close"

	undoCommand commandID = "undo"
	redoCommand commandID = "redo"

	addCommand       commandID = "add"
	duplicateCommand commandID = "duplicate"
	deleteCommand    commandID = "delete"
	renameCommand    commandID = "rename"
	moveUpCommand    commandID = "move-up"
	moveDownCommand  commandID = "move-down"

	addChildCommand     commandID = "add-child"
	makeTemplateCommand commandID = "make-template"
	groupCommand        commandID = "group"
	startHereCommand    commandID = "start-here"
	makeGlobalCommand   commandID = "make-global"
	workbenchCommand    commandID = "workbench"
	usesCommand         commandID = "uses"
	goToCommand         commandID = "go" // shows what a row refers to
	clearCommand        commandID = "clear"

	backCommand          commandID = "back"
	forwardCommand       commandID = "forward"
	goToAnythingCommand  commandID = "go-to" // opens the finder
	findCommand          commandID = "find"
	showSelectionCommand commandID = "show-selection"
	showAllCommand       commandID = "show-all"
	centerCommand        commandID = "center"

	showOverlaysCommand commandID = "show-overlays" // turns all chosen overlays on or off
	hidePicturesCommand commandID = "hide-pictures"

	leftPanelCommand   commandID = "left-panel"
	bottomPanelCommand commandID = "bottom-panel"
	rightPanelCommand  commandID = "right-panel"
	resetPanelsCommand commandID = "reset-panels"
	sharePanelsCommand commandID = "share-panels"

	oneOverlayCommand commandID = "overlay/" // and the name of an overlay: the one that chooses it or not
	ownCommands       commandID = "own/"     // and the name of a command of the game
)
