# Plan 041: Testing the editor

**Goal:** a test describes a small game, says what the user does, and says what they see. It says nothing about frames, waiting, widget IDs or the inside of the window's code.

**Signed off** on 2026-12-29. One agent researched how others do it, and another reviewed the draft and tried its risky parts.

```go
func TestSpeedReachesTheGame(t *testing.T) {
	editortest.Run(t, twoScenes, func(t *testing.T, e *editortest.Editor) {
		e.Click("Square")
		e.Fill("Speed", "3")
		assert.Equal(t, 3.0, e.Game.Field("Square", "Speed"))
		e.Press("Cmd+P")
		e.Type("boss")
		e.Press("Enter")
		e.Sees("Dragon")
	})
}
```

## How tests work

1. **The real editor, a fake game.** The package `editor/editortest` runs the real window content on the real session, over the real protocol. Replaced are the system's window and dialogs, sound, the code editor, `go build` and the game itself. A test decides what those answer.
2. **Test projects.** A few small, shared ones, each with a stated purpose. A project is its files plus the script fields the game would report. `project.With(…)` adds what one test needs. Every test gets its own copy.
3. **Finding by what the user sees:** a name, and if needed the panel it is in. No match, or more than one, fails the test. Widget IDs cannot be used.
4. **More than names:** `In(panel, …)`, `Cell(row, column)`, `At(x, y)` in the scene, and `Before(…)` for drops. Every verb takes any of them.
5. **Doing:** click, drag, scroll, type and press send real mouse and key events. `Type` only types; `Fill` replaces a field's text and presses Enter. A drag can be held, for painting or pressing Escape halfway.
6. **No waiting by hand.** Each step runs until the editor and the game are both idle, on fake time (`testing/synctest`). A test can let time pass, for example for a file that changes on disk.
7. **The fake game** holds a real scene and applies edits with the engine's own code. It can refuse, crash, log, fail to build or be replaced. Tests check what the game has, not which messages were sent.
8. **Keeping the fake honest:** the same steps also run against a real game in `check:full`. Without a window that game sends no pictures, so there we compare what a click hits instead.
9. **Failures** print the step, what was on the screen, and the last messages.
10. testify stays underneath. No chained calls, step files or stored snapshots.

## What changes in the editor

11. Fields and panels get the names that tests, and screen readers, find them by.
12. The scene works out where its picture is before drawing, not while drawing. Without this, a drag does nothing in a test. The preview, sheet editor and tile palette get the same change.
13. The session gets one place where it connects to a game, so tests can connect in memory.

## Steps, each at least one commit

1. The three changes above (12 for the scene first), the connection in memory, and the fake game with its shared check.
2. The library, built on five real tests: an inspector edit, a drag in the scene, a table cell, a new scene, and a failed build.
3. Move about 20 existing tests of different kinds. **Then you look at how they read**, before the rest moves.
4. Move the other tests of what a user does, with a list of old test → new test so that nothing is lost.
5. Delete the stand-in session (`recorder`). `architecture.md` and `CLAUDE.md` get one example to copy.

**Tests that stay direct:** geometry, 3D handles, snapping, ranking, and the order of messages. They read worse through the window. (Changed later: see the outcome.)

## Known so far

- Tried in a copy: scene drags, pictures, a failed build, a crash and a replaced game all worked, 30 runs out of 30.
- 200 such tests in parallel took under 3 seconds. All window tests take about 3.5 seconds today.
- Not tried yet: 3D, previews, tiles, the sheet editor, drops and dialogs. If fake time fails for one, that test waits with a time limit instead.
- Text sizes are estimates without a window, so tests cannot check layout to the pixel.

**Later:** test projects for 3D and large games, a test that every control has a name, and a few checks in the real window.

## Changed after the owner's first look

Flat steps and names in strings made tests of several entities hard to write and read. So a test now goes into a **scope** with a function:

- `Entity`, `Entities`, `Table`, `Entry`, `Cell`, `Field`, `Panel` and `Dialog` each take a function. What they ask for must be there, and be the only one, or else the test fails there.
- `Scope` is a plain struct with what a user can do anywhere. A kind of thing with more operations, such as `Table`, has a `Scope` in it and adds methods, in a file of its own. There are no interfaces.
- An `Entity` is tied to its ID, so it stays the same one after a new name or parent, and two can have the same name.

## What moved

All steps are done. Each old test was removed only when new ones cover what it checked. These are 155.

| Old test | New test |
|---|---|
| TestBadTextIsReportedAndReverted | TestTextThatIsNotANumber |
| TestEscapeCancelsTheEdit | TestEscapeWhileTyping |
| TestPickAFile | TestPickAnImage |
| TestEscapeCancelsADrag | TestEscapeWhileDragging |
| TestWhilePlayingOnlySelectingWorks | TestWhilePlayingOnlySelecting |
| TestDragACardIntoTheScene | TestDropAnImageInTheScene |
| TestARefusedEditLeavesTheCell | TestACellThatDoesNotFit |
| TestChoosingInACell | TestChooseInACell |
| TestSortingCountsStartingValues | TestSortATable |
| TestRenamingShowsTheUsesFirst | TestRenameAnEntryThatIsUsed |
| TestFormChangesASingleBlock | TestChangeABlock |
| TestMakingAScene | TestMakeAScene |
| TestGoToAnything | TestGoToASceneByTyping, TestMakeNoSceneAfterAll |
| TestANewEntityEndsTheSearch | TestANewEntityEndsTheSearch |
| TestEntityShortcuts | TestShortcutsForEntities |
| TestDeleteKeyRemovesOnlyFromTheTree | TestBackspaceDeletesOnlyInTheList |
| TestClosingWithUnsavedEdits | TestCloseWithUnsavedEdits |
| TestSavingOverAChangedFileAsks | TestSaveOverAFileThatChanged, TestLoadAFileThatChanged |
| TestShowsTheSelectedEntity | TestShowTheSelectedEntity |
| TestPlayButton | TestPlayAndPause, TestStopAndRun |
| TestStopAndRunButtons | TestStopAndRun |
| TestProblemsGoAwayWhenSolved | TestProblemsGoAwayWhenSolved |
| TestAnEditCountsOnEnterOrWhenLeavingTheField | TestAnEditCountsWhenLeavingTheField, TestChangeAField |
| TestGroups | TestTypeGroups |
| TestAfterEnterTheFieldShowsWhatTheGameSays | TestAnEditThatTheGameRefuses |
| TestTabSelectsTheNextField | TestTabGoesToTheNextField |
| TestArrowKeysChangeNumbers | TestArrowKeysChangeNumbers |
| TestFolding | TestFoldAComponent |
| TestVisitingAFieldChangesNothing | TestVisitingAFieldChangesNothing |
| TestFindShortcut | TestSearchInTheList |
| TestUndoWhileTypingIsForTheText | TestUndoWhileTypingIsForTheText |
| TestRename | TestTypeAName |
| TestComponents | TestAddAndRemoveComponents |
| TestClosingCountsWhatIsBeingTyped | TestCloseWhileTyping |
| TestKeepingEditsInAConflictGoesOn | TestCloseOverAFileThatChanged, TestSaveOverAFileThatChanged |
| TestTypingAPlaceIn3D | TestComponentsThatNeedAPlaceIn3D |
| TestComponentsThatNeedAPlaceIn3D | TestComponentsThatNeedAPlaceIn3D |
| TestOpeningATable | TestOpenATable, TestTheSceneAgainAfterATable, TestATableThatCannotBeRead |
| TestEditingCells | TestChangeCells, TestRenameAnEntryThatIsUsed |
| TestACellThatNobodyChanged | TestACellThatNobodyChanged |
| TestSavingCountsTheCellBeingEdited | TestSaveWhileTypingInACell |
| TestActionsAreForEntriesWhileATableIsOpen | TestShortcutsForEntries, TestMoveAnEntry, TestTheMenuOfAnEntry |
| TestUndoShowsWhatItChanged | TestUndoShowsWhatItChanged |
| TestAnotherTableForgetsWhatWasWrong | TestAnotherTableForgetsWhatWasWrong |
| TestTheEntityButtonsStayForEntities | TestButtonsForEntitiesNextToATable |
| TestFormShowsAnEntry | TestTheFormOfAnEntry |
| TestFormEditsAnEntry | TestChangeEveryKindOfField |
| TestFieldsThatTheFileDoesNotHave | TestFieldsThatTheFileDoesNotHave, TestChangeEveryKindOfField |
| TestScriptFieldsGetTheRowOfTheirShape | TestAReferenceInAScript |
| TestFormShowsBlocks | TestTheFormOfBlocks, TestAReferenceInABlock, TestOpenATable |
| TestFormChangesBlocks | TestChangeBlocks, TestAReferenceInABlock |
| TestBlocksChangeWhileTheFormIsOpen | TestBlocksThatChangeOnDisk |
| TestAListOfReferencesShowsWhatItRefersTo | TestAListOfReferences |
| TestChangingAListOfReferences | TestChangeAListOfReferences |
| TestTheLastRowOfAListGoes | TestUndoTheLastRowOfAList |
| TestSelectsWhatWasAddedToAList | TestChangeAListOfReferences |
| TestFollowingReferences | TestFollowWhereAnEntryIsUsed, TestFollowAReference |
| TestGoingToAnotherScene | TestFollowWhereAnEntryIsUsed |
| TestMakingAReferredEntry | TestMakeAReferredEntry |
| TestRenamingToATakenKeyDoesNotAsk | TestRenameToATakenKey |
| TestDuplicatingAsksAboutParts | TestDuplicateWhatHasParts |
| TestTheSheetEditorIsForSheets | TestTheAnimationsOfASheet |
| TestDraggingOverFrames | TestDragOverFrames |
| TestEscapeEndsADragOverFrames | TestDragOverFrames |
| TestEditingAnimations | TestChangeAnimations |
| TestDeletingTheLastAnimation | TestDeleteTheLastAnimation |
| TestTheMenusOfASprite | TestTheSheetOfASprite |
| TestEscapeLeadsOut | TestEscapeLeadsOut |
| TestATableLeavesTheProjectInView | TestATableLeavesTheProjectInView |
| TestBackAndForward | TestBackOverScenesAndTables, TestBackToASceneThatIsGone |
| TestDraggingInTheProject | TestDragInTheProject |
| TestMakingUnderANode | TestMakeUnderAnother |
| TestLeavingTheNewRow | TestMakeNoTemplateAfterAll |
| TestMakingATemplateOfAnEntity | TestMakeATemplateOfAnEntity |
| TestGoToAFile | TestGoToAFile |
| TestViewsSwapPanels | TestViewsSwapPanels |
| TestFindShowsTheList | TestFindShowsTheList |
| TestATableInAPanel | TestATableInAPanel |
| TestOpenProjectFromTheStartPage | TestStartPage |
| TestOpeningAsksAboutUnsavedEdits | TestOpenAnotherProject |
| TestEnterPicksTheFirstFileFound | TestEnterPicksTheFirstFileFound |
| TestDropIn2D | TestDropAnImageInTheScene, TestDropASheet |
| TestDropIn3D | TestDropIn3D |
| TestWhatCannotBeDropped | TestWhatCannotBeDropped |
| TestTheFilesPanel | TestTheFilesPanel |
| TestDropATemplate | TestPlaceATemplate |
| TestOwnValuesHaveAMark | TestValuesOfAnInstance |
| TestTheTemplateLine | TestValuesOfAnInstance, TestAnInstanceOfNothing |
| TestLogPanel | TestTheLog |
| TestOpenAScript | TestOpenAScript |
| TestOpenTheCodeOfAnError | TestOpenTheCodeOfAnError |
| TestAskForTheEditorFirst | TestOpenAScript |
| TestClickSelects | TestClickInTheScene |
| TestArrowKeysMove | TestArrowKeysMoveAnEntity |
| TestAMarkerCanBeDragged | TestDragWhatHasNoPicture |
| TestMoveTheView | TestLookAtTheScene |
| TestKeysAndButtonsOfTheView | TestKeysAndButtonsOfTheView |
| TestEverySceneHasItsView | TestEverySceneHasItsView |
| TestLookingAround | TestTurnTheViewIn3D, TestMoveTheViewIn3D, TestThePlayersViewOf3D |
| TestShowEverythingIn3D | TestMoveTheViewIn3D |
| TestDragTheRangeOfAnEntry | TestDragInAPreview |
| TestDragAStartingValue | TestDragInAPreview |
| TestCancelInThePreview | TestDragInAPreview, TestDragAPreviewThatChanges |
| TestClickStartsThePreviewOver | TestClickStartsAPreviewOver |
| TestAStrokeIsOneEdit | TestPaintAMap, TestPaintAndErase |
| TestErasing | TestPaintAndErase |
| TestDragGizmos | TestGizmosOfSettings, TestScaleAndTurn, TestStretchASize, TestStretchTheSizeOfAnImage |
| TestCancelAGizmo | TestEscapeWhileDraggingAGizmo |
| TestClickThroughAGizmo | TestClickThroughAGizmo |
| TestWhichGizmos | TestWhichHandles, TestOnlyOneSizeHasHandles, TestHandlesWhilePlaying, TestNoGizmosOfAnotherEntity |
| TestTinyThingsHaveNoGrips | TestTinyThingsHaveNoHandles |
| TestDragAGizmoOfWhatMoves | TestHandlesWhilePlaying |
| TestMoveIn3D | TestMoveIn3D, TestAnArrowOnlyMovesAlongItsAxis |
| TestTurnIn3D | TestTurnIn3D |
| TestHandlesIn3DLeaveTheViewAlone | TestHandlesIn3DLeaveTheViewAlone, TestTurnTheViewIn3D |
| TestHandlesThatWouldJump | TestHandlesThatWouldJump |
| TestArrowKeysIn3D | TestArrowKeysIn3D, TestMoveTheViewIn3D |
| TestStretchIn3D | TestStretchIn3D, TestStretchingIn3DHasAnEnd |
| TestAShapeChangesItsSize | TestAShapeChangesItsSize |
| TestFlatThingsIn3D | TestFlatThingsIn3D |
| TestTurnByZonesIn2D | TestScaleAndTurn |
| TestTurnByZonesIn3D | TestTurnIn3D |
| TestSnapIn2D | TestSnapIn2D, TestSnapUnderATurnedParent |
| TestSnapIn3D | TestSnapIn3D |
| TestZoomAroundThePointer | TestZoomAroundThePointer |
| TestZoomingIn3DNeverStops | TestZoomingIn3DNeverStops |
| TestClickIn3DSelects | TestThe3DWorldOnTheGamesScreen |
| TestDragMovesAsOneEdit | TestDragBeforeTheGameAnswers |
| TestDraggingWhatSomethingElsePlaces | TestDragWhatSomethingElsePlaces |
| TestReadOnlyEntriesOnlyShowGizmos | TestAPreviewOfWhatCannotBeRead |
| TestHowMuchThePreviewShows | TestHowMuchThePreviewShows |
| TestStartingValuesDoNotWidenThePreview | TestStartingValuesDoNotWidenThePreview |
| TestDragAValueInABlock | TestDragAValueInABlock |
| TestDragAWholeNumber | TestDragAWholeNumber |
| TestPreviewFollowsTheSelection | TestThePreviewFollowsTheSelection, TestAPreviewThatComesLate, TestClickStartsAPreviewOver |
| TestLiveValuesDoNotDisturbTyping | TestLiveValuesDoNotDisturbTyping |
| TestEntitiesThatOnlyTheGameHasAreReadOnly | TestEntitiesThatOnlyTheGameHasAreReadOnly |
| TestRunningEntitiesAreGrouped | TestRunningEntitiesAreGrouped |
| TestSearchForAnEntity | TestSearchForAnEntity |
| TestLookingAtASheet | TestLookingAtASheet |
| TestTheMenusOfATable | TestTheMenusOfATable |
| TestColumnsKeepTheirOrder | TestColumnsKeepTheirOrder |
| TestAnotherTypeMakesAnotherGrid | TestAnotherTypeMakesAnotherGrid |
| TestAGridCanBeReadBeforeItsFirstLayout | TestAGridCanBeReadBeforeItsFirstLayout |
| TestATableThatCannotBeEdited | TestATableThatCannotBeEdited |
| TestAListWithoutAType | TestAListWithoutAType |
| TestATableThatIsGone | TestATableThatIsGone |
| TestPaintingOnAProjection | TestPaintingOnAProjection |
| TestSizeAndGroups | TestSizeOfAMap, TestGroupsOfATile |
| TestPalettePicksATile | TestPalettePicksATile |
| TestPanelsHideAndKeepTheirSize | TestPanelsHideAndKeepTheirSize |
| TestLogFollowsTheEnd | TestLogFollowsTheEnd |
| TestAMissingFileIsMarked | TestAMissingFileIsMarked |
| TestExport | TestExport, TestExportWithoutAProject |
| TestNewProject | TestNewProject |

- New without an old one: a whole drag as one edit, a gizmo, painting a map, moving in the list, following a reference, a failed build, a refused edit, and a view in another panel.
- They found a mistake at once: after a search, a new entity showed the whole list again, but the text stayed in the search field. The old test only looked at the value behind the field.
- FluidUI leaves three things out of its accessibility tree: the menu of a right click, the explanation in a dialog, and what is chosen in a list of choices. The library adds them.

## Outcome

- Everything that was untried works on fake time: 3D, previews, tiles, the sheet editor, drops, and dialogs for folders. The menu of a right click takes real clicks too.
- The tests run side by side, without data races.
- **The owner then wanted the direct tests in the library as well**, so geometry, handles in 2D and 3D, gizmos, snapping, tiles, previews and the order of messages moved too. `recorder` is deleted. They are as exact as before: `Game` has the numbers that the editor asked for, a test takes a handle by its name, and `Silent` with `AnswerOne` lets a game answer late.
- Only tests of plain functions stay in the package `ui`, such as ranking, formatting and thumbnails. So do marks and icons that are only painted: without a window, nothing is painted.
- The handles in 3D did not need the engine's camera. `Frame` and `Matrix3D` in `engine/scene`, which the editor itself uses, are enough.
- Go is replaced as well, so that exporting and making a game have a test through the window. What Go does for them is tested in `project`.
- Moving the panel tests showed a mistake that the old ones did not: the scene took the mouse from the edge of a panel, so a panel could not be made wider. It is fixed.
- To see that the tests notice mistakes, the code was broken in 22 places, one at a time. One got through: the cells that a fast mouse skips while painting. It has a test now.
