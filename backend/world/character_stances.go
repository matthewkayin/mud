package world

import (
	"log"
	"slices"
	"strings"
)

// Set on the mob. Mobs start in STANCE_NONE
type Stance int
const (
	STANCE_NONE Stance = iota
	STANCE_BERZERK
	STANCE_GUARD
	STANCE_COUNT
)

// Also the name saved in KnownStances
func StanceToString(stance Stance) string {
	switch stance {
		case STANCE_NONE:
			return "none"
		case STANCE_BERZERK:
			return "Berzerker Stance"
		case STANCE_GUARD:
			return "Guard Stance"
		default:
			log.Printf("warn: stance %d not handled in StanceToString()", stance)
			return ""
	}
}

// Ignores case
func StanceFromString(stanceName string) (Stance, bool) {
	for stance := range STANCE_COUNT {
		if strings.EqualFold(StanceToString(stance), stanceName) {
			return stance, true
		}
	}

	return STANCE_NONE, false
}

func (character *Character) HasStance(stance Stance) bool {
	return slices.Index(character.KnownStances, stance) != -1
}

// Returns false if the stance was already known. STANCE_NONE can't be learned
func (character *Character) LearnStance(stance Stance) bool {
	if stance == STANCE_NONE || character.HasStance(stance) {
		return false
	}

	character.KnownStances = append(character.KnownStances, stance)
	return true
}
