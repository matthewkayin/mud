package world

import (
	"fmt"
	"mud/util"

	"github.com/mmcdole/lunar"
)

const ITEM_DATA_FOLDER = "items"

func (world *World) loadItemTypes() []ScriptProblem {
	files, problems := world.scriptLoadFolder(ITEM_DATA_FOLDER)

	world.ItemTypes = make(map[string]*ItemType)

	// Add a custom item for gold
	world.ItemGold = &ItemType {
		Name: "Gold",
		Description: "Gold coins, currency of the land.",

		Kind: ITEM_KIND_MISC,
		Price: 1,
		size: 0,
	}
	world.ItemTypes[world.ItemGold.Name] = world.ItemGold

	for _, file := range files {
		// Parse item type
		parser := newScriptParser(file.path, file.table)
		itemType := parser.parseItemType(world, file.table)
		if itemType == nil {
			problems = append(problems, parser.problems...)
			continue
		}

		// Check for duplicates
		_, duplicateItemName := world.ItemTypes[itemType.Name]
		if duplicateItemName {
			parser.addProblem("name", fmt.Errorf("Item has name '%s' which is a duplicate of another item.", itemType.Name))
			problems = append(problems, parser.problems...)
			continue
		}

		world.ItemTypes[itemType.Name] = itemType
	}

	return problems
}

func (parser *ScriptParser) parseItemType(world *World, table *lua.Table) *ItemType {
	itemType := &ItemType{}

	itemType.Name = parser.getString(table, "name")
	itemType.Description = parser.getString(table, "description")

	itemType.Price = parser.getInt32(table, "price")
	parser.checkInt32NonNegative(itemType.Price, "price")
	itemType.size = parser.getInt32(table, "size")
	parser.checkInt32NonNegative(itemType.size, "size")

	var ok bool
	kindString := parser.getString(table, "kind")
	itemType.Kind, ok = util.EnumFromString[ItemKind](kindString, ITEM_KIND_COUNT)
	if !ok {
		parser.addProblem("kind", fmt.Errorf("Invalid item kind '%s'.", kindString))
		// The kind decides which other fields are expected, so they can't be checked
		parser.markAllFieldsRead(table)
		return nil
	}

	// Equipment and consumables can require a character level. Spellbooks and scrolls use their spell's
	if itemType.IsEquipment() || itemType.Kind == ITEM_KIND_CONSUMABLE {
		itemType.requiredLevel = parser.getOptionalInt32(table, "required_level", 0)
		parser.checkInt32NonNegative(itemType.requiredLevel, "required_level")
	}

	if itemType.IsEquipment() {
		var data ItemDataEquipment

		data.maxDurability = parser.getInt32(table, "max_durability")
		parser.checkInt32NonNegative(data.maxDurability, "max_durability")
		data.reinforcedPrefix = parser.getString(table, "reinforced_prefix")

		if itemType.IsWeapon() {
			data.damage = parser.getInt32(table, "damage")
			parser.checkInt32NonNegative(data.damage, "damage")
			data.penetration = parser.getInt32(table, "penetration")
			parser.checkInt32NonNegative(data.penetration, "penetration")
			data.criticalMultiplier = parser.getOptionalInt32(table, "critical_multiplier", 100)
			parser.checkInt32NonNegative(data.criticalMultiplier, "critical_multiplier")
		}

		data.stats = parser.getOptionalStatBlock(table, "stats")
		data.immunities = parser.getOptionalImmunitiesArray(world, table, "immunities")

		itemType.Data = data
	}

	if itemType.Kind == ITEM_KIND_CONSUMABLE {
		var data ItemDataConsumable

		data.TargetType = parser.getTargetType(table, "target_type")
		if data.TargetType == TARGET_TYPE_ITEM || data.TargetType == TARGET_TYPE_ARGUMENT {
			data.ValidateTarget = parser.getOptionalFunction(table, "validate_target")
			if data.ValidateTarget == nil {
				parser.addProblem("validate_target", fmt.Errorf("'validate_target' is a required field when target_type is 'Item' or 'Argument'."))
			}
		}

		data.onUse = parser.getFunction(table, "on_use")
		itemType.Data = data
	}

	if itemType.Kind == ITEM_KIND_SPELLBOOK {
		var data ItemDataSpellbook

		data.Spell = parser.getSpell(world, table, "spell")
		itemType.Data = data
	}

	if itemType.Kind == ITEM_KIND_SPELL_SCROLL {
		var data ItemDataSpellScroll

		data.Spell = parser.getSpell(world, table, "spell")
		itemType.Data = data
	}

	parser.reportUnreadFields()

	if len(parser.problems) != 0 {
		return nil
	}

	return itemType
}
