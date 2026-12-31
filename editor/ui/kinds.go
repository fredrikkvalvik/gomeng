package ui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// mark is how the editor shows what kind of thing something is, the same everywhere.
type mark struct {
	icon lucide.Icon
	ink  color.NRGBA
}

var (
	sceneInk    = color.NRGBA{R: 0x6c, G: 0xab, B: 0xe8, A: 0xff}
	templateInk = color.NRGBA{R: 0xb7, G: 0x94, B: 0xf0, A: 0xff}
	dataInk     = color.NRGBA{R: 0xe0, G: 0xb0, B: 0x5c, A: 0xff}
	fileInk     = color.NRGBA{R: 0x7c, G: 0xc4, B: 0x8a, A: 0xff}

	sceneMark    = mark{lucide.Clapperboard, sceneInk}
	startMark    = mark{lucide.House, sceneInk} // the scene that the game starts with
	globalMark   = mark{lucide.Globe, sceneInk}
	entityMark   = mark{lucide.Crosshair, sceneInk}
	templateMark = mark{lucide.Component, templateInk}
	dataMark     = mark{lucide.Database, dataInk}
	settingsMark = mark{lucide.Settings, dataInk}
	scriptMark   = mark{lucide.FileCode, fileInk}
	imageMark    = mark{lucide.Image, fileInk}
	modelMark    = mark{lucide.Box, fileInk}
	soundMark    = mark{lucide.Volume2, fileInk}
	fontMark     = mark{lucide.Type, fileInk}

	newScriptMark = mark{lucide.Plus, fileInk}
	packageMark   = mark{lucide.Package, templateInk} // of a component that a package brings
)

// componentMarks are those of the components of the engine.
var componentMarks = map[string]mark{
	"Sprite":     {lucide.Image, sceneInk},
	"Tilemap":    {lucide.Grid3x3, sceneInk},
	"Text":       {lucide.Type, sceneInk},
	"Camera":     {lucide.Video, sceneInk},
	"DepthSort":  {lucide.Layers, sceneInk},
	"Projection": {lucide.Diamond, sceneInk},
	"Fixed":      {lucide.Pin, sceneInk},

	"Transform3D":  {lucide.Move3d, sceneInk},
	"Shape":        {lucide.Shapes, sceneInk},
	"Model":        {lucide.Box, sceneInk},
	"Light":        {lucide.Sun, sceneInk},
	"Camera3D":     {lucide.Camera, sceneInk},
	"Surroundings": {lucide.CloudSun, sceneInk},
	"Shading":      {lucide.Contrast, sceneInk},
	"Facing":       {lucide.Rotate3d, sceneInk},
	"View3D":       {lucide.PictureInPicture, sceneInk},

	"Panel":  {lucide.Square, sceneInk},
	"Button": {lucide.SquareMousePointer, sceneInk},
	"Stack":  {lucide.Rows3, sceneInk},
	"Anchor": {lucide.Anchor, sceneInk},
	"Window": {lucide.AppWindow, sceneInk},
	"Menu":   {lucide.Menu, sceneInk},
	"Theme":  {lucide.Palette, sceneInk},

	"Area":     {lucide.MousePointerClick, sceneInk},
	"Realtime": {lucide.Timer, sceneInk},
}

// componentMark returns the mark of a type of component. Those of packages have the same.
func componentMark(component string) mark {
	if m, ok := componentMarks[component]; ok {
		return m
	}
	return packageMark
}

const markSize = 14

// kindMark returns the mark of what a field can refer to.
func kindMark(kind api.RefKind) mark {
	switch kind.What {
	case api.RefData, api.RefAnimation:
		return dataMark
	case api.RefTemplate:
		return templateMark
	case api.RefScene:
		return sceneMark
	case api.RefEntity:
		return entityMark
	case api.RefModel, api.RefModelAnimation:
		return modelMark
	case api.RefSound:
		return soundMark
	case api.RefFont:
		return fontMark
	}
	return imageMark
}

func (k mark) paint(r *fluidui.Renderer, area fluidui.Rect) {
	// It fails only for an icon that does not exist.
	_ = r.DrawIcon(area, k.icon, fluidui.IconOptions{Color: k.ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
}

// inkIcons gives icons in a tree their colours, which a tree cannot do itself. marks
// returns those that have one, by the ID of the node, and how deep in the tree they are.
func inkIcons(ui *fluidui.UI, view *fluidui.TreeView, indent float64, marks func() map[string]treeMark) {
	root := view.Root()
	rows, ok := ui.Lookup(root.ID + "::rows")
	if !ok {
		return
	}
	paintRows := rows.Paint
	rows.Paint = func(r *fluidui.Renderer, bounds fluidui.Rect) {
		paintRows(r, bounds)
		// The tree says where rows are in the window, and paints them from the first one.
		for id, m := range marks() {
			row, ok := view.RowBounds(id)
			if !ok {
				continue
			}
			first, ok := view.RowBounds(m.first)
			if !ok {
				continue
			}
			top := row.Y - first.Y
			if seen := top - root.ScrollY; seen < -row.H || seen > root.Bounds.H {
				continue
			}
			m.paint(r, fluidui.Rect{X: bounds.X + 4 + float64(m.depth)*indent + 24, Y: bounds.Y + top + (row.H-markSize)/2, W: markSize, H: markSize})
		}
	}
}

type treeMark struct {
	mark
	depth int
	first string // the ID of the first node of the tree
}

// treeMarks finds the marks of nodes for inkIcons.
func treeMarks(nodes []fluidui.TreeNode, of func(id string) (mark, bool)) map[string]treeMark {
	marks, depths := map[string]treeMark{}, map[string]int{}
	parents := map[string]string{}
	for _, n := range nodes {
		parents[n.ID] = n.Parent
	}
	for _, n := range nodes {
		for parent := n.Parent; parent != ""; parent = parents[parent] {
			depths[n.ID]++
		}
		if m, ok := of(n.ID); ok {
			marks[n.ID] = treeMark{mark: m, depth: depths[n.ID], first: nodes[0].ID}
		}
	}
	return marks
}
