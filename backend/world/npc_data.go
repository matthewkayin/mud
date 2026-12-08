package world

import (
	"fmt"
	"mud/util"
	"path"
	"strings"

	"github.com/mmcdole/lunar"
)

const NPC_DATA_FOLDER = "npcs"

const NPC_DIALOG_KEY_HAIL = "hail"
const NPC_DIALOG_KEY_DEFAULT = "default"

type NpcDisposition int
const (
	NPC_DISPOSITION_NEUTRAL NpcDisposition = iota
	NPC_DISPOSITION_FRIENDLY
	NPC_DISPOSITION_HOSTILE
	NPC_DISPOSITION_COUNT
)

func (disposition NpcDisposition) String() string {
	switch disposition {
		case NPC_DISPOSITION_NEUTRAL:
			return "Neutral"
		case NPC_DISPOSITION_FRIENDLY:
			return "Friendly"
		case NPC_DISPOSITION_HOSTILE:
			return "Hostile"
		default:
			return ""
	}
}

type NpcData struct {
	id string
	name string
	description string

	// STATS

	stats StatBlock
	immunities []*ConditionType

	// ATTACKS

	penetration int32
	attacksPerRound int32

	// ESCAPE

	// The percent by which this NPC lowers the escape chance of the players it's hostile to
	stickiness int32

	// LOOT

	experienceWorth int32
	loot LootTable
	wares []*ItemType

	// BEHAVIOR

	startingDisposition NpcDisposition
	init *lua.Function
	update *lua.Function
	dialog map[string]*lua.Function
}

func (world *World) loadNpcData() []ScriptProblem {
	files, problems := world.scriptLoadFolder(NPC_DATA_FOLDER)

	world.NpcData = make(map[string]*NpcData)

	for _, file := range files {
		// The NPC's ID is its filename without the extension, e.g. "npcs/happy_cow.lua" is "happy_cow"
		id := strings.TrimSuffix(path.Base(file.path), ".lua")

		// Parse NPC data
		parser := newScriptParser(file.path, file.table)
		npcData := parser.parserNpc(world, file.table, id)
		if npcData == nil {
			problems = append(problems, parser.problems...)
			continue
		}

		// Check for duplicate IDs. Scripts in different subfolders can share a filename
		_, duplicateNpcId := world.NpcData[npcData.id]
		if duplicateNpcId {
			parser.addProblem("", fmt.Errorf("NPC ID '%s' (from the filename) is a duplicate of another NPC.", npcData.id))
			problems = append(problems, parser.problems...)
			continue
		}

		world.NpcData[npcData.id] = npcData
	}

	return problems
}

func (parser *ScriptParser) parserNpc(world *World, table *lua.Table, id string) *NpcData {
	npcData := &NpcData{}

	npcData.id = id
	npcData.name = parser.getString(table, "name")
	npcData.description = parser.getString(table, "description")

	// Stats

	// A stat of 0 means it was not provided
	npcData.stats = parser.getOptionalStatBlock(table, "stats")
	if npcData.stats.Values[STAT_MAX_HEALTH] == 0 {
		npcData.stats.Values[STAT_MAX_HEALTH] = 1
	}
	if npcData.stats.Values[STAT_DEFLECTION_AMOUNT] == 0 {
		npcData.stats.Values[STAT_DEFLECTION_AMOUNT] = 40
	}
	for index := range STAT_COUNT {
		value := npcData.stats.Values[index]
		switch index {
			case STAT_MAX_HEALTH:
				if value <= 0 {
					parser.addProblem("stats", fmt.Errorf("stat '%s' must be greater than 0, got %d", index.String(), value))
				}
			case STAT_DEFLECTION_AMOUNT:
				if value <= 0 || value > 100 {
					parser.addProblem("stats", fmt.Errorf("stat '%s' must be a percent value from 1 to 100, got %d", index.String(), value))
				}
			default:
				if value < 0 {
					parser.addProblem("stats", fmt.Errorf("stat '%s' must be greater than or equal to 0, got %d", index.String(), value))
				}
		}
	}

	// Immunities
	immunitiesTable := parser.getOptionalTable(table, "immunities")
	if immunitiesTable != nil {
		immunityCount := parser.rawLen(immunitiesTable)
		npcData.immunities = make([]*ConditionType, 0, immunityCount)
		for index := 1; index < immunityCount; index++ {
			key := fmt.Sprintf("immunities[%d]", index)
			conditionTypeString, ok := parser.rawGetIndex(immunitiesTable, index).AsString()
			if !ok {
				parser.addProblem(key, fmt.Errorf("must be a string"))
				continue
			}
			conditionType, ok := world.ConditionTypes[conditionTypeString]
			if !ok {
				parser.addProblem(key, fmt.Errorf("unrecognized condition type '%s'.", conditionTypeString))
			}

			npcData.immunities = append(npcData.immunities, conditionType)
		}
	} else {
		npcData.immunities = make([]*ConditionType, 0, 1)
	}

	// Attacks

	npcData.penetration = parser.getOptionalInt32(table, "penetration", 0)
	parser.checkInt32NonNegative(npcData.penetration, "penetration")

	npcData.attacksPerRound = parser.getOptionalInt32(table, "attacks_per_round", 1)
	parser.checkInt32Positive(npcData.attacksPerRound, "attacks_per_round")

	// Escape

	npcData.stickiness = parser.getOptionalInt32(table, "stickiness", 0)
	parser.checkInt32IsPercent(npcData.stickiness, "stickiness")

	// Loot

	npcData.experienceWorth = parser.getOptionalInt32(table, "experience_worth", 0)
	parser.checkInt32NonNegative(npcData.experienceWorth, "experience_worth")

	npcData.loot = parser.getOptionalLootTable(world, table, "loot")

	// Wares
	npcData.wares = make([]*ItemType, 0, 1)
	waresTable, ok := parser.rawGetField(table, "wares").AsTable()
	if ok {
		wareCount := parser.rawLen(waresTable)
		npcData.wares = make([]*ItemType, 0, wareCount)

		for index := 1; index <= wareCount; index++ {
			itemName, ok := parser.rawGetIndex(waresTable, index).AsString()
			if !ok {
				parser.addProblem("wares", fmt.Errorf("wares[%d] must be an item name", index))
				continue
			}

			itemType, ok := world.ItemTypes[itemName]
			if !ok {
				parser.addProblem("wares", fmt.Errorf("wares[%d] has value %s which is not a valid item", index, itemName))
				continue
			}

			npcData.wares = append(npcData.wares, itemType)
		}
	}

	// Starting disposition
	dispositionString := parser.getString(table, "starting_disposition")
	npcData.startingDisposition, ok = util.EnumFromString(dispositionString, NPC_DISPOSITION_COUNT)
	if !ok {
		parser.addProblem("starting_disposition", fmt.Errorf("disposition value '%s' is not a valid NPC disposition", dispositionString))
	}

	// Behavior functions
	npcData.init = parser.getOptionalFunction(table, "init")
	npcData.update = parser.getOptionalFunction(table, "update")

	// Dialog
	npcData.dialog = parser.getNpcDialog(table, "dialog")
	if len(npcData.dialog) != 0 {
		_, hasHail := npcData.dialog[NPC_DIALOG_KEY_HAIL]
		if !hasHail {
			parser.addProblem("dialog", fmt.Errorf("dialog table is missing 'hail' dialog option."))
		}

		_, hasDefault := npcData.dialog[NPC_DIALOG_KEY_DEFAULT]
		if !hasDefault {
			parser.addProblem("dialog", fmt.Errorf("dialog table is missing 'default' dialog option."))
		}
	}

	parser.reportUnreadFields()

	if len(parser.problems) != 0 {
		return nil
	}

	return npcData
}


func (parser *ScriptParser) getNpcDialog(table *lua.Table, key string) map[string]*lua.Function {
	dialog := make(map[string]*lua.Function)

	dialogTable := parser.getOptionalTable(table, key)
	if dialogTable == nil {
		return dialog
	}

	err := parser.forEachField(dialogTable, func (dialogKey lua.Value, dialogValue lua.Value) bool {
		// Validate that key is a string
		dialogSubject, ok := dialogKey.AsString()
		if !ok {
			parser.addProblem(key, fmt.Errorf("Keys in the dialog table must be strings."))
			return true
		}

		// Validate that verb is lowercase and alphabetic
		for index := range len(dialogSubject) {
			c := dialogSubject[index]
			if c < 'a' || c > 'z' {
				parser.addProblem(key, fmt.Errorf("Unexpected char '%c' in dialog subject %s.", c, dialogSubject))
				break
			}
		}

		// Validate that the value is a table
		dialogValueTable, ok := dialogValue.AsTable()
		if !ok {
			parser.addProblem(key, fmt.Errorf("Dialog table value of '%s' is not a table, but it should be.", dialogSubject))
		}

		// Get dialog handler
		handler := parser.getFunction(dialogValueTable, "handler")

		// Get dialog aliases
		aliasesTable := parser.getOptionalTable(dialogValueTable, "aliases")
		aliases := []string { dialogSubject }
		if aliasesTable != nil {
			aliasCount := parser.rawLen(aliasesTable)
			for index := 1; index <= aliasCount; index++ {
				aliasField := parser.rawGetIndex(aliasesTable, index)
				aliasString, ok := aliasField.AsString()
				if !ok {
					parser.addProblem("aliases", fmt.Errorf("dialog aliases must be strings."))
					continue
				}

				aliases = append(aliases, aliasString)
			}
		}

		// Add the handler to the dialog table for each alias
		for _, alias := range aliases {
			_, exists := dialog[alias]
			if exists {
				parser.addProblem("dialog", fmt.Errorf("duplicate dialog alias '%s'.", alias))
				continue
			}

			dialog[alias] = handler
		}

		return true
	})
	if err != nil {
		parser.addProblem(key, fmt.Errorf("Error while iterating through dialog table: %s", err.Error()))
	}

	return dialog
}
