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
			return "Duelist"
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
