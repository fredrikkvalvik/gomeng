package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

func (c scriptContext) Store(name string, v any) {
	plain, err := value.Of(v)
	if err != nil {
		panic(fmt.Sprintf("Store: %T cannot be stored: %v", v, err))
	}
	c.StoreValue(name, plain)
}

func (c scriptContext) Recall(name string, into any) bool {
	v, ok := c.StoredValue(name)
	if !ok {
		return false
	}
	if v.Kind == api.KindStruct && reflect.TypeOf(into).Elem().Kind() == reflect.Struct {
		for _, f := range v.Fields {
			_ = value.SetField(into, f.Name, f.Value) // it is from an older version of the game
		}
		return true
	}
	return value.Into(v, into) == nil
}
