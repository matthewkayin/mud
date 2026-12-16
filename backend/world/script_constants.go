package world

import (
	"strings"
	"github.com/mmcdole/lunar"
)

type ScriptConstant struct {
	Name string
	Value lua.Value
}

type ScriptConstantTable struct {
	Name string
	Constants []ScriptConstant
}

func (world *World) ScriptFreeConstants() ([]ScriptConstant, error) {
	constants := []ScriptConstant {
		{ Name: "SPELL_CAST_TIME_INSTANT", Value: lua.Number(float64(SPELL_CAST_TIME_INSTANT)) },
	}

	itemGroups := map[string]func (kind ItemKind) bool {
		"ITEM_KIND_GROUP_EQUIPMENT": func (kind ItemKind) bool {
			return kind.IsEquipment()
		},
		"ITEM_KIND_GROUP_WEAPON_1H": func (kind ItemKind) bool {
			return kind.IsOneHandedWeapon()
		},
		"ITEM_KIND_GROUP_WEAPON_2H": func (kind ItemKind) bool {
			return kind.IsOneHandedWeapon()
		},
		"ITEM_KIND_GROUP_WEAPON": func (kind ItemKind) bool {
			return kind.IsWeapon()
		},
		"ITEM_KIND_GROUP_OUTFIT": func (kind ItemKind) bool {
			return kind.IsOutfit()
		},
		"ITEM_KIND_GROUP_SWORD": func (kind ItemKind) bool {
			return kind == ITEM_KIND_SWORD_1H || kind == ITEM_KIND_SWORD_2H
		},
		"ITEM_KIND_GROUP_AXE": func (kind ItemKind) bool {
			return kind == ITEM_KIND_AXE_1H || kind == ITEM_KIND_AXE_2H
		},
		"ITEM_KIND_GROUP_HAMMER": func (kind ItemKind) bool {
			return kind == ITEM_KIND_HAMMER_1H || kind == ITEM_KIND_HAMMER_2H
		},
		"ITEM_KIND_GROUP_SIMPLE_WEAPON": func (kind ItemKind) bool {
			return kind == ITEM_KIND_SIMPLE_WEAPON_1H || kind == ITEM_KIND_SIMPLE_WEAPON_2H
		},
	}
	for name, predicate := range itemGroups {
		group, err := scriptItemKindGroupTable(world, predicate)
		if err != nil {
			return constants, err
		}
		constants = append(constants, ScriptConstant {
			Name: name,
			Value: group,
		})
	}

	return constants, nil
}

func scriptItemKindGroupTable(world *World, predicate func (ItemKind) bool) (lua.Value, error) {
	// Create an array of all item kinds that pass the predicate
	itemKinds := make([]ItemKind, 0, ITEM_KIND_COUNT)
	for index := range ITEM_KIND_COUNT {
		kind := ItemKind(index)
		if predicate(kind) {
			itemKinds = append(itemKinds, kind)
		}
	}

	luaTable, err := world.luaState.NewTableWithCapacity(0, len(itemKinds))
	if err != nil {
		return lua.Nil(), err
	}

	for index, kind := range itemKinds {
		luaTable.RawSetInt(index + 1, lua.String(kind.String()))
	}

	return luaTable.Value(), nil
}

func ScriptConstantTables() []ScriptConstantTable {
	// Item Kind
	itemKindTable := ScriptConstantTable {
		Name: "ItemKind",
		Constants: make([]ScriptConstant, 0, ITEM_KIND_COUNT),
	}
	for index := range ITEM_KIND_COUNT {
		kind := ItemKind(index)
		itemKindTable.Constants = append(itemKindTable.Constants, ScriptConstant {
			Name: kind.toScriptEnum(),
			Value: lua.String(kind.String()),
		})
	}

	// Target type
	targetTypeTable := ScriptConstantTable {
		Name: "TargetType",
		Constants: make([]ScriptConstant, 0, TARGET_TYPE_COUNT),
	}
	for index := range TARGET_TYPE_COUNT {
		targetType := TargetType(index)
		targetTypeTable.Constants = append(targetTypeTable.Constants, ScriptConstant {
			Name: strings.ToUpper(targetType.String()),
			Value: lua.String(targetType.String()),
		})
	}

	// Direction
	directionTable := ScriptConstantTable {
		Name: "Direction",
		Constants: make([]ScriptConstant, 0, DIRECTION_COUNT),
	}
	for index := range DIRECTION_COUNT {
		direction := Direction(index)
		directionTable.Constants = append(directionTable.Constants, ScriptConstant {
			Name: strings.ToUpper(direction.String()),
			Value: lua.String(direction.String()),
		})
	}

	// Attribute
	attributeTable := ScriptConstantTable {
		Name: "Attribute",
		Constants: make([]ScriptConstant, 0, ATTR_COUNT),
	}
	for index := range ATTR_COUNT {
		attributeTable.Constants = append(attributeTable.Constants, ScriptConstant {
			Name: index.String(),
			Value: lua.String(index.String()),
		})
	}

	// Stat
	statTable := ScriptConstantTable {
		Name: "Stat",
		Constants: make([]ScriptConstant, 0, STAT_COUNT),
	}
	for index := range STAT_COUNT {
		statTable.Constants = append(statTable.Constants, ScriptConstant {
			Name: strings.ReplaceAll(strings.ToUpper(index.String()), " ", "_"),
			Value: lua.String(index.String()),
		})
	}

	// Skill
	skillTable := ScriptConstantTable {
		Name: "Skill",
		Constants: make([]ScriptConstant, 0, SKILL_COUNT),
	}
	for index := range SKILL_COUNT {
		skillTable.Constants = append(skillTable.Constants, ScriptConstant {
			Name: strings.ReplaceAll(strings.ToUpper(Skill(index).String()), " ", "_"),
			Value: lua.String(Skill(index).String()),
		})
	}

	// NPC disposition
	npcDispositionTable := ScriptConstantTable {
		Name: "NpcDisposition",
		Constants: make([]ScriptConstant, 0, NPC_DISPOSITION_COUNT),
	}
	for index := range NPC_DISPOSITION_COUNT {
		disposition := NpcDisposition(index)
		npcDispositionTable.Constants = append(npcDispositionTable.Constants, ScriptConstant {
			Name: strings.ToUpper(disposition.String()),
			Value: lua.String(disposition.String()),
		})
	}

	// NPC movement
	npcMovementTable := ScriptConstantTable {
		Name: "NpcMovement",
		Constants: make([]ScriptConstant, 0, NPC_MOVEMENT_TYPE_COUNT),
	}
	for index := range NPC_MOVEMENT_TYPE_COUNT {
		movementType := NpcMovementType(index)
		npcMovementTable.Constants = append(npcMovementTable.Constants, ScriptConstant {
			Name: strings.ToUpper(movementType.String()),
			Value: lua.String(movementType.String()),
		})
	}

	// Condition Kind
	conditionKindTable := ScriptConstantTable {
		Name: "ConditionKind",
		Constants: make([]ScriptConstant, 0, CONDITION_KIND_COUNT),
	}
	for index := range CONDITION_KIND_COUNT {
		conditionKind := ConditionKind(index)
		conditionKindTable.Constants = append(conditionKindTable.Constants, ScriptConstant {
			Name: strings.ReplaceAll(strings.ToUpper(conditionKind.String()), " ", "_"),
			Value: lua.String(conditionKind.String()),
		})
	}

	// Condition Effect Type
	conditionEffectTypeTable := ScriptConstantTable {
		Name: "ConditionEffectType",
		Constants: make([]ScriptConstant, 0, CONDITION_EFFECT_TYPE_COUNT),
	}
	for index := range CONDITION_EFFECT_TYPE_COUNT {
		conditionEffectType := ConditionEffectType(index)
		conditionEffectTypeTable.Constants = append(conditionEffectTypeTable.Constants, ScriptConstant {
			Name: strings.ReplaceAll(strings.ToUpper(conditionEffectType.String()), " ", "_"),
			Value: lua.String(conditionEffectType.String()),
		})
	}

	// Infusion Effect Type
	infusionEffectTypeTable := ScriptConstantTable {
		Name: "InfusionEffectType",
		Constants: make([]ScriptConstant, 0, INFUSION_EFFECT_TYPE_COUNT),
	}
	for index := range INFUSION_EFFECT_TYPE_COUNT {
		infusionEffectType := InfusionEffectType(index)
		infusionEffectTypeTable.Constants = append(infusionEffectTypeTable.Constants, ScriptConstant {
			Name: strings.ReplaceAll(strings.ToUpper(infusionEffectType.String()), " ", "_"),
			Value: lua.String(infusionEffectType.String()),
		})
	}

	return []ScriptConstantTable {
		itemKindTable,
		targetTypeTable,
		directionTable,
		attributeTable,
		statTable,
		skillTable,
		npcDispositionTable,
		npcMovementTable,
		conditionKindTable,
		conditionEffectTypeTable,
	}
}
