package ui

import (
	"errors"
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
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// fileCard is something that a fileBrowser shows: a folder or a file.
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
func (c fileCard) name() string { return path.Base(c.path()) }

// anyKind is the choice of a browser that shows files of all kinds.
const anyKind = "all"

// cardsIn returns what there is to see in a folder: the folders in it that have a file of
// the kind somewhere, and then the files. While there is a search, it returns the files
// below the folder whose path has all the words, not counting the ending that every file
// of its kind has.
func cardsIn(files []session.File, kind, folder, search string) (cards []fileCard) {
	words := strings.Fields(strings.ToLower(search))
	var folders, found []fileCard
	for _, f := range files {
		below, ok := strings.CutPrefix(f.Path, folder+"/")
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
		if name, _, deeper := strings.Cut(below, "/"); deeper {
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

// fileBrowser shows the files of the game as cards, with a search and a way through the
// folders. It is for the UI thread, except for its properties.
type fileBrowser struct {
	m       *model
	id      string
	pick    func(file session.File)
	kind    *fluidui.Property[string] // one of filekind, or anyKind
	folder  *fluidui.Property[string]
	search  *fluidui.Property[string]
	current *fluidui.Property[string] // the path that is marked
	shown   fluidui.Ref[[]fileCard]
}

func newFileBrowser(m *model, id string, pick func(session.File)) *fileBrowser {
	b := &fileBrowser{
		m: m, id: id, pick: pick,
		kind: fluidui.NewProperty(anyKind), folder: fluidui.NewProperty(session.AssetDir),
		search: fluidui.NewProperty(""), current: fluidui.NewProperty(""),
	}
	type place struct{ kind, folder, search string }
	at := fluidui.Computed2(fluidui.Computed2(b.kind, b.folder, func(kind, folder string) place { return place{kind: kind, folder: folder} }), b.search,
		func(p place, search string) place { p.search = search; return p })
	b.shown = fluidui.Computed2(m.files, at, func(files []session.File, p place) []fileCard {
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

func (b *fileBrowser) element() fluidui.Element {
	inFolder := fluidui.Computed(b.folder, func(folder string) bool { return folder != session.AssetDir })
	top := fluidui.FlexRow(
		fluidui.Input().ID(b.id+"/search").AccessibleName("Search for a file").Placeholder("Search").BindValue(b.search).
			OnCommit(func(string) { b.openFirst() }).Grow(1).Basis(fluidui.Px(0)),
		iconButton(b.id+"/up", "arrow-up", "Go to the folder above", func() { b.folder.Set(path.Dir(b.folder.Get())) }).BindEnabled(inFolder),
		fluidui.Text("").ID(b.id+"/folder").BindText(b.folder).Muted().Truncate().Grow(1).Basis(fluidui.Px(0)),
	).Gap(space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink()
	const cardsPart = "/cards"
	area := fluidui.ScrollArea().ID(b.id + "/area").Grow(1).Width(fluidui.Percent(100))
	area = bind(area, b.shown, fluidui.Target[[]fileCard]{
		Name: "cards", OneWay: true,
		Apply: func(ui *fluidui.UI, area *fluidui.Widget, cards []fileCard) error {
			if _, exists := ui.Lookup(b.id + cardsPart); exists {
				if err := ui.Remove(b.id + cardsPart); err != nil {
					return err
				}
			}
			return ui.AddChildTree(area.ID, b.cards(cards).ID(b.id+cardsPart))
		},
	})
	return fluidui.FlexColumn(top, area).ID(b.id).Gap(space).Width(fluidui.Percent(100))
}

func (b *fileBrowser) cards(cards []fileCard) fluidui.Element {
	if len(cards) == 0 {
		text := "Nothing found."
		if b.search.Get() == "" {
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
		picture = fluidui.NewIcon(lucide.Folder, fluidui.IconOptions{}).Size(cardPicture/2, cardPicture/2)
	case c.file.Kind == api.FileImage:
		picture = fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) { b.paint(r, bounds, c.file) }).Size(cardPicture, cardPicture)
	default:
		picture = fluidui.NewIcon(iconOf(c.file.Kind), fluidui.IconOptions{}).Size(cardPicture/2, cardPicture/2)
	}
	marked := b.current.Get() == c.file.Path && c.folder == ""
	card := fluidui.FlexColumn(
		wideButton(b.id+"/"+c.path(), c.name(), func() { b.open(c) }).WithTooltip(c.path()),
		fluidui.FlexRow(picture).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Height(fluidui.Px(cardPicture)).NoShrink(),
		fluidui.Text(c.name()).FontSize(11).Truncate().MaxWidth(fluidui.Px(cardWidth-space)),
	).Size(cardWidth, cardHeight).Padding(space).Gap(space).Align(fluidui.AlignCenter).NoShrink()
	if marked {
		card = card.Background(paint(fluidui.ColorSecondary))
	}
	return card
}

func (b *fileBrowser) paint(r *fluidui.Renderer, bounds fluidui.Rect, file session.File) {
	bitmap := b.m.thumbnails.of(b.m.dir.Get(), file)
	if bitmap == nil {
		return
	}
	width, height := bitmap.Size()
	scale := cardPicture / float64(thumbnailSide)
	w, h := float64(width)*scale, float64(height)*scale
	_ = r.DrawBitmap(fluidui.Rect{X: bounds.X + (bounds.W-w)/2, Y: bounds.Y + (bounds.H-h)/2, W: w, H: h}, bitmap, fluidui.ImageFill, 0) // the card then has only its name
}

func iconOf(kind string) lucide.Icon {
	switch kind {
	case api.FileModel:
		return lucide.Box
	case api.FileSound:
		return lucide.Volume2
	case api.FileFont:
		return lucide.Type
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
	}
	return "All files"
}

// kindChoices is the menu for the kind of a browser.
func kindChoices() (options []fluidui.SelectOption) {
	for _, kind := range append([]string{anyKind}, filekind.All()...) {
		options = append(options, fluidui.SelectOption{Value: kind, Label: nameOfKind(kind)})
	}
	return options
}

// filePicker is the dialog that chooses the file of a field.
type filePicker struct {
	open    *fluidui.Property[bool]
	title   *fluidui.Property[string]
	browser *fileBrowser
	field   *field // what gets the file; for the UI thread
}

func newFilePicker(m *model) *filePicker {
	p := &filePicker{open: fluidui.NewProperty(false), title: fluidui.NewProperty("")}
	p.browser = newFileBrowser(m, "pick-file", func(file session.File) { p.choose(file.Path) })
	return p
}

// ask opens the dialog for a field that holds files of a kind.
func (p *filePicker) ask(f *field, kind string) {
	p.field = f
	p.title.Set("Choose " + f.name)
	current := f.chosen.Get()
	if current == noChoice {
		current = ""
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

func filePickerDialog(m *model) fluidui.Element {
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
func (m *model) isMissing(file string, known []session.File) bool {
	if file == noChoice || file == scene.PixelFont || slices.ContainsFunc(known, func(f session.File) bool { return f.Path == file }) {
		return false
	}
	_, err := os.Stat(filepath.Join(m.dir.Get(), filepath.FromSlash(file)))
	return errors.Is(err, os.ErrNotExist)
}
