package world

import (
	"fmt"
	"log"
	"slices"
	"mud/util"

	"github.com/mmcdole/lunar"
)

const INFUSION_DATA_FOLDER = "infusions"

type InfusionSlot int
const (
	INFUSION_SLOT_TEMPORARY InfusionSlot = iota
	INFUSION_SLOT_ENCHANTMENT
	INFUSION_SLOT_COUNT
)

func (slot InfusionSlot) String() string {
	switch slot {
		case INFUSION_SLOT_TEMPORARY:
			return "Temporary"
		case INFUSION_SLOT_ENCHANTMENT:
			return "Enchantment"
		default:
			return ""
	}
}

func (slot InfusionSlot) DisplayString() string {
	switch slot {
		case INFUSION_SLOT_TEMPORARY:
			return "Infusion"
		case INFUSION_SLOT_ENCHANTMENT:
			return "Enchantment"
		default:
			return ""
	}
}

type Infusion struct {
	Name        string
	CompatibleItemKinds []ItemKind
	Effects     []InfusionEffect
}

type InfusionEffectType int
const (
	INFUSION_EFFECT_TYPE_APPLY_CONDITION InfusionEffectType = iota
	INFUSION_EFFECT_TYPE_GRANT_IMMUNITY
	INFUSION_EFFECT_TYPE_STAT_CHANGE
	INFUSION_EFFECT_TYPE_COUNT
)

func (effectType InfusionEffectType) String() string {
	switch effectType {
	case INFUSION_EFFECT_TYPE_APPLY_CONDITION:
		return "Apply Condition"
	case INFUSION_EFFECT_TYPE_GRANT_IMMUNITY:
		return "Grant Immunity"
	case INFUSION_EFFECT_TYPE_STAT_CHANGE:
		return "Stat Change"
	default:
		return ""
	}
}

type InfusionEffect struct {
	Type  InfusionEffectType
	value any
}

type InfusionEffectValueApplyCondition struct {
	conditionType *ConditionType
	applyDuration int
	// this value is a whole number percent
	applyChance int32
}

func (infusion *Infusion) grantsImmunityTo(conditionType *ConditionType) bool {
	return slices.ContainsFunc(infusion.Effects, func (effect InfusionEffect) bool {
		return effect.Type == INFUSION_EFFECT_TYPE_GRANT_IMMUNITY && effect.value.(*ConditionType) == conditionType
	})
}

func (effect *InfusionEffect) Description() []string {
	switch effect.Type {
		case INFUSION_EFFECT_TYPE_APPLY_CONDITION: {
			value := effect.value.(InfusionEffectValueApplyCondition)
			return []string { fmt.Sprintf("%d%% chance %s on hit", value.applyChance, value.conditionType.Name) }
		}

		case INFUSION_EFFECT_TYPE_GRANT_IMMUNITY: {
			return []string { fmt.Sprintf("Grants immunity to %s", effect.value.(*ConditionType).Name) }
		}

		case INFUSION_EFFECT_TYPE_STAT_CHANGE: {
			stats := effect.value.(StatBlock)
			return stats.ToBonusStrings()
		}

		default: {
			log.Printf("warn: unhandled InfusionEffect type %d in Description().", effect.Type)
			return []string{}
		}
	}
}

func (world *World) loadInfusionData() []ScriptProblem {
	files, problems := world.scriptLoadFolder(INFUSION_DATA_FOLDER)

	world.Infusions = make(map[string]*Infusion)

	for _, file := range files {
		// Parse infusion data
		parser := newScriptParser(file.path, file.table)
		infusion := parser.parseInfusion(world, file.table)
		if infusion == nil {
			problems = append(problems, parser.problems...)
			continue
		}

		// Check for duplicates
		_, duplicateInfusion := world.Infusions[infusion.Name]
		if duplicateInfusion {
			parser.addProblem("", fmt.Errorf("Infusion '%s' is a duplicate of another infusion.", infusion.Name))
			problems = append(problems, parser.problems...)
			continue
		}

		world.Infusions[infusion.Name] = infusion
	}

	return problems
}

func (parser *ScriptParser) parseInfusion(world *World, table *lua.Table) *Infusion {
	infusion := &Infusion{}

	infusion.Name = parser.getString(table, "name")

	// Get compatible item kinds table
	kindsTable := parser.getTable(table, "compatible_with")
	if kindsTable == nil {
		return nil
	}

	// Parse kinds
	kindCount := parser.rawLen(kindsTable)
	infusion.CompatibleItemKinds = make([]ItemKind, 0, kindCount)
	for index := 1; index <= kindCount; index++ {
		kindValue := parser.rawGetIndex(kindsTable, index)
		kindString, ok := kindValue.AsString()
		if !ok {
			parser.addProblem(fmt.Sprintf("kinds[%d]", index), fmt.Errorf("compatible_with table entries must be item kind strings"))
		}

		kind, ok := util.EnumFromString[ItemKind](kindString, ITEM_KIND_COUNT)
		if !ok {
			parser.addProblem(fmt.Sprintf("kinds[%d]", index), fmt.Errorf("unrecognized item kind %s", kindString))
		}

		infusion.CompatibleItemKinds = append(infusion.CompatibleItemKinds, kind)
	}

	// Get effects table
	effectsTable := parser.getTable(table, "effects")
	if effectsTable == nil {
		return nil
	}

	// Parse effects
	effectCount := parser.rawLen(effectsTable)
	infusion.Effects = make([]InfusionEffect, 0, effectCount)
	for index := 1; index <= effectCount; index++ {
		// Get effect table
		effectTableValue := parser.rawGetIndex(effectsTable, index)
		effectTable, ok := effectTableValue.AsTable()
		if !ok {
			parser.addProblem(fmt.Sprintf("effects[%d]", index), fmt.Errorf("effects table entry must be a table"))
		}

		effect := InfusionEffect{}

		// Get effect type
		effectTypeString := parser.getString(effectTable, "type")
		effect.Type, ok = util.EnumFromString(effectTypeString, INFUSION_EFFECT_TYPE_COUNT)
		if !ok {
			parser.addProblem("type", fmt.Errorf("unrecognized condition effect type '%s'.", effectTypeString))
			continue
		}

		// Get effect value based on type
		switch effect.Type {
			case INFUSION_EFFECT_TYPE_APPLY_CONDITION: {
				value := InfusionEffectValueApplyCondition {}
				value.conditionType = parser.getConditionType(world, effectTable, "condition")
				value.applyDuration = parser.getInt(effectTable, "apply_duration")
				parser.checkInt32Positive(int32(value.applyDuration), "apply_duration")
				value.applyChance = parser.getInt32(effectTable, "apply_chance")
				parser.checkInt32IsPositivePercent(value.applyChance, "apply_chance")

				effect.value = value
			}

			case INFUSION_EFFECT_TYPE_GRANT_IMMUNITY: {
				effect.value = parser.getConditionType(world, effectTable, "condition")
			}

			case INFUSION_EFFECT_TYPE_STAT_CHANGE: {
				effect.value = parser.getOptionalStatBlock(effectTable, "stats")
			}
		}

		infusion.Effects = append(infusion.Effects, effect)
	}

	if len(parser.problems) != 0 {
		return nil
	}

	return infusion
}
