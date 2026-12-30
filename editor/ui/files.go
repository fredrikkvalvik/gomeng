package ui

import (
	"errors"
	"image/color"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
)

// Kinds that are not files but can be chosen like them. The path of such a File is the key
// of the sheet or the file name of the template.
const (
	sheetKind    = "sheet"
	templateKind = api.FileTemplate
)

// fileCard is something that a fileBrowser shows: a folder, a file, a sheet or a template.
type fileCard struct {
	folder string // its path, if it is one
	file   session.File
}

func (c fileCard) path() string {
	if c.folder != "" {
		return c.folder
	}
	return c.file.Path
}

// name is what the user reads below a card.
func (c fileCard) name() string {
	if c.file.Kind == templateKind {
		return session.SceneTitle(path.Base(c.file.Path))
	}
	return path.Base(c.path())
}

// anyKind is the choice of a browser that shows files of all kinds.
const anyKind = "all"

// cardsIn returns what there is to see in a folder: the folders in it that have a file of
// the kind somewhere, and then the files. While there is a search, it returns the files
// below the folder whose path has all the words, not counting the ending that every file
// of its kind has. Sheets and templates are in no folder.
func cardsIn(files []session.File, kind, folder, search string) (cards []fileCard) {
	words := strings.Fields(strings.ToLower(search))
	var folders, found []fileCard
	for _, f := range files {
		below, ok := f.Path, true
		if !inNoFolder(kind) {
			below, ok = strings.CutPrefix(f.Path, folder+"/")
		}
		if !ok || kind != anyKind && f.Kind != kind {
			continue
		}
		if len(words) > 0 {
			name := strings.ToLower(strings.TrimSuffix(below, path.Ext(below)))
			if !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(name, word) }) {
				found = append(found, fileCard{file: f})
			}
			continue
		}
		if name, _, deeper := strings.Cut(below, "/"); deeper && !inNoFolder(kind) {
			inner := fileCard{folder: folder + "/" + name}
			if !slices.Contains(folders, inner) {
				folders = append(folders, inner)
			}
			continue
		}
		found = append(found, fileCard{file: f})
	}
	return append(folders, found...)
}

func inNoFolder(kind string) bool { return kind == sheetKind || kind == templateKind }

// withOthers adds sheets and templates to files.
func withOthers(files []session.File, tables []session.Table, templates []string) []session.File {
	all := slices.Clip(files)
	for _, t := range tables {
		if t.Name == api.SheetTable {
			for _, e := range t.Entries {
				all = append(all, session.File{Path: e.Key, Kind: sheetKind})
			}
		}
	}
	for _, name := range templates {
		all = append(all, session.File{Path: name, Kind: templateKind})
	}
	return all
}

// fileBrowser shows the files of the game as cards, with a search and a way through the
// folders. It is for the UI thread, except for its properties.
type fileBrowser struct {
	m       *workbench
	id      string
	pick    func(file session.File)
	drags   bool                      // cards can be dragged; then Space no longer opens one, but Enter does
	about   func(session.File) thing  // what the menu of a card is about; nil if cards have none
	kind    *fluidui.Property[string] // one of filekind, or anyKind
	folder  *fluidui.Property[string]
	search  *fluidui.Property[string]
	current *fluidui.Property[string] // the path that is marked
	shown   fluidui.Ref[[]fileCard]
}

func newFileBrowser(m *workbench, id string, pick func(session.File)) *fileBrowser {
	b := &fileBrowser{
		m: m, id: id, pick: pick,
		kind: fluidui.NewProperty(anyKind), folder: fluidui.NewProperty(session.AssetDir),
		search: fluidui.NewProperty(""), current: fluidui.NewProperty(""),
	}
	type place struct{ kind, folder, search string }
	at := fluidui.Computed2(fluidui.Computed2(b.kind, b.folder, func(kind, folder string) place { return place{kind: kind, folder: folder} }), b.search,
		func(p place, search string) place { p.search = search; return p })
	files := fluidui.Computed2(fluidui.Computed2(m.files, m.tables, func(files []session.File, tables []session.Table) []session.File {
		return withOthers(files, tables, nil)
	}), m.templates, func(files []session.File, templates []string) []session.File {
		return withOthers(files, nil, templates)
	})
	b.shown = fluidui.Computed2(files, at, func(files []session.File, p place) []fileCard {
		return cardsIn(files, p.kind, p.folder, p.search)
	})
	return b
}

// start shows the folder of a path, with files of a kind.
func (b *fileBrowser) start(kind, current string) {
	folder := session.AssetDir
	if slices.ContainsFunc(b.m.files.Get(), func(f session.File) bool { return f.Path == current }) {
		folder = path.Dir(current)
	}
	b.kind.Set(kind)
	b.folder.Set(folder)
	b.search.Set("")
	b.current.Set(current)
}

// open does what a click on a card means.
func (b *fileBrowser) open(c fileCard) {
	if c.folder != "" {
		b.folder.Set(c.folder)
		return
	}
	b.current.Set(c.file.Path)
	b.pick(c.file)
}

// openFirst picks the first file that the search has found, for Enter.
func (b *fileBrowser) openFirst() {
	cards := b.shown.Get()
	if b.search.Get() != "" && len(cards) > 0 {
		b.open(cards[0])
	}
}

const (
	cardWidth, cardHeight = 92, 96
	cardPicture           = 64
	mostCards             = 200 // more than one looks through; a search finds the rest
)

// element shows the browser. more goes to the right of the search.
func (b *fileBrowser) element(more ...fluidui.Element) fluidui.Element {
	inFolder := fluidui.Computed2(b.folder, b.kind, func(folder, kind string) bool { return folder != session.AssetDir && !inNoFolder(kind) })
	where := fluidui.Computed2(b.folder, b.kind, func(folder, kind string) string {
		if inNoFolder(kind) {
			return ""
		}
		return folder
	})
	top := fluidui.FlexRow(append([]fluidui.Element{
		fluidui.Input().ID(b.id + "/search").AccessibleName("Search for a file").Placeholder("Search").BindValue(b.search).
			OnCommit(func(string) { b.openFirst() }).Grow(1).Basis(fluidui.Px(0)),
		iconButton(b.id+"/up", "arrow-up", "Go to the folder above", func() { b.folder.Set(path.Dir(b.folder.Get())) }).BindEnabled(inFolder),
		fluidui.Text("").ID(b.id + "/folder").BindText(where).Muted().Truncate().Grow(1).Basis(fluidui.Px(0)),
	}, more...)...).Gap(space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink()
	const cardsPart = "/cards"
	area := fluidui.ScrollArea().ID(b.id + "/area").Grow(1).Width(fluidui.Percent(100))
	var now []fileCard // what the cards are for
	area = bind(area, b.shown, fluidui.Target[[]fileCard]{
		Name: "cards", OneWay: true,
		Apply: func(ui *fluidui.UI, area *fluidui.Widget, cards []fileCard) error {
			if _, exists := ui.Lookup(b.id + cardsPart); exists {
				if slices.Equal(cards, now) {
					return nil // or a card would be gone while the user drags it
				}
				if err := ui.Remove(b.id + cardsPart); err != nil {
					return err
				}
			}
			if err := ui.AddChildTree(area.ID, b.cards(cards).ID(b.id+cardsPart)); err != nil {
				return err
			}
			now = cards
			return nil
		},
	})
	if b.about != nil {
		area = b.m.commandMenu(b.id+"/menu", area, b.cardAt)
	}
	return fluidui.FlexColumn(top, area).ID(b.id).Gap(space).Width(fluidui.Percent(100))
}

// cardAt returns what the card at a point in the window is about.
func (b *fileBrowser) cardAt(x, y float64) thing {
	ui := b.m.ui.Load()
	for _, c := range b.shown.Get() {
		if at, ok := ui.Bounds(b.id + "/" + c.path()); ok && c.folder == "" && at.Contains(x, y) {
			return b.about(c.file)
		}
	}
	return thing{kind: inert}
}

func (b *fileBrowser) cards(cards []fileCard) fluidui.Element {
	if len(cards) == 0 {
		text := "Nothing found."
		switch kind := b.kind.Get(); {
		case b.search.Get() != "":
		case kind == sheetKind:
			text = "There are no sheets yet. Make one under Data."
		case kind == templateKind:
			text = "There are no templates yet. Make one in the menu with the scenes, and it can be placed from here."
		default:
			text = "There are no such files yet. Put them in the folder " + b.folder.Get() + " of the game, and they show up here."
		}
		return fluidui.FlexColumn(fluidui.Text(text).Muted()).Padding(2 * space).Width(fluidui.Percent(100))
	}
	left := len(cards) - mostCards
	elements := make([]fluidui.Element, 0, min(len(cards), mostCards)+1)
	for _, c := range cards[:min(len(cards), mostCards)] {
		elements = append(elements, b.card(c))
	}
	if left > 0 {
		elements = append(elements, fluidui.Text(strconv.Itoa(left)+" more. Search to find them.").Muted())
	}
	return fluidui.FlexRow(elements...).Wrap().Gap(space).Width(fluidui.Percent(100))
}

func (b *fileBrowser) card(c fileCard) fluidui.Element {
	var picture fluidui.Element
	switch {
	case c.folder != "":
		picture = fluidui.NewIcon(lucide.Folder, fluidui.IconOptions{Color: fileInk}).Size(cardPicture/2, cardPicture/2)
	case hasThumbnail(c.file.Kind) || c.file.Kind == sheetKind:
		picture = fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
			if !b.paint(r, bounds, c.file) && c.file.Kind != api.FileImage && c.file.Kind != sheetKind {
				const side = cardPicture / 2
				area := fluidui.Rect{X: bounds.X + (bounds.W-side)/2, Y: bounds.Y + (bounds.H-side)/2, W: side, H: side}
				_ = r.DrawIcon(area, iconOf(c.file.Kind), fluidui.IconOptions{Color: fileInkOf(c.file.Kind)}) // the card then has only its name
			}
		}).Size(cardPicture, cardPicture)
	case c.file.Kind == api.FileSound:
		picture = iconButton(b.id+"/"+c.path()+"/play", "play", "Play or stop "+c.name(), func() { b.m.listen(c.file) })
	default:
		picture = fluidui.NewIcon(iconOf(c.file.Kind), fluidui.IconOptions{Color: fileInkOf(c.file.Kind)}).Size(cardPicture/2, cardPicture/2)
	}
	marked := b.current.Get() == c.file.Path && c.folder == ""
	button := wideButton(b.id+"/"+c.path(), c.name(), func() { b.open(c) }).WithTooltip(c.path()).WithTooltipOptions(tips)
	button.Widget.Draggable, button.Widget.DragType, button.Widget.DragData = b.drags && c.folder == "", cardDrag, c
	button.Widget.DragPaint = func(r *fluidui.Renderer, bounds fluidui.Rect) { b.paintDragged(r, bounds, c) }
	card := fluidui.FlexColumn(
		button,
		fluidui.FlexRow(picture).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Height(fluidui.Px(cardPicture)).NoShrink(),
		fluidui.Text(c.name()).FontSize(11).Truncate().MaxWidth(fluidui.Px(cardWidth-space)),
	).Size(cardWidth, cardHeight).Padding(space).Gap(space).Align(fluidui.AlignCenter).NoShrink()
	if marked {
		card = card.Background(paint(fluidui.ColorSecondary))
	}
	return card
}

// paintDragged draws what follows the pointer while a card is dragged.
func (b *fileBrowser) paintDragged(r *fluidui.Renderer, bounds fluidui.Rect, c fileCard) {
	if b.paint(r, bounds, c.file) {
		return
	}
	bounds.Y, bounds.H = bounds.Y+(bounds.H-rowHeight)/2, rowHeight
	r.Button(bounds, c.name(), fluidui.Outline, fluidui.State{})
}

// paint draws the thumbnail of a file, or of the image of a sheet. It returns false if there
// is none.
func (b *fileBrowser) paint(r *fluidui.Renderer, bounds fluidui.Rect, file session.File) bool {
	if file.Kind == sheetKind {
		image := sheetIn(b.m.tableNamed(api.SheetTable), file.Path).sheet.Image
		at := slices.IndexFunc(b.m.files.Get(), func(f session.File) bool { return f.Path == string(image) })
		if at < 0 {
			return false
		}
		file = b.m.files.Get()[at]
	}
	if !hasThumbnail(file.Kind) {
		return false
	}
	bitmap := b.m.thumbnails.of(file)
	if bitmap == nil {
		return false
	}
	width, height := bitmap.Size()
	scale := cardPicture / float64(thumbnailSide)
	w, h := float64(width)*scale, float64(height)*scale
	_ = r.DrawBitmap(fluidui.Rect{X: bounds.X + (bounds.W-w)/2, Y: bounds.Y + (bounds.H-h)/2, W: w, H: h}, bitmap, fluidui.ImageFill, 0) // the card then has only its name
	return true
}

func fileInkOf(kind string) color.Color {
	if kind == templateKind {
		return templateInk
	}
	return fileInk
}

func iconOf(kind string) lucide.Icon {
	switch kind {
	case api.FileModel:
		return lucide.Box
	case api.FileSound:
		return lucide.Volume2
	case api.FileFont:
		return lucide.Type
	case templateKind:
		return lucide.Component
	}
	return lucide.Image
}

// nameOfKind is what the user calls files of a kind.
func nameOfKind(kind string) string {
	switch kind {
	case api.FileImage:
		return "Images"
	case api.FileModel:
		return "Models"
	case api.FileSound:
		return "Sounds"
	case api.FileFont:
		return "Fonts"
	case sheetKind:
		return "Sheets"
	case templateKind:
		return "Templates"
	}
	return "All files"
}

// kindChoices is the menu for the kind of a browser.
func kindChoices() (options []fluidui.SelectOption) {
	for _, kind := range slices.Concat([]string{anyKind}, filekind.All(), []string{sheetKind, templateKind}) {
		options = append(options, fluidui.SelectOption{Value: kind, Label: nameOfKind(kind)})
	}
	return options
}

func filesControls(b *fileBrowser) []fluidui.Element {
	return []fluidui.Element{
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{Options: kindChoices(), OnChange: b.kind.Set}).ID("files-kind").AccessibleName("Kind of file").
			BindValue(b.kind).Height(fluidui.Px(rowHeight)).Width(fluidui.Px(130)),
	}
}

// filesPane has everything that can be used in a scene or a field, to drag it there.
func filesPane(b *fileBrowser) fluidui.Element {
	return fluidui.FlexColumn(b.element().Grow(1)).Padding(space, space, 0, 2*space)
}

// cardThing returns what the menu of a card is about.
func (m *model) cardThing(file session.File) thing {
	switch file.Kind {
	case sheetKind:
		return m.entryOf(api.SheetTable, file.Path)
	case templateKind:
		return m.thingAt(session.Place{Scene: file.Path})
	}
	return thing{kind: inert}
}

// openCard does what a click on a card of the panel means: it shows more of it, if there is
// a place for that.
func (m *model) openCard(file session.File) {
	switch file.Kind {
	case api.FileSound:
		m.listen(file)
	case sheetKind:
		m.follow(session.Place{Table: api.SheetTable, Key: file.Path})
	case templateKind:
		m.clickTemplate(file)
	}
}

// listen plays a sound, or stops it if it plays.
func (m *workbench) listen(file session.File) {
	m.report(m.playSound(filepath.Join(m.dir.Get(), filepath.FromSlash(file.Path))))
}

// filePicker is the dialog that chooses the file of a field.
type filePicker struct {
	open    *fluidui.Property[bool]
	title   *fluidui.Property[string]
	browser *fileBrowser
	field   *field // what gets the file; for the UI thread
}

func newFilePicker(m *workbench) *filePicker {
	p := &filePicker{open: fluidui.NewProperty(false), title: fluidui.NewProperty("")}
	p.browser = newFileBrowser(m, "pick-file", func(file session.File) {
		if file.Kind == templateKind {
			p.choose(templateName(file.Path)) // as scripts spawn it
			return
		}
		p.choose(file.Path)
	})
	return p
}

// ask opens the dialog for a field that holds files of a kind.
func (p *filePicker) ask(f *field, kind string) {
	p.field = f
	p.title.Set("Choose " + f.name)
	current := f.chosen.Get()
	if current == noChoice {
		current = ""
	} else if kind == templateKind {
		current = templateFile(current)
	}
	p.browser.start(kind, current)
	p.open.Set(true)
}

// choose gives the field a path, or none if that is empty.
func (p *filePicker) choose(path string) {
	p.open.Set(false)
	if p.field != nil {
		p.field.commitChoice(choiceOf(path))
	}
	p.field = nil
}

func filePickerDialog(m *workbench) fluidui.Element {
	const id = "file-picker"
	p := m.picker
	return fluidui.Dialog(
		p.browser.element().Height(fluidui.Px(380)),
		fluidui.FlexRow(
			fluidui.Button("None").ID(id+"-none").Variant(fluidui.Outline).OnClick(func() { p.choose("") }),
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
		).Gap(2*space).Justify(fluidui.JustifyEnd),
	).ID(id).BindTitle(p.title).BindOpen(p.open).Width(fluidui.Px(640))
}

// isMissing says if a path leads to no file of the game. known are those in its assets.
func (m *workbench) isMissing(file string, known []session.File) bool {
	if file == noChoice || file == api.PixelFont || slices.ContainsFunc(known, func(f session.File) bool { return f.Path == file }) {
		return false
	}
	_, err := os.Stat(filepath.Join(m.dir.Get(), filepath.FromSlash(file)))
	return errors.Is(err, os.ErrNotExist)
}
