package ui

import (
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// fileCard is something that a fileBrowser shows: a folder or an asset.
type fileCard struct {
	folder paths.InGame // if it is one
	asset  asset
}

func (c fileCard) path() string {
	if c.folder.IsSet() {
		return string(c.folder)
	}
	return string(c.asset.name)
}

// name is what the user reads below a card.
func (c fileCard) name() string {
	if c.folder.IsSet() {
		return string(c.folder.Base())
	}
	return c.asset.title()
}

// anyKind is the choice of a browser that shows files of all kinds.
var anyKind api.RefKind

// cardsIn returns what there is to see in a folder: the folders in it that have a file of
// the kind somewhere, and then the files. While there is a search, it returns the files of
// all folders whose path has all the words, not counting the ending that every file of its
// kind has. What is in no folder is only there for its own kind.
func cardsIn(all []asset, kind api.RefKind, folder paths.InGame, search string) (cards []fileCard) {
	words := strings.Fields(strings.ToLower(search))
	if len(words) > 0 {
		folder = filekind.AssetDir
	}
	var folders, found []fileCard
	for _, a := range all {
		if a.kind != kind && (kind != anyKind || !a.inFolder()) {
			continue
		}
		below, name := string(a.name), string(a.name)
		if a.inFolder() {
			file := filekind.Path(a.kind.What, a.name)
			if !file.IsIn(folder) {
				continue
			}
			inside := string(file.From(folder))
			below, name = inside, strings.TrimSuffix(inside, path.Ext(inside))
		}
		if len(words) > 0 {
			if hasWords(name, words) {
				found = append(found, fileCard{asset: a})
			}
			continue
		}
		if first, _, deeper := strings.Cut(below, "/"); deeper && a.inFolder() {
			inner := fileCard{folder: paths.NewInGame(first).In(folder)}
			if !slices.Contains(folders, inner) {
				folders = append(folders, inner)
			}
			continue
		}
		found = append(found, fileCard{asset: a})
	}
	return append(folders, found...)
}

// hasWords says if a text has all words of a search, which are in lower case.
func hasWords(text string, words []string) bool {
	text = strings.ToLower(text)
	return !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(text, word) })
}

// fileBrowser shows the assets of the game as cards, with a search and a way through the
// folders. It is for the UI thread, except for its properties.
type fileBrowser struct {
	m       *workbench
	id      elementID
	pick    func(asset)
	drags   bool              // cards can be dragged; then Space no longer opens one, but Enter does
	about   func(asset) thing // what the menu of a card is about; nil if cards have none
	kind    *fluidui.Property[api.RefKind]
	folder  *fluidui.Property[paths.InGame]
	search  *fluidui.Property[string]
	current *fluidui.Property[api.RefName] // the one that is marked
	shown   fluidui.Ref[[]fileCard]
}

// filesID is the browser in the panel Files.
const filesID elementID = "files"

func newFileBrowser(m *workbench, id elementID, all fluidui.Ref[[]asset], pick func(asset)) *fileBrowser {
	b := &fileBrowser{
		m: m, id: id, pick: pick,
		kind: fluidui.NewProperty(anyKind), folder: fluidui.NewProperty(filekind.AssetDir),
		search: fluidui.NewProperty(""), current: fluidui.NewProperty(api.NoRefName),
	}
	type place struct {
		kind   api.RefKind
		folder paths.InGame
		search string
	}
	at := fluidui.Computed2(fluidui.Computed2(b.kind, b.folder, func(kind api.RefKind, folder paths.InGame) place { return place{kind: kind, folder: folder} }), b.search,
		func(p place, search string) place { p.search = search; return p })
	b.shown = fluidui.Computed2(all, at, func(all []asset, p place) []fileCard {
		return cardsIn(all, p.kind, p.folder, p.search)
	})
	return b
}

// start shows the folder that something is in, with files of a kind.
func (b *fileBrowser) start(kind api.RefKind, current api.RefName) {
	folder := filekind.AssetDir
	if file := filekind.Path(kind.What, current); slices.ContainsFunc(b.m.files.Get(), func(f session.File) bool { return f.Path == file }) {
		folder = file.Folder()
	}
	b.kind.Set(kind)
	b.folder.Set(folder)
	b.search.Set("")
	b.current.Set(current)
}

// open does what a click on a card means.
func (b *fileBrowser) open(c fileCard) {
	if c.folder.IsSet() {
		b.folder.Set(c.folder)
		return
	}
	b.current.Set(c.asset.name)
	b.pick(c.asset)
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
	hasFolders := fluidui.Computed(b.kind, inFolders)
	inFolder := fluidui.Computed(b.folder, func(folder paths.InGame) bool { return folder != filekind.AssetDir })
	top := fluidui.FlexRow(append([]fluidui.Element{
		fluidui.Input().ID(string(b.id + "/search")).AccessibleName("Search for a file").Placeholder("Search").BindValue(b.search).
			OnCommit(func(string) { b.openFirst() }).Grow(1).Basis(fluidui.Px(0)),
		iconButton(b.id+"/up", lucide.ArrowUp, "Go to the folder above", func() { b.folder.Set(b.folder.Get().Folder()) }).BindEnabled(inFolder).BindVisible(hasFolders),
		fluidui.Text("").ID(string(b.id + "/folder")).BindText(fluidui.Computed(b.folder, func(folder paths.InGame) string { return string(folder) })).Muted().Truncate().Grow(1).Basis(fluidui.Px(0)).BindVisible(hasFolders),
	}, more...)...).Gap(space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink()
	area := cardArea(b.id, b.shown, b.cards)
	if b.about != nil {
		area = b.m.commandMenu(b.id+"/menu", area, b.cardAt)
	}
	return fluidui.FlexColumn(top, area).ID(string(b.id)).Gap(space).Width(fluidui.Percent(100))
}

// areaPart is the part with the cards of what has a cardArea.
const areaPart elementID = "/area"

// cardArea scrolls through cards, which element makes again when there are others.
func cardArea[T any](in elementID, shown fluidui.Ref[[]T], element func([]T) fluidui.Element) fluidui.Element {
	cardsID := string(in + "/cards")
	var now []T // what the cards are for
	return bind(fluidui.ScrollArea().ID(string(in+areaPart)).Grow(1).Width(fluidui.Percent(100)), shown, fluidui.Target[[]T]{
		Name: "cards", OneWay: true,
		Apply: func(ui *fluidui.UI, area *fluidui.Widget, cards []T) error {
			if _, exists := ui.Lookup(cardsID); exists {
				if reflect.DeepEqual(cards, now) {
					return nil // or a card would be gone while the user drags it
				}
				if err := ui.Remove(cardsID); err != nil {
					return err
				}
			}
			if err := ui.AddChildTree(area.ID, element(cards).ID(cardsID)); err != nil {
				return err
			}
			now = cards
			return nil
		},
	})
}

// noCards is there when a search has found nothing.
func noCards() fluidui.Element {
	return fluidui.FlexColumn(fluidui.Text("Nothing found.").Muted()).Padding(2 * space).Width(fluidui.Percent(100))
}

// cardElement is a card that button is as large as. Below its picture is a name, and maybe more.
func cardElement(button, picture fluidui.Element, pictureHeight float64, name string, more ...fluidui.Element) fluidui.Element {
	return fluidui.FlexColumn(append([]fluidui.Element{
		button,
		fluidui.FlexRow(picture).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).Height(fluidui.Px(pictureHeight)).NoShrink(),
		cardText(name),
	}, more...)...).Width(fluidui.Px(cardWidth)).Padding(space).Gap(space).Align(fluidui.AlignCenter).NoShrink()
}

// cardText is a line below the picture of a card.
func cardText(text string) fluidui.Element {
	return fluidui.Text(text).FontSize(11).Truncate().MaxWidth(fluidui.Px(cardWidth - space))
}

func (b *fileBrowser) cardID(c fileCard) elementID { return b.id + "/" + elementID(c.path()) }

// cardAt returns what the card at a point in the window is about.
func (b *fileBrowser) cardAt(x, y float64) thing {
	ui := b.m.ui.Load()
	for _, c := range b.shown.Get() {
		if at, ok := ui.Bounds(string(b.cardID(c))); ok && !c.folder.IsSet() && at.Contains(x, y) {
			return b.about(c.asset)
		}
	}
	return thing{kind: inert}
}

func (b *fileBrowser) cards(cards []fileCard) fluidui.Element {
	if len(cards) == 0 {
		return noCards()
	}
	left := len(cards) - mostCards
	elements := make([]fluidui.Element, 0, min(len(cards), mostCards)+1)
	for _, c := range cards[:min(len(cards), mostCards)] {
		elements = append(elements, b.card(c))
	}
	if left > 0 {
		elements = append(elements, fluidui.Text(strconv.Itoa(left)+" more. Search to find them.").Muted())
	}
	return fluidui.FlexRow(elements...).AccessibleName("Cards").Wrap().Gap(space).Width(fluidui.Percent(100))
}

func (b *fileBrowser) card(c fileCard) fluidui.Element {
	var picture fluidui.Element
	switch {
	case c.folder.IsSet():
		picture = fluidui.NewIcon(lucide.Folder, fluidui.IconOptions{Color: fileInk}).Size(cardPicture/2, cardPicture/2)
	case c.asset.kind.What == api.RefSound:
		picture = iconButton(b.cardID(c)+"/play", lucide.Play, "Play or stop "+c.name(), func() { b.m.listen(c.asset) })
	default:
		picture = fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
			if !b.paint(r, bounds, c.asset) {
				const side = cardPicture / 2
				kindMark(c.asset.kind).paint(r, fluidui.Rect{X: bounds.X + (bounds.W-side)/2, Y: bounds.Y + (bounds.H-side)/2, W: side, H: side})
			}
		}).Size(cardPicture, cardPicture)
	}
	marked := !c.folder.IsSet() && b.current.Get() == c.asset.name
	button := wideButton(b.cardID(c), c.name(), func() { b.open(c) }).WithTooltip(c.path()).WithTooltipOptions(tips)
	button.Widget.Draggable, button.Widget.DragType, button.Widget.DragData = b.drags && !c.folder.IsSet(), cardDrag, c
	button.Widget.DragPaint = func(r *fluidui.Renderer, bounds fluidui.Rect) { b.paintDragged(r, bounds, c) }
	card := cardElement(button, picture, cardPicture, c.name()).Height(fluidui.Px(cardHeight))
	if marked {
		card = card.Background(paint(fluidui.ColorSecondary))
	}
	return card
}

// paintDragged draws what follows the pointer while a card is dragged.
func (b *fileBrowser) paintDragged(r *fluidui.Renderer, bounds fluidui.Rect, c fileCard) {
	if b.paint(r, bounds, c.asset) {
		return
	}
	bounds.Y, bounds.H = bounds.Y+(bounds.H-rowHeight)/2, rowHeight
	r.Button(bounds, c.name(), fluidui.Outline, fluidui.State{})
}

// paint draws the picture of an entry or an animation, or the thumbnail of a file. That of a
// model is also there for its animations. It returns false if there is none.
func (b *fileBrowser) paint(r *fluidui.Renderer, bounds fluidui.Rect, a asset) bool {
	if kind, owner, ok := a.kind.Owner(a.name); ok && inFolders(kind) {
		a = asset{kind, owner}
	}
	if a.kind.Table.IsSet() || a.kind == animationKind {
		sprite, ok := b.m.pictureOf(a)
		if !ok {
			return false
		}
		if sprite.Shown().IsSet() {
			b.m.sprites.paint(r, bounds, sprite)
			return true
		}
		a = assetOf(data.TargetOf(sprite.Image))
		if !slices.Contains(b.m.assets.Get(), a) {
			return false
		}
	}
	if !hasThumbnail(a.kind.What) {
		return false
	}
	bitmap := b.m.thumbnails.of(session.File{Path: filekind.Path(a.kind.What, a.name), Kind: a.kind.What})
	if bitmap == nil {
		return false
	}
	width, height := bitmap.Size()
	scale := cardPicture / float64(thumbnailSide)
	w, h := float64(width)*scale, float64(height)*scale
	_ = r.DrawBitmap(fluidui.Rect{X: bounds.X + (bounds.W-w)/2, Y: bounds.Y + (bounds.H-h)/2, W: w, H: h}, bitmap, fluidui.ImageFill, 0) // the card then has only its name
	return true
}

// nameOfKind is what the user calls the files of a kind in the panel.
func nameOfKind(kind api.RefKind) string {
	switch kind {
	case anyKind:
		return "All files"
	case sheetKind:
		return "Sheets"
	case templateKind:
		return "Templates"
	}
	return map[api.RefType]string{api.RefImage: "Images", api.RefModel: "Models", api.RefSound: "Sounds", api.RefFont: "Fonts"}[kind.What]
}

// panelKinds returns the kinds that the panel can show.
func panelKinds() []api.RefKind {
	kinds := []api.RefKind{anyKind}
	for _, file := range filekind.All() {
		kinds = append(kinds, api.RefKind{What: file})
	}
	return append(kinds, sheetKind, templateKind)
}

func filesControls(b *fileBrowser) []fluidui.Element {
	var options []fluidui.SelectOption
	kinds := map[string]api.RefKind{}
	for _, kind := range panelKinds() {
		name := nameOfKind(kind)
		options, kinds[name] = append(options, fluidui.SelectOption{Value: name, Label: name}), kind
	}
	return []fluidui.Element{
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{Options: options, OnChange: func(name string) { b.kind.Set(kinds[name]) }}).ID("files-kind").AccessibleName("Kind of file").
			BindValue(fluidui.Computed(b.kind, nameOfKind)).Height(fluidui.Px(rowHeight)).Width(fluidui.Px(130)),
	}
}

// filesPane has everything that can be used in a scene or a field, to drag it there.
func filesPane(b *fileBrowser) fluidui.Element {
	return fluidui.FlexColumn(b.element().Grow(1)).Padding(space, space, 0, 2*space)
}

// cardThing returns what the menu of a card is about.
func (m *model) cardThing(a asset) thing {
	switch a.kind {
	case sheetKind:
		return m.entryOf(a.kind.Entry(a.name))
	case templateKind:
		return m.thingAt(session.Place{Scene: filekind.Path(api.RefTemplate, a.name)})
	}
	return thing{kind: aFile, file: a}
}

// openCard does what a click on a card of the panel means: it shows more of it, if there is
// a place for that.
func (m *model) openCard(a asset) {
	switch {
	case a.kind.What == api.RefSound:
		m.listen(a)
	case a.kind == sheetKind:
		m.follow(session.Place{DataID: a.kind.Entry(a.name)})
	case a.kind == templateKind:
		m.clickTemplate(a)
	}
}

// listen plays a sound, or stops it if it plays.
func (m *workbench) listen(sound asset) {
	m.report(m.playSound(filekind.Path(sound.kind.What, sound.name).OnDisk(m.dir.Get())))
}
