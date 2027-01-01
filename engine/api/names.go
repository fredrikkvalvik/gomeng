package api

import "errors"

// EntityID says which entity is meant, for the engine, the editor, files and messages. It never
// changes. Scripts and fields have an EntityRef, which no text fits in.
type EntityID string

// NoEntity is the ID that says that no entity is meant.
const NoEntity EntityID = ""

// NewEntityID returns the ID in a text from elsewhere.
func NewEntityID(text string) (EntityID, error) {
	if text == "" {
		return NoEntity, errors.New("an entity needs an ID")
	}
	return EntityID(text), nil
}

// MustEntityID is NewEntityID for a text that is an ID for sure.
func MustEntityID(text string) EntityID {
	id, err := NewEntityID(text)
	if err != nil {
		panic(err)
	}
	return id
}

// IsSet says if it is the ID of any entity.
func (id EntityID) IsSet() bool { return id != NoEntity }

// Ref returns what a script has to point to the entity.
func (id EntityID) Ref() EntityRef { return RefTo[EntityRef](string(id)) }

// ID returns the ID of the entity that a script or a field points to.
func (r EntityRef) ID() EntityID { return EntityID(r.name) }
