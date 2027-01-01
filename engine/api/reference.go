package api

import (
	"fmt"
	"strings"
)

// Reference points from a field to something that is made in the editor or in a file. All
// references are types of their own that no text fits in, so code can pass them on and
// compare them, but not say which thing they point to. That is up to the data and scenes.
//
// The types that the engine knows are here and not in package script: in dev builds, a type
// that is interpreted would never be equal to one that comes from the engine.
type Reference interface {
	// RefersTo says what the reference can point to.
	RefersTo() RefKind
	// String returns what it points to, as files have it. It is empty for nothing.
	String() string
}

// RefKind is a kind of things that a Reference can point to. A field that is no reference
// has the zero value.
type RefKind struct {
	What  RefType
	Table TableName // of a RefData
}

// Entry returns the entry that a reference of this kind points to by its text. It is for a
// RefData.
func (k RefKind) Entry(name RefName) DataID { return DataID{k.Table, EntryKey(name)} }

// RefName is what a field has for the thing that it points to: a key, the name of a scene or
// template, the ID of an entity, or the path of a file. Only the RefKind says which of them.
type RefName string

// NoRefName is that of a field that points to nothing.
const NoRefName RefName = ""

// NewRefName returns the name in a text. Any text can be one: only what has the thing knows if
// it is there.
func NewRefName(text string) RefName { return RefName(text) }

// IsSet says if it is the name of anything.
func (n RefName) IsSet() bool { return n != NoRefName }

// RefType is what a Reference can point to: a type of file, or something in one.
type RefType string

// The types of things that a Reference can point to.
const (
	NoRef        RefType = "" // for what nothing can point to
	RefImage     RefType = "image"
	RefModel     RefType = "model"
	RefSound     RefType = "sound"
	RefFont      RefType = "font"
	RefTemplate  RefType = "template"
	RefScene     RefType = "scene"
	RefData      RefType = "data"
	RefEntity    RefType = "entity"
	RefAnimation RefType = "animation"
	// RefModelAnimation is one that the file of a model has.
	RefModelAnimation RefType = "model animation"
)

// IsFile says if references of this kind point to a file.
func (k RefKind) IsFile() bool {
	switch k.What {
	case NoRef, RefData, RefEntity, RefAnimation, RefModelAnimation:
		return false
	default:
		return true
	}
}

// Owner returns what has the thing with a name inside it, such as the sheet of an animation. It
// is false for what is on its own.
func (k RefKind) Owner(name RefName) (kind RefKind, owner RefName, ok bool) {
	kind, between := k.inside()
	if between == "" {
		return RefKind{}, NoRefName, false
	}
	of, _, _ := strings.Cut(string(name), between)
	return kind, RefName(of), true
}

// In returns the name that a thing has when its owner has another one.
func (k RefKind) In(owner, name RefName) RefName {
	_, between := k.inside()
	return RefName(string(owner) + between + k.own(name))
}

// own returns what a thing is called in its owner.
func (k RefKind) own(name RefName) string {
	_, between := k.inside()
	_, own, _ := strings.Cut(string(name), between)
	return own
}

// inside returns the kind of the owners of things of a kind, and what is between the name of
// an owner and that of a thing in it. The names of owners cannot have that in them: a key has
// no slash, and a path has no colon on Windows. It is empty for what is on its own.
func (k RefKind) inside() (owner RefKind, between string) {
	switch k.What {
	case RefAnimation:
		return SheetRef{}.RefersTo(), "/"
	case RefModelAnimation:
		return ModelRef{}.RefersTo(), ":"
	default:
		return RefKind{}, ""
	}
}

// Value is what a reference of this kind has in files, for what it points to. It is empty for
// nothing. An entity has a Kind of its own: whoever copies entities has to find what points
// to them, and that without knowing the types of a game.
func (k RefKind) Value(name RefName) Value {
	if k.What == RefEntity {
		return Value{Kind: KindEntity, String: string(name)}
	}
	return Value{Kind: KindString, String: string(name)}
}

// Title is what a person calls one of the things: a word that fits after "there is no".
func (k RefKind) Title() string {
	if k.What == RefData {
		return "entry of " + string(k.Table)
	}
	return string(k.What)
}

type (
	// ImageRef points to a PNG file in the game's directory, by its path.
	ImageRef struct{ Named }
	// SoundRef points to a WAV or OGG file in the game's directory, by its path.
	SoundRef struct{ Named }
	// ModelRef points to a .glb or .gltf file in the game's directory, by its path.
	ModelRef struct{ Named }
	// FontRef points to a TTF or OTF file in the game's directory, by its path, or is the
	// PixelFont.
	FontRef struct{ Named }
	// TemplateRef points to a template, by the name of its file.
	TemplateRef struct{ Named }
	// SceneRef points to a scene, by the name of its file.
	SceneRef struct{ Named }
	// SheetRef points to a Sheet, by the key of its entry.
	SheetRef struct{ Named }
	// ActionRef points to an Action, by the key of its entry.
	ActionRef struct{ Named }
	// TileGroupRef points to a TileGroup, by the key of its entry.
	TileGroupRef struct{ Named }
	// AnimationRef points to an Animation of a Sheet, by the key of that, a slash and the name
	// of the animation.
	AnimationRef struct{ Named }
	// ModelAnimationRef points to an animation that the file of a model has, by the path of
	// that, a colon and the name of the animation.
	ModelAnimationRef struct{ Named }
	// EntityRef points to an entity, by its ID, which never changes. In the editor, that is
	// one in the same scene or template.
	EntityRef struct{ Named }
)

// RefersTo makes it a Reference.
func (ImageRef) RefersTo() RefKind     { return RefKind{What: RefImage} }
func (SoundRef) RefersTo() RefKind     { return RefKind{What: RefSound} }
func (ModelRef) RefersTo() RefKind     { return RefKind{What: RefModel} }
func (FontRef) RefersTo() RefKind      { return RefKind{What: RefFont} }
func (TemplateRef) RefersTo() RefKind  { return RefKind{What: RefTemplate} }
func (SceneRef) RefersTo() RefKind     { return RefKind{What: RefScene} }
func (SheetRef) RefersTo() RefKind     { return SheetTable.Kind() }
func (ActionRef) RefersTo() RefKind    { return ActionTable.Kind() }
func (TileGroupRef) RefersTo() RefKind { return TileGroupTable.Kind() }
func (AnimationRef) RefersTo() RefKind { return RefKind{What: RefAnimation} }
func (EntityRef) RefersTo() RefKind    { return RefKind{What: RefEntity} }

// RefersTo makes it a Reference.
func (ModelAnimationRef) RefersTo() RefKind { return RefKind{What: RefModelAnimation} }

// AnimationOf returns the reference to an animation of a sheet. It is like RefTo.
func AnimationOf(sheet SheetRef, name string) AnimationRef {
	return RefTo[AnimationRef](sheet.String() + "/" + name)
}

// ModelAnimationOf returns the reference to an animation of a model. It is like RefTo.
func ModelAnimationOf(model ModelRef, name string) ModelAnimationRef {
	return RefTo[ModelAnimationRef](model.String() + ":" + name)
}

// Sheet returns the sheet that the animation is in.
func (r AnimationRef) Sheet() SheetRef {
	_, sheet, _ := r.RefersTo().Owner(r.name)
	return RefTo[SheetRef](string(sheet))
}

// own returns the name of the animation in its sheet.
func (r AnimationRef) own() string { return r.RefersTo().own(r.name) }

// Model returns the model that has the animation.
func (r ModelAnimationRef) Model() ModelRef {
	_, model, _ := r.RefersTo().Owner(r.name)
	return RefTo[ModelRef](string(model))
}

// Name returns what the animation is called in the file of its model.
func (r ModelAnimationRef) Name() string { return r.RefersTo().own(r.name) }

// Value is like that of all references, but with a Kind of its own, see RefKind.Value.
func (r EntityRef) Value() Value { return r.RefersTo().Value(r.name) }

// SetValue is the reverse of Value. It does not take a text, which would be a name from when
// the field was something else.
func (r *EntityRef) SetValue(v Value) error {
	if v.Kind != KindEntity {
		return fmt.Errorf("a reference to an entity needs an entity")
	}
	r.name = RefName(v.String)
	return nil
}

// PixelFont comes with the engine, for pixel art. Its letters are 8 or 10 pixels high.
var PixelFont = RefTo[FontRef]("pixel")

// Named is what all references that files have by a name are made of. It is exported because
// an interpreted script could not call its methods otherwise, but nobody else can fill it in.
type Named struct{ name RefName }

// String returns what the reference points to, as files have it.
func (r Named) String() string { return string(r.name) }

// IsSet says if the reference points to anything.
func (r Named) IsSet() bool { return r.name.IsSet() }

// Value is what files have for the reference.
func (r Named) Value() Value { return Value{Kind: KindString, String: string(r.name)} }

// SetValue is the reverse of Value. It is for the engine, which fills in fields.
func (r *Named) SetValue(v Value) error {
	if v.Kind != KindString {
		return fmt.Errorf("a reference needs a name")
	}
	r.name = RefName(v.String)
	return nil
}

// GobEncode lets a script keep the reference in its state.
func (r Named) GobEncode() ([]byte, error) { return []byte(r.name), nil }

// GobDecode is the reverse of GobEncode.
func (r *Named) GobDecode(data []byte) error { r.name = RefName(data); return nil }

// RefTo returns a reference to something with a name. It is for the engine and its tests:
// package script does not have it.
func RefTo[T Reference](name string) T {
	var r T
	any(&r).(interface{ setName(string) }).setName(name)
	return r
}

func (r *Named) setName(name string) { r.name = RefName(name) }
