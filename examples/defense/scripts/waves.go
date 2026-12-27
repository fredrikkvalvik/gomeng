package scripts

import (
	"fmt"
	"strings"
)

// waves says how large each wave is, as the sum of what its enemies are worth.
var waves = []int{16, 48, 88, 138, 196, 180}

// comers picks the enemies of a wave, counted from 1. The last one has the boss
// in its middle.
func comers(d *dice, wave int) []string {
	var coming []string
	for left := waves[wave-1]; ; {
		var fitting []EnemyKind
		for _, kind := range enemyKinds {
			if kind.Price > 0 && kind.Price <= left && kind.From <= wave {
				fitting = append(fitting, kind)
			}
		}
		if len(fitting) == 0 {
			break
		}
		chosen := fitting[d.roll(len(fitting))]
		coming = append(coming, chosen.Name)
		left -= chosen.Price
	}
	if wave < len(waves) {
		return coming
	}
	middle := len(coming) / 2
	return append(append(append([]string{}, coming[:middle]...), boss), coming[middle:]...)
}

// counted says how many enemies there are of each kind, like "5 goblins, 1 ogre".
func counted(coming []string) string {
	var parts []string
	for _, kind := range enemyKinds {
		count := 0
		for _, name := range coming {
			if name == kind.Name {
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
