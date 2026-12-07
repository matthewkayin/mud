package world

import (
	"fmt"
	"log"
	"mud/util"

	"github.com/mmcdole/lunar"
)

type LootTableEntry struct {
	itemType *ItemType
	amountRange util.Int32Range
	durabilityPercentRange util.Int32Range
	dropChancePercent int32
}

type LootTable struct {
	Entries []LootTableEntry
}

func (table *LootTable) getLoot(world *World, luck int32) Inventory {
	inventory := NewInventory()

	// Roll items and add them to the inventory
	for index := range len(table.Entries) {
		entry := &table.Entries[index]

		// Roll to see if this item is dropped
		droppedItem := world.Random.Int32N(100) < entry.dropChancePercent + luck
		if !droppedItem {
			continue
		}

		// Roll for item amount
		amount := entry.amountRange.ChooseRandom(world.Random)
		if amount <= 0 {
			log.Printf("warn: drop table item %s amount %d is not positive.", entry.itemType.Name, amount)
			continue
		}

		if entry.itemType.CanStack() {
			item := world.CreateItem(CreateItemParams {
				ItemType: entry.itemType,
				Amount: amount,
				// Durability is 0 because stackable items don't have durability
				DurabilityPercent: 0,
			})
			inventory.AddItem(item)
		} else {
			for _ = range amount {
				item := world.CreateItem(CreateItemParams {
					ItemType: entry.itemType,
					Amount: 1,
					DurabilityPercent: entry.durabilityPercentRange.ChooseRandom(world.Random),
				})
				inventory.AddItem(item)
			}
		}
	}

	return inventory
}

// Rolls on the drop table and tops up the target inventory without removing any items
func (table *LootTable) replenish(world *World, inventory *Inventory, luck int32) {
	loot := table.getLoot(world, luck)
	for _, item := range loot.Items {
		missingAmount := loot.AmountOf(item.ItemType) - inventory.AmountOf(item.ItemType)
		if missingAmount <= 0 {
			continue
		}

		item.Amount = min(item.Amount, missingAmount)
		inventory.AddItem(item)
	}
}

// PARSE

// Returns a loot table parsed from the specified key. If there is no table at the key, then it will just return an empty loot table
func (parser *ScriptParser) getOptionalLootTable(world *World, table *lua.Table, key string) LootTable {
	// Init empty loot table
	lootTable := LootTable {
		Entries: []LootTableEntry{},
	}

	// Get value at key. If it's nil, return an empty loot table
	luaLootTableValue := parser.rawGetField(table, key)
	if luaLootTableValue.IsNil() {
		return lootTable
	}

	// If the value is not a table, then add an error
	if luaLootTableValue.Kind() != lua.TableKind {
		parser.addProblem(key, fmt.Errorf("invalid type for '%s'. expected %s, got %s.", key, lua.TableKind, luaLootTableValue.Kind()))
		return lootTable
	}

	// Convert to a table and parse each entry
	luaLootTable, _ := luaLootTableValue.AsTable()
	entryCount := parser.rawLen(luaLootTable)

	// A single entry written without the surrounding list, e.g. loot = { item = "Bread", amount = 1 }
	if entryCount == 0 && parser.hasAnyField(luaLootTable) {
		parser.addProblem(key, fmt.Errorf("'%s' must be a list of entries, e.g. %s = { { item = \"Bread\", amount = 1, drop_chance_percent = 100 } }", key, key))
		parser.markAllFieldsRead(luaLootTable)
		return lootTable
	}

	for index := 1; index <= entryCount; index++ {
		entryKey := fmt.Sprintf("%s[%d]", key, index)
		entryTable, ok := parser.rawGetIndex(luaLootTable, index).AsTable()
		if !ok {
			parser.addProblem(key, fmt.Errorf("field '%s' must be a table", entryKey))
			continue
		}

		// Read every field before checking the item, so that an unknown item doesn't also report its fields as unknown
		itemTypeString := parser.getString(entryTable, "item")
		amountRange := parser.getInt32Range(entryTable, "amount")
		durabilityPercentRange := parser.getOptionalInt32Range(entryTable, "durability_percent", 100)
		dropChancePercent := parser.getInt32(entryTable, "drop_chance_percent")

		parser.checkInt32Positive(durabilityPercentRange.Min, "durability_percent")
		parser.checkInt32Positive(durabilityPercentRange.Max, "durability_percent")
		parser.checkInt32IsPositivePercent(dropChancePercent, "drop_chance_percent")

		itemType, exists := world.ItemTypes[itemTypeString]
		if !exists {
			parser.addProblem("item", fmt.Errorf("item '%s' in drop table entry %s does not exist.", itemTypeString, entryKey))
			continue
		}

		lootTable.Entries = append(lootTable.Entries, LootTableEntry {
			itemType: itemType,
			amountRange: amountRange,
			durabilityPercentRange: durabilityPercentRange,
			dropChancePercent: dropChancePercent,
		})
	}

	return lootTable
}
