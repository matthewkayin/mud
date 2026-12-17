package world

import (
	"fmt"
	"log"
	"strings"
)

// Stats are the derived values that game rules use.
// Characters calculate theirs from their attributes and gear, NPCs read theirs from their data.
type Stat int
const (
	STAT_MAX_HEALTH Stat = iota
	STAT_MAX_MANA
	STAT_INITIATIVE
	STAT_ACCURACY
	STAT_EVASION
	STAT_CRIT_CHANCE
	STAT_STEALTH
	STAT_DEFLECTION
	STAT_DEFLECTION_AMOUNT
	STAT_RESISTANCE
	STAT_DAMAGE
	STAT_MAGIC_POWER
	STAT_MAGIC_RESISTANCE
	STAT_FOCUS
	STAT_COUNT
)

const STATS_PER_LINE = 6

type StatBlock struct {
	Values [STAT_COUNT]int32
}

func (stat Stat) String() string {
	switch stat {
		case STAT_MAX_HEALTH:
			return "Max Health"
		case STAT_MAX_MANA:
			return "Max Mana"
		case STAT_INITIATIVE:
			return "Initiative"
		case STAT_ACCURACY:
			return "Accuracy"
		case STAT_EVASION:
			return "Evasion"
		case STAT_CRIT_CHANCE:
			return "Crit Chance"
		case STAT_STEALTH:
			return "Stealth"
		case STAT_DEFLECTION:
			return "Deflection"
		case STAT_DEFLECTION_AMOUNT:
			return "Deflection Amount"
		case STAT_RESISTANCE:
			return "Resistance"
		case STAT_DAMAGE:
			return "Damage"
		case STAT_MAGIC_POWER:
			return "Magic Power"
		case STAT_MAGIC_RESISTANCE:
			return "Magic Resistance"
		case STAT_FOCUS:
			return "Focus"
		default:
			log.Printf("warn: stat %d not handled in String()", stat)
			return ""
	}
}

// Whether the stat's value is a percent, so it is shown to players with a "%" after the number
func (stat Stat) IsPercentage() bool {
	switch stat {
		case STAT_CRIT_CHANCE,
		  STAT_DEFLECTION_AMOUNT:
			return true
		default:
			return false
	}
}

func (stats *StatBlock) Add(other StatBlock) StatBlock {
	result := *stats
	for index := range STAT_COUNT {
		result.Values[index] += other.Values[index]
	}

	return result
}

// Returns one "+X Stat" or "-X Stat" entry for each non-zero stat, in stat order. Percentage stats have a "%" after X.
func (stats *StatBlock) ToBonusStrings() []string {
	entries := []string{}
	for index := range STAT_COUNT {
		value := stats.Values[index]
		if value == 0 {
			continue
		}

		percentSign := ""
		if index.IsPercentage() {
			percentSign = "%"
		}

		sign := ""
		if value > 0 {
			sign = "+"
		}
		entries = append(entries, fmt.Sprintf("%s%d%s %s", sign, value, percentSign, index.String()))
	}

	return entries
}

// Returns the stats as display lines of at most STATS_PER_LINE stats each, so callers can indent them.
// Each column is padded to its widest entry so the " | " separators line up between lines.
// When isBonus is true, the entries are ToBonusStrings.
// Otherwise every stat is written as "Stat X". Percentage stats have a "%" after X.
func (stats *StatBlock) ToStringArray(isBonus bool) []string {
	var entries []string
	if isBonus {
		entries = stats.ToBonusStrings()
	} else {
		entries = []string{}
		for index := range STAT_COUNT {
			percentSign := ""
			if index.IsPercentage() {
				percentSign = "%"
			}
			entries = append(entries, fmt.Sprintf("%s %d%s", index.String(), stats.Values[index], percentSign))
		}
	}

	columnWidths := [STATS_PER_LINE]int{}
	for entryIndex, entry := range entries {
		column := entryIndex % STATS_PER_LINE
		columnWidths[column] = max(columnWidths[column], len(entry))
	}

	lines := []string{}
	var builder strings.Builder
	for entryIndex, entry := range entries {
		column := entryIndex % STATS_PER_LINE
		isLastInLine := column == STATS_PER_LINE - 1 || entryIndex == len(entries) - 1
		if isLastInLine {
			builder.WriteString(entry)
			lines = append(lines, builder.String())
			builder.Reset()
		} else {
			builder.WriteString(fmt.Sprintf("%-*s | ", columnWidths[column], entry))
		}
	}

	return lines
}
