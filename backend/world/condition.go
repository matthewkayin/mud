package world

import (
	"fmt"
	"mud/util"
	"github.com/mmcdole/lunar"
)

const CONDITION_DATA_FOLDER = "conditions"
const CONDITION_TTL_INFINITE = -1

type ConditionKind int
const (
	CONDITION_KIND_AILMENT ConditionKind = iota
	CONDITION_KIND_BOON
	CONDITION_KIND_COUNT
)

func (kind ConditionKind) String() string {
	switch kind {
		case CONDITION_KIND_AILMENT:
			return "Ailment"
		case CONDITION_KIND_BOON:
			return "Boon"
		default:
			return ""
	}
}

type ConditionEffectType int
const (
	CONDITION_EFFECT_TYPE_DAMAGE_OVER_TIME ConditionEffectType = iota
	CONDITION_EFFECT_TYPE_HEAL_OVER_TIME
	CONDITION_EFFECT_TYPE_STAT_CHANGE
	CONDITION_EFFECT_TYPE_COUNT
)

func (effectType ConditionEffectType) String() string {
	switch effectType {
		case CONDITION_EFFECT_TYPE_DAMAGE_OVER_TIME:
			return "Damage Over Time"
		case CONDITION_EFFECT_TYPE_HEAL_OVER_TIME:
			return "Heal Over Time"
		case CONDITION_EFFECT_TYPE_STAT_CHANGE:
			return "Stat Change"
		default:
			return ""
	}
}

type ConditionEffect struct {
	Type ConditionEffectType
	value any
}

type ConditionEffectValueDamageOverTime struct {
	amount int32
	rate int32
}
// Heal over time value is just an alias for damage over time value
type ConditionEffectValueHealOverTime ConditionEffectValueDamageOverTime

type ConditionType struct {
	Name string
	Kind ConditionKind
	StartMessage string
	ExtendMessage string
	EndMessage string
	Effects []ConditionEffect
}

type Condition struct {
	Type *ConditionType
	TimeToLive int
}

func (world *World) loadConditions() []ScriptProblem {
	files, problems := world.scriptLoadFolder(CONDITION_DATA_FOLDER)

	world.ConditionTypes = make(map[string]*ConditionType)

	for _, file := range files {
		// Parse condition data
		parser := newScriptParser(file.path, file.table)
		conditionType := parser.parseCondition(file.table)
		if conditionType == nil {
			problems = append(problems, parser.problems...)
			continue
		}

		// Check for duplicates
		_, duplicateCondition := world.ConditionTypes[conditionType.Name]
		if duplicateCondition {
			parser.addProblem("", fmt.Errorf("Condition '%s' is a duplicate of another condition.", conditionType.Name))
			problems = append(problems, parser.problems...)
			continue
		}

		world.ConditionTypes[conditionType.Name] = conditionType
	}

	return problems
}

func (parser *ScriptParser) parseCondition(table *lua.Table) *ConditionType {
	conditionType := &ConditionType{}

	// Name, description
	conditionType.Name = parser.getString(table, "name")
	conditionType.StartMessage = parser.getOptionalString(table, "start_message")
	conditionType.ExtendMessage = parser.getOptionalString(table, "extend_message")
	conditionType.EndMessage = parser.getOptionalString(table, "end_message")

	var ok bool
	kindString := parser.getString(table, "kind")
	conditionType.Kind, ok = util.EnumFromString(kindString, CONDITION_KIND_COUNT)
	if !ok {
		parser.addProblem("kind", fmt.Errorf("Unrecognized condition kind '%s'.", kindString))
	}

	// Get effects table
	effectsTable := parser.getTable(table, "effects")
	if effectsTable == nil {
		return nil
	}

	// Iterate through effects
	effectCount := parser.rawLen(effectsTable)
	conditionType.Effects = make([]ConditionEffect, 0, effectCount)
	for index := 1; index <= effectCount; index++ {
		// Get effect table
		effectTableValue := parser.rawGetIndex(effectsTable, index)
		effectTable, ok := effectTableValue.AsTable()
		if !ok {
			parser.addProblem(fmt.Sprintf("effects[%d]", index), fmt.Errorf("effects table entry must be a table"))
		}

		effect := ConditionEffect{}

		// Get effect type
		effectTypeString := parser.getString(effectTable, "type")
		effect.Type, ok = util.EnumFromString(effectTypeString, CONDITION_EFFECT_TYPE_COUNT)
		if !ok {
			parser.addProblem("type", fmt.Errorf("Unrecognized condition effect type '%s'.", effectTypeString))
			continue
		}

		// Get effect value based on type
		switch effect.Type {
			case CONDITION_EFFECT_TYPE_DAMAGE_OVER_TIME: {
				dotValue := ConditionEffectValueDamageOverTime{}
				dotValue.amount = parser.getInt32(effectTable, "amount")
				parser.checkInt32Positive(dotValue.amount, "amount")

				dotValue.rate = parser.getInt32(effectTable, "rate")
				parser.checkInt32Positive(dotValue.rate, "rate")

				effect.value = dotValue
			}

			case CONDITION_EFFECT_TYPE_STAT_CHANGE: {
				stats := parser.getOptionalStatBlock(effectTable, "stats")
				effect.value = stats
			}
		}

		// Add effect to effects list
		conditionType.Effects = append(conditionType.Effects, effect)
	}

	parser.reportUnreadFields()
	if len(parser.problems) != 0 {
		return nil
	}

	return conditionType
}
