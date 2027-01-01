package scripts

import (
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterWorkbench("Tower", func(w *script.Workbench[TowerKind]) {
		w.Panel("Parts", towerParts)
		w.Panel("Stats", towerStats)
	})
}

// towerParts is a panel with what a tower is made of.
func towerParts(t *script.Tool, k *TowerKind) {
	t.Field(&k.Does)
	t.Field(&k.Template)
	t.Field(&k.Look)
	if k.Does == shoots {
		t.Field(&k.Shot)
		t.Field(&k.Projectile)
		t.Field(&k.Flight)
	}
	if k.Does == bursts || k.Does == shoots && k.Splash > 0 {
		t.Field(&k.Effect)
	}

	tower := t.Entry[TowerKind]()
	var template script.TemplateRef // a new card is made of the same as the others
	for _, key := range script.AllData[CardKind]() {
		card := cardOf(key)
		if card.Tower == tower {
			t.Text("Card: " + card.Name)
			return
		}
		template = card.Template
	}
	if t.Button("Make a card") {
		t.SetData(freeCard(tower.String()), CardKind{Name: titled(tower.String()), Look: k.Look, Template: template, Cost: 1, Tower: tower, Copies: 1})
	}
}

// freeCard returns a key like another one that no card has.
func freeCard(like string) script.EntryKey {
	taken := map[string]bool{}
	for _, card := range script.AllData[CardKind]() {
		taken[card.String()] = true
	}
	key := like
	for n := 2; taken[key]; n++ {
		key = fmt.Sprintf("%s-%d", like, n)
	}
	return script.NewEntryKey(key)
}

// titled turns a key like fire-ball into a name like Fire ball.
func titled(key string) string {
	if key == "" {
		return ""
	}
	return strings.ToUpper(key[:1]) + strings.ReplaceAll(key[1:], "-", " ")
}

// towerStats is a panel with how strong a tower is, and what that means for the enemies.
func towerStats(t *script.Tool, k *TowerKind) {
	if k.Does == blocks {
		return
	}
	t.Field(rehearsed(t))
	if k.Does == shoots {
		t.Field(&k.Range)
		t.Field(&k.Pause)
	}
	t.Field(&k.Damage)
	t.Field(&k.Splash)
	t.Field(&k.Slow)
	if k.Damage <= 0 {
		return
	}
	unit := "bursts"
	if k.Does == shoots {
		unit = "shots"
		if k.Pause > 0 {
			t.Text(fmt.Sprintf("%.1f damage in a second", float64(k.Damage)/k.Pause))
		}
	}
	for _, key := range script.AllData[EnemyKind]() {
		enemy := enemyOf(key)
		needed := (enemy.Health + k.Damage - 1) / k.Damage
		if needed == 1 {
			t.Text(fmt.Sprintf("%s: 1 %s", enemy.Name, strings.TrimSuffix(unit, "s")))
		} else {
			t.Text(fmt.Sprintf("%s: %d %s", enemy.Name, needed, unit))
		}
	}
}

// rehearsed is the enemy that towers are tried on.
func rehearsed(in script.Remembering) *script.Ref[EnemyKind] {
	var first script.Ref[EnemyKind]
	if all := script.AllData[EnemyKind](); len(all) > 0 {
		first = all[0]
	}
	enemy := script.Remember(in, "Enemy", first)
	if _, ok := enemy.Get(); !ok {
		*enemy = first
	}
	return enemy
}
