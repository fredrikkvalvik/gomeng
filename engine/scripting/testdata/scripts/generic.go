package scripts

import (
	"cmp"
	"fmt"
	"iter"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Generic uses type parameters in the ways that games are likely to.
type Generic struct{ Deck pile[item] }

type pile[T any] struct{ Items []T }

func (p *pile[T]) push(items ...T) { p.Items = append(p.Items, items...) }

func (p *pile[T]) pop() (top T) {
	top = p.Items[len(p.Items)-1]
	p.Items = p.Items[:len(p.Items)-1]
	return top
}

func (p *pile[T]) all() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range p.Items {
			if !yield(v) {
				return
			}
		}
	}
}

type pair[K comparable, V any] struct {
	Key   K
	Value V
}

type tree[T cmp.Ordered] struct {
	left, right *tree[T]
	value       T
}

func (t *tree[T]) insert(v T) *tree[T] {
	switch {
	case t == nil:
		return &tree[T]{value: v}
	case v < t.value:
		t.left = t.left.insert(v)
	default:
		t.right = t.right.insert(v)
	}
	return t
}

func (t *tree[T]) walk(f func(T)) {
	if t != nil {
		t.left.walk(f)
		f(t.value)
		t.right.walk(f)
	}
}

type meters float64

func sum[N ~int | ~float64](ns ...N) (total N) {
	for _, n := range ns {
		total += n
	}
	return total
}

func least[T any, K cmp.Ordered](items []T, key func(T) K) (best T) {
	for i, v := range items {
		if i == 0 || key(v) < key(best) {
			best = v
		}
	}
	return best
}

func (g *Generic) ScriptName() string { return "Generic" }

func (g *Generic) Update(ctx script.Context, dt float64) {
	g.Deck.push(item{"fire", 3}, item{"ice", 1}, item{"rock", 2})
	ctx.Log("popped " + g.Deck.pop().Name)
	ctx.Log(fmt.Sprint("sum ", sum(1, 2, 3), " ", sum(meters(2.5), 3)))
	var names []string
	for v := range g.Deck.all() {
		names = append(names, v.Name)
	}
	ctx.Log("names " + strings.Join(names, ","))
	ctx.Log("cheapest " + least(g.Deck.Items, func(v item) int { return v.Cost }).Name)

	var words *tree[string]
	for _, w := range []string{"m", "z", "a"} {
		words = words.insert(w)
	}
	line := "tree"
	words.walk(func(w string) { line += " " + w })
	ctx.Log(line)

	data, err := script.Encode(pair[string, int]{"gold", 7})
	if err != nil {
		panic(err)
	}
	var back pair[string, int]
	if err := script.Decode(data, &back); err != nil {
		panic(err)
	}
	ctx.Log(fmt.Sprint("state ", back.Key, " ", back.Value))
	var v any = back
	_, same := v.(pair[string, int])
	_, other := v.(pair[string, float64])
	ctx.Log(fmt.Sprint("types ", same, other))
}
