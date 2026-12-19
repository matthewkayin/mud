package world

import (
	"strings"
)

// Set on the mob. Mobs start in STANCE_NONE
type Stance int
const (
	STANCE_NONE Stance = iota
	STANCE_BERZERK
	STANCE_GUARD
	STANCE_DUEL
	STANCE_COUNT
)

// Also the name saved in KnownStances
func StanceToString(stance Stance) string {
	switch stance {
		case STANCE_NONE:
			return "none"
		case STANCE_BERZERK:
			return "Berzerker"
		case STANCE_GUARD:
			return "Guard"
		case STANCE_DUEL:
			return "Dueling"
		default:
			return ""
	}
}

func StanceFromString(stanceName string) (Stance, bool) {
	for stance := range STANCE_COUNT {
		if strings.EqualFold(StanceToString(stance), stanceName) {
			return stance, true
		}
	}

	return STANCE_NONE, false
}

// Stat changes while in this stance. Unset stats stay 0
func (stance Stance) GetStats() StatBlock {
	stats := StatBlock{}

	switch stance {
		case STANCE_NONE:
		case STANCE_BERZERK:
			stats.Values[STAT_ACCURACY] = 2
		case STANCE_GUARD:
			stats.Values[STAT_DEFLECTION] = 2
		case STANCE_DUEL:
			stats.Values[STAT_ACCURACY] = 4
			stats.Values[STAT_EVASION] = 2
	}

	return stats
}

func (character *Character) HasStance(stance Stance) bool {
	for _, knownStance := range character.KnownStances {
		if knownStance == stance {
			return true
		}
	}

	return false
}

// Returns false if the stance was already known.
func (character *Character) LearnStance(stance Stance) bool {
	if character.HasStance(stance) {
		return false
	}

	character.KnownStances = append(character.KnownStances, stance)
	return true
}

func (mob *Mob) ChangeStance(stance Stance) {
	mob.Stance = stance
	mob.calculateStats()
}

const STANCE_BERZERK_STRENGTH_BONUS int32 = 2

// Strength for attack damage. Berzerker attacks as if stronger
func (character *Character) attackStrength() int32 {
	strength := character.Attribute(ATTR_STR)
	if character.Stance == STANCE_BERZERK {
		strength += STANCE_BERZERK_STRENGTH_BONUS
	}

	return strength
}
