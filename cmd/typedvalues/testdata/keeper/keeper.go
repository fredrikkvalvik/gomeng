// Package keeper breaks the rules in every way.
package keeper

import (
	"context"
	"errors"
	"flag"
	"io/fs"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"game/zoo"
)

// Constants are with the code that knows them.
const (
	otter zoo.Animal = "otter"
	seal             = zoo.Animal("seal")
)

type visit struct {
	animal zoo.Animal
	sign   zoo.Sign
	notes  string // want `plain string: give this kind of value a type of its own`
	fed    int
}

type (
	names  []string
	lists  struct{ all []string }           // want `plain string`
	tables struct{ all map[string]*string } // want `plain string` `plain string`
	calls  struct{ all func(string) error } // want `plain string`
	own    interface{ Name() string }       // want `plain string`
	alias  = string
	hidden struct{ name alias } // want `plain string`
)

func feed(animal zoo.Animal) zoo.Animal {
	if animal == "tiger" { // want `text used as zoo.Animal: use a constant or a constructor of that type`
		return "zebra" // want `text used as zoo.Animal`
	}
	if animal == "" { // want `empty text used as zoo.Animal: use its method IsSet, or a variable without a value`
		return zoo.Tiger
	}
	switch animal {
	case zoo.Tiger, "lion": // want `text used as zoo.Animal`
	}
	animal = "lion"     // want `text used as zoo.Animal`
	return animal + "s" // want `text used as zoo.Animal`
}

func uses(text zoo.Sign) {
	const lion = "lion"
	feed("lion")                // want `text used as zoo.Animal`
	feed(lion)                  // want `lion has no type, but is used as zoo.Animal: give the constant that type`
	feed(zoo.Bear)              // want `Bear has no type, but is used as zoo.Animal`
	feed(zoo.Animal("lion"))    // want `conversion to zoo.Animal: use a constant or a constructor of that type`
	feed(zoo.Animal(text))      // want `conversion to zoo.Animal`
	feed(zoo.Tiger)             // a constant of the type
	feed(zoo.MustAnimal("cat")) // a constructor
	_ = visit{animal: "lion"}   // want `text used as zoo.Animal`
	_ = map[zoo.Animal]zoo.Cage{
		"lion": "left", // want `text used as zoo.Animal` `text used as zoo.Cage`
	}
	_ = []zoo.Animal{"lion"} // want `text used as zoo.Animal`

	// Text for people, and functions of other modules.
	_ = visit{sign: "Do not feed"}
	_, _ = zoo.Sign("Do not"+text), zoo.Speech("Roar")
	_ = errors.New(strings.ToUpper("closed"))
	var local []string
	_ = local
}

// Text in quotes can be added to a zoo.Path, but is none alone.
func walk(path zoo.Path) zoo.Path {
	const last = "/end"
	if path == "/gate" { // want `text used as zoo.Path`
		return "/gate" + "/end" // want `text used as zoo.Path`
	}
	walk(path + last) // want `last has no type, but is used as zoo.Path`
	return "/north" + path + "/pond" + "/end"
}

func swapped(from, to string) (string, error) { // want `plain string` `plain string`
	return from, errors.New(to)
}

func inside() {
	_ = func(names ...string) {} // want `plain string`
}

type problem struct{}

func (problem) Error() string { return "closed" }

// shelf is a fs.ReadFileFS, so that package decides what these two get.
type shelf struct{}

func (shelf) Open(name string) (fs.File, error) { return nil, errors.New(name) }

func (shelf) ReadFile(name string) ([]byte, error) { return nil, errors.New(name) }

func (shelf) Dust(name string) {} // want `plain string`

// Other modules decide the shape of what they get.
func given(client *http.Client) {
	_ = strings.Map(func(r rune) rune { return r }, "roar")
	_ = slices.IndexFunc([]string{"roar"}, func(s string) bool { return feed("lion").IsSet() }) // want `text used as zoo.Animal`
	_ = http.Transport{GetProxyConnectHeader: func(_ context.Context, _ *url.URL, target string) (http.Header, error) { return nil, nil }}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return nil }
	flag.Usage = func() { _ = func(name string) {} } // want `plain string`
	each(func(name string) {})                       // want `plain string`
}

func each(func(name string)) {} // want `plain string`
