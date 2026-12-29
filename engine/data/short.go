package data

import (
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Short returns the value of a field without what goes without saying, so that files stay
// short: the parts of a struct that are as they start, and those of a struct in a list that
// are empty. A struct of which nothing is left becomes no value at all.
func Short(v, start api.Value) api.Value {
	if v.Kind == api.KindStruct && value.KindOf(v) == "" {
		if v.Fields = shortFields(v.Fields, start.Fields); len(v.Fields) == 0 {
			return api.Value{}
		}
		return v
	}
	return shortItems(v)
}

func shortFields(fields, start []api.Field) (short []api.Field) {
	for _, f := range fields {
		begins := api.Value{}
		if at := slices.IndexFunc(start, func(s api.Field) bool { return s.Name == f.Name }); at >= 0 {
			begins = start[at].Value
		}
		if isEmpty(begins) && isEmpty(f.Value) || reflect.DeepEqual(begins, f.Value) {
			continue
		}
		if f.Value = Short(f.Value, begins); f.Value.Kind != 0 {
			short = append(short, f)
		}
	}
	return short
}

// shortItems does it in a list. A block says all, because it can start with something else.
func shortItems(v api.Value) api.Value {
	if v.Kind != api.KindList {
		return v
	}
	v.List = slices.Clone(v.List)
	for i, item := range v.List {
		if item.Kind == api.KindStruct && value.KindOf(item) == "" {
			item.Fields = shortFields(item.Fields, nil)
			v.List[i] = item
		} else {
			v.List[i] = shortItems(item)
		}
	}
	return v
}

func isEmpty(v api.Value) bool {
	return !v.Bool && v.Int == 0 && v.Float == 0 && v.String == "" && len(v.List) == 0 && len(v.Fields) == 0
}
