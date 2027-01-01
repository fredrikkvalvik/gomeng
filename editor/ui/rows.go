package ui

import (
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// This file draws the rows of the inspector and of whatever else has some. What there is to draw
// comes from a form.

// rowsPanel makes a panel of rows. Every panel that has them comes from here, so each has the
// button that folds them all. rows is called when the panel shows, without mu held.
func rowsPanel(m *workbench, v panelView, id elementID, rows func() *fluidui.Property[[]row]) panelView {
	v.controls = func() []fluidui.Element { return []fluidui.Element{foldAllButton(m, id, rows())} }
	v.content = func(*fluidui.UI) fluidui.Element { return rowsArea(m, id, rows()) }
	return v
}

// rowsArea shows some rows, and is for what is no panel.
func rowsArea(m *workbench, id elementID, rows *fluidui.Property[[]row]) fluidui.Element {
	return withRows(m, fluidui.ScrollArea().ID(string(id)).Grow(1).Width(fluidui.Percent(100)), id, rows)
}

func inspectorPanel(m *workbench) panelView {
	return rowsPanel(m, panelView{name: inspectorView, title: "Inspector"}, inspectorID, func() *fluidui.Property[[]row] { return m.rows })
}

// foldAllButton is there while the rows have a header.
func foldAllButton(m *workbench, id elementID, rows *fluidui.Property[[]row]) fluidui.Element {
	return openOrCloseAll("fold-all/"+id, func() { m.foldAll(rows) }).
		BindVisible(fluidui.Computed(rows, func(now []row) bool { return slices.ContainsFunc(now, row.folds) }))
}

// openOrCloseAll is the button for everything in a list that folds.
func openOrCloseAll(id elementID, onClick func()) fluidui.Element {
	return iconButton(id, lucide.ChevronsUpDown, "Open or close all", onClick)
}

// withRows puts rows in an element with an ID. They are made again when they change. A
// fluidui.List would do that by itself, but there Tab cannot leave a row.
func withRows(m *workbench, area fluidui.Element, id elementID, rows *fluidui.Property[[]row]) fluidui.Element {
	rowsID := string(id + "/rows")
	return bind(area, rows, fluidui.Target[[]row]{
		Name: "rows", OneWay: true,
		Apply: func(ui *fluidui.UI, area *fluidui.Widget, now []row) error {
			// The controls here are about to go.
			if m.dragged != nil && !m.hasElsewhere(m.dragged.f, rows) {
				m.putBackNumber()
			}
			if m.active != nil && !m.hasElsewhere(m.active, rows) {
				m.leaveField()
			}
			if _, exists := ui.Lookup(rowsID); exists {
				if err := ui.Remove(rowsID); err != nil {
					return err
				}
			}
			elements := make([]fluidui.Element, len(now))
			for i, r := range now {
				elements[i] = m.fieldMenu(r, rowElement(m, r))
			}
			return ui.AddChildTree(area.ID, fluidui.FlexColumn(elements...).ID(rowsID).Gap(2).Width(fluidui.Percent(100)))
		},
	})
}

// rowElement draws a row. Most kinds have a function of their own; the others are a name with a
// control after it.
func rowElement(m *workbench, r row) fluidui.Element {
	if element := m.drawn[r.kind]; element != nil {
		return element(r)
	}
	switch r.kind {
	case headerRow:
		return headerElement(m, r)
	case itemsRow:
		m.mu.Lock()
		l := m.lists[r.key]
		m.mu.Unlock()
		return l.element(r)
	case noteRow:
		return lineOf(r, fluidui.Text(r.label).Muted().Truncate().Grow(1))
	case toolRow:
		return toolElement(m, r)
	case toolMenuRow:
		return toolMenu(m, r)
	case toolButtonRow:
		return toolButton(m, r)
	case toolSelectRow:
		return toolSelect(m, r)
	case toolTextRow:
		return toolText(r, m.field(r.key))
	case sectionRow:
		return sectionElement(m, r)
	case problemRow:
		return problemElement(r)
	case groupRow:
		title := []fluidui.Element{wideName(m, fluidui.Text(r.label).Weight(600), r.comment)}
		if r.template.IsSet() {
			title = append(title, followButton(r, m.field(r.key)))
		}
		return lineOf(r, title...)
	case blocksRow:
		return blocksElement(m, r)
	case blockRow:
		return blockElement(m, r)
	case useRow:
		return lineOf(r,
			wideButton(r.key, r.label, func() { m.follow(r.to) }),
			fluidui.Text(r.label).Truncate().Grow(1),
			fluidui.NewIcon(lucide.ArrowRight, fluidui.IconOptions{}).Size(14, 14))
	case referenceRow:
		return referenceElement(m, r, m.field(r.key))
	case spriteRow:
		return spriteElement(m, r, m.field(r.key))
	case curveRow:
		return curveElement(r, m.field(r.key))
	case colorRow:
		return colorElement(m, r, m.field(r.key))
	default:
		return fieldElement(m, r, m.field(r.key))
	}
}

// fieldElement is the name of a field and the control for its value.
func fieldElement(m *workbench, r row, f *field) fluidui.Element {
	parts := []fluidui.Element{rowLabel(m, r)}
	switch r.kind {
	case boolRow:
		parts = append(parts, faded(describedAs(fluidui.Switch().ID(string(r.key+"/on")).AccessibleName(r.label), r.comment).BindChecked(f.on).OnChange(f.commitBool), f.missing))
	case choiceRow:
		menu := describedAs(fluidui.NewNativeSelect(fluidui.NativeSelectProps{Options: r.options, OnChange: f.commitChoice}).ID(string(r.key+"/choice")).AccessibleName(r.label), r.comment)
		parts = append(parts, faded(menu.BindValue(f.chosen).Height(fluidui.Px(rowHeight)).Grow(1).Basis(fluidui.Px(0)), f.missing))
	case readOnlyRow:
		parts = append(parts, faded(fluidui.Text("").ID(string(r.key+valuePart)).BindText(f.inputs[0].text).Truncate().Grow(1), f.missing))
	case vectorRow, vector3Row:
		tones := []fluidui.Tone{fluidui.ToneDestructive, fluidui.ToneSuccess, fluidui.ToneInfo}
		for i := range r.kind.numbers() {
			parts = append(parts, fluidui.Text(axes[i]).Tone(tones[i]).NoShrink(), textField(m, r, f, i))
		}
	default:
		input := textField(m, r, f, 0)
		if r.low < r.high {
			parts = append(parts, sliderElement(r, f))
			input = fluidui.FlexRow(input).Width(fluidui.Px(sliderNumber)).NoShrink()
		}
		parts = append(parts, input)
	}
	if r.template.IsSet() {
		parts = append(parts, followButton(r, f))
	}
	return lineOf(r, parts...)
}

// rowLabel is the name in front of the controls of a row.
func rowLabel(m *workbench, r row) fluidui.Element {
	width := float64(labelWidth)
	if r.inside {
		width -= insideBlock // so that all controls begin at the same place
	}
	label := fluidui.Text(r.label).Muted().Width(fluidui.Px(width))
	if r.kind.numbers() > 0 {
		return explained(m, label.MinWidth(fluidui.Px(leastLabel)).Truncate(), r.comment) // the numbers matter more
	}
	return explained(m, label.NoShrink(), r.comment)
}

// fieldMenu puts the menu for a right click around a row, if its value can be taken away.
func (m *workbench) fieldMenu(r row, element fluidui.Element) fluidui.Element {
	if !r.clears {
		return element
	}
	of := thing{kind: aField, field: m.field(r.key)}
	return m.commandMenu(r.key+"/menu", element.Width(fluidui.Percent(100)), func(float64, float64) thing { return of }).
		Width(fluidui.Percent(100)).Grow(0).NoShrink().WithTabStop(func() bool { return false })
}

// lineOf puts the parts of a row next to each other. What is in a block is indented.
func lineOf(r row, parts ...fluidui.Element) fluidui.Element {
	left := 2. * space
	if r.inside {
		left += insideBlock
	}
	return fluidui.FlexRow(parts...).Gap(space).Padding(0, 2*space, 0, left).Align(fluidui.AlignCenter).
		Height(fluidui.Px(rowHeight)).NoShrink()
}

// headerElement is the header of a part: see clickHeader, and foldButton. more goes to the right of
// its name.
func headerElement(m *workbench, r row, more ...fluidui.Element) fluidui.Element {
	button := describedAs(wideButton(r.key, r.label, func() { m.clickHeader(r) }), r.comment).
		WithTooltip(r.comment).WithTooltipOptions(commentTips).
		WithTabStop(func() bool { return false }) // Tab goes from value to value
	parts := append([]fluidui.Element{
		button,
		foldButton(m, r),
		fluidui.Text(r.label).Weight(600).Truncate().Grow(1),
	}, more...)
	return fluidui.FlexRow(parts...).Gap(space).Padding(0, space, 0, 0).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink().
		Background(paint(fluidui.ColorSecondary))
}

// foldButton is the arrow of a header. It only folds or unfolds, and never chooses the component or
// the section, so its ID is not one of those below the header.
func foldButton(m *workbench, r row) fluidui.Element {
	icon, name := lucide.ChevronDown, "Fold "
	if r.folded {
		icon, name = lucide.ChevronRight, "Unfold "
	}
	button := iconButton("fold/"+r.key, icon, name+r.label, func() { m.toggle(r.foldName()) }).Size(space+markSize, rowHeight).NoShrink().
		WithTooltip("").WithTabStop(func() bool { return false })
	// Without the box of other buttons, which would cover a part of the header.
	button.Widget.PaintControl = func(r *fluidui.Renderer, w *fluidui.Widget, s fluidui.ControlState) bool {
		ink := r.Theme.Foreground
		if s.Hovered {
			ink = r.Theme.AccentForeground
		}
		b := w.Bounds
		// It fails only for an icon that does not exist.
		_ = r.DrawIcon(fluidui.Rect{X: b.X + space, Y: b.Y + (b.H-markSize)/2, W: markSize, H: markSize}, icon, fluidui.IconOptions{Color: ink})
		return true
	}
	return button
}

// valuePart is the part of a row that shows a value that cannot be changed.
const valuePart elementID = "/value"

func inputID(r row, i int) elementID { return r.key + "/" + elementID(strconv.Itoa(i)) }

// axes are the names of the numbers in a vector.
var axes = []string{"X", "Y", "Z"}

// textField edits input i of a field. An edit counts when the user presses
// Enter or leaves the field; workbench.keyPressed handles the other keys.
func textField(m *workbench, r row, f *field, i int) fluidui.Element {
	in, name := f.inputs[i], r.label
	if r.kind.numbers() > 0 {
		name += " " + axes[i]
	}
	element := describedAs(fluidui.Input().ID(string(inputID(r, i))).AccessibleName(name), r.comment).BindValue(in.text).Grow(1).Basis(fluidui.Px(0))
	if r.kind.numbers() > 0 {
		element = element.Padding(0, space/2).MinWidth(fluidui.Px(leastNumber))
	}
	if f.isNumber() {
		f.letDrag(element.Widget, i)
	}
	element = looks(element, in.hint, fluidui.Target[string]{
		Name: "hint", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, hint string) error { w.Placeholder = hint; return nil },
	})
	return bind(element, in.text, fluidui.Target[string]{
		Name:  "commit",
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil }, // BindValue shows it
		Read: func(ui *fluidui.UI, w *fluidui.Widget, event fluidui.Event) (string, bool) {
			switch event.Type {
			case fluidui.Focus:
				m.enterField(f, i)
				if f.isNumber() {
					f.pointed(ui, w, i)
				}
				if m.tabbed {
					selectAll(ui, elementID(event.ID))
				}
			case fluidui.Change:
				m.goOn()
			case fluidui.Commit:
				ui.Blur() // so that the field shows what became of the edit
			case fluidui.Blur:
				f.commitText(i)
				m.leaveField()
				if f.isNumber() {
					w.CursorOverride = &sideways
				}
			}
			return "", false
		},
	})
}
