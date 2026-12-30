package scripts

import (
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

// waves says how large each wave is, as the sum of what its enemies are worth.
var waves = []int{16, 48, 88, 138, 196, 180}

// comers picks the enemies of a wave, counted from 1. The last one has the boss
// in its middle.
func comers(luck *random.Source, wave int, boss script.Ref[EnemyKind]) []script.Ref[EnemyKind] {
	var coming []script.Ref[EnemyKind]
	for left := waves[wave-1]; ; {
		var fitting []script.Ref[EnemyKind]
		for _, key := range script.AllData[EnemyKind]() {
			if kind := enemyOf(key); kind.Price > 0 && kind.Price <= left && kind.From <= wave {
				fitting = append(fitting, key)
			}
		}
		if len(fitting) == 0 {
			break
		}
		chosen := luck.Pick(fitting)
		coming = append(coming, chosen)
		left -= enemyOf(chosen).Price
	}
	if wave < len(waves) {
		return coming
	}
	middle := len(coming) / 2
	return append(append(append([]script.Ref[EnemyKind]{}, coming[:middle]...), boss), coming[middle:]...)
}

// counted says how many enemies there are of each kind, like "5 goblins, 1 ogre".
func counted(coming []script.Ref[EnemyKind]) string {
	var parts []string
	for _, key := range script.AllData[EnemyKind]() {
		kind, count := enemyOf(key), 0
		for _, k := range coming {
			if k == key {
				count++
			}
		}
		if count == 1 {
			parts = append(parts, "1 "+kind.Name)
		} else if count > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", count, kind.Plural))
		}
	}
	return strings.Join(parts, ", ")
}
