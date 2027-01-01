// Package zoo has the types that package keeper uses.
package zoo

import "errors"

// Animal is one of the constants, or what NewAnimal returns.
type Animal string

const (
	Tiger Animal = "tiger"
	Zebra        = Animal("zebra")
)

const Bear = "bear"

// Sign is what people read.
//
//gomeng:text
type Sign string // want Sign:"text"

type (
	// Speech is too.
	//
	//gomeng:text
	Speech string // want Speech:"text"
	Cage   string
	// Path is put together.
	//
	//gomeng:parts
	Path string // want Path:"parts"
)

// Pen has an animal, by a pointer.
type Pen struct{ Animal Animal }

func NewAnimal(name string) (Animal, error) {
	if name == "" {
		return "", errors.New("it has no name")
	}
	if name == "cat" {
		return "tiger", nil
	}
	return Animal(name), nil
}

func MustAnimal(name string) Animal {
	a, err := NewAnimal(name)
	if err != nil {
		panic(err)
	}
	return a
}

func NewPen(name string) *Pen { return &Pen{Animal(name)} }

func NewCage(name string) Cage {
	_ = Animal("lion") // want `text used as Animal: use a constant or a constructor of that type`
	return Cage(name)
}

func NewZoo(name string) Animal { // want `plain string: give this kind of value a type of its own`
	return Animal(name)
}

func (a Animal) IsSet() bool { return len(a) > 0 }

func (a Animal) String() string { return string(a) }

func (a Animal) NewAnimal(name string) Animal { return a } // want `plain string`
