package world

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mud/database"
	"mud/bitset"
	"mud/util"
	"os"
	"path/filepath"
	"strings"
)

type CharacterJson struct {
	PlayerKey string

	Name string
	Room RoomPosition
	RoomsDiscovered []RoomPosition

	Race string
	Class string
	Job string `json:"Job,omitempty"`

	Experience int32
	ExpTotal int32

	Health int32
	Mana int32
	Conditions []ConditionJson

	Inventory []ItemJson
	Equipment []EquipmentSlotJson
	SpellsKnown []string
	SpellsPrepared []string
	RecipesKnown []string
	// Old saves without this field load with no stances
	KnownStances []string
	// Old saves without this field load out of stance
	Stance string

	// Old saves without this field load it as 0, which means wimpy is off
	Wimpy int32
}

type ItemJson struct {
	Name string
	Amount int32
	Durability int32
	InfusionTemporaryUsesRemaining int32
	Infusions [INFUSION_SLOT_COUNT]string
}

type EquipmentSlotJson struct {
	Slot string
	Item ItemJson
}

type ConditionJson struct {
	Type string
	TimeToLive int
}

var CHARACTER_SAVES_FOLDER = filepath.Join(database.SAVES_FOLDER, "characters")

func (world *World) characterSavePath(character *Character) string {
	filename := fmt.Sprintf("%s.json", strings.ToLower(strings.ReplaceAll(character.Name, " ", "_")))
	return filepath.Join(world.CharacterSavesFolder, filename)
}

func (world *World) SaveCharacter(character *Character) {
	// Convert character to json struct
	path := world.characterSavePath(character)
	characterJson := world.characterToJson(character)

	// Write the JSON
	err := database.WriteJsonAtomically(path, characterJson, true)
	if err != nil {
		log.Printf("Failed to write character JSON: %s.", err.Error())
		return
	}

	log.Printf("Saved character file %s.", path)
}

func (world *World) LoadCharacters() error {
	world.Characters = make(map[string]*Character)
	world.PlayerCharacters = make(map[string][]string)

	files, err := os.ReadDir(world.CharacterSavesFolder)
	if err != nil {
		return fmt.Errorf("Failed to read character save folder: %s", err.Error())
	}

	var problems []error
	for _, fileEntry := range files {
		path := filepath.Join(world.CharacterSavesFolder, fileEntry.Name())

		if !strings.HasSuffix(path, ".json") {
			log.Printf("Ignoring non-JSON file %s in character saves folder.", path)
			continue
		}

		character, err := world.loadCharacter(path)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %s", path, err.Error()))
			continue
		}

		world.AddCharacter(character.PlayerKey, character)
	}

	return errors.Join(problems...)
}

func (world *World) loadCharacter(path string) (*Character, error) {
	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Unmarshal JSON
	var characterJson CharacterJson
	err = json.Unmarshal(data, &characterJson)
	if err != nil {
		return nil, err
	}

	// Convert to character
	character, err := world.characterFromJson(&characterJson)
	return character, err
}

func (world *World) deleteCharacter(character *Character) {
	path := world.characterSavePath(character)
	err := os.Remove(path)
	if err != nil {
		log.Printf("Error deleting character save %s: %s", path, err.Error())
		return
	}

	log.Printf("Deleted character save file %s.", path)
}

func (world *World) characterToJson(character *Character) CharacterJson {
	characterJson := CharacterJson {
		PlayerKey: character.PlayerKey,
		Name: character.Name,
		Room: world.Rooms[character.Room].Position,
		RoomsDiscovered: make([]RoomPosition, 0, len(world.Rooms)),

		// We save the lowercase name because world.CharacterData and world.RaceData use lowercase names for keys
		Race: strings.ToLower(character.Race.Name),
		Class: strings.ToLower(character.Class.Name),

		Experience: character.Experience,

		Health: character.Health,
		Mana: character.Mana,
		Conditions: make([]ConditionJson, 0, len(character.Conditions)),

		Inventory: make([]ItemJson, 0, len(character.Inventory.Items)),
		Equipment: make([]EquipmentSlotJson, 0, EQUIPMENT_SLOT_COUNT),
		SpellsKnown: world.SpellListToStringArray(character.SpellsKnown),
		SpellsPrepared: make([]string, 0, len(character.SpellsPrepared)),
		RecipesKnown: make([]string, 0, len(character.RecipesKnown)),
		KnownStances: make([]string, 0, len(character.KnownStances)),
		Stance: StanceToString(character.Stance),

		Wimpy: character.Wimpy,
	}

	// Job
	if character.Job != nil {
		characterJson.Job = strings.ToLower(character.Job.Name)
	} else {
		characterJson.Job = ""
	}

	// Conditions
	for index := range len(character.Conditions) {
		conditionJson := conditionToJson(&character.Conditions[index])
		characterJson.Conditions = append(characterJson.Conditions, conditionJson)
	}

	// Rooms discovered
	for index := range len(world.Rooms) {
		if bitset.Check(character.RoomsDiscovered, index) {
			characterJson.RoomsDiscovered = append(characterJson.RoomsDiscovered, world.Rooms[index].Position)
		}
	}

	// Inventory
	for index := range len(character.Inventory.Items) {
		characterJson.Inventory = append(characterJson.Inventory, itemToJson(&character.Inventory.Items[index]))
	}

	// Equipment
	for index := range EQUIPMENT_SLOT_COUNT {
		if !character.Equipment.IsSlotInUse[index] {
			continue
		}

		// A two-handed weapon marks the off hand as in use, but the item is saved with the main hand
		if index == EQUIPMENT_SLOT_OFF_HAND && character.Equipment.IsTwoHandedWeaponEquipped() {
			continue
		}

		characterJson.Equipment = append(characterJson.Equipment, EquipmentSlotJson {
			Slot: EquipmentSlot(index).String(),
			Item: itemToJson(&character.Equipment.SlotItem[index]),
		})
	}

	// Recipes
	for index := range len(character.RecipesKnown) {
		characterJson.RecipesKnown = append(characterJson.RecipesKnown, character.RecipesKnown[index].Name)
	}

	// Stances
	for index := range len(character.KnownStances) {
		characterJson.KnownStances = append(characterJson.KnownStances, StanceToString(character.KnownStances[index]))
	}

	return characterJson
}

func (world *World) characterFromJson(characterJson *CharacterJson) (*Character, error) {
	character := &Character{}

	character.PlayerKey = characterJson.PlayerKey
	character.Name = characterJson.Name

	// Room
	var exists bool
	character.Room, exists = world.RoomPositionToIndex[characterJson.Room]
	if !exists {
		return nil, fmt.Errorf("No room exists with position %s", characterJson.Room.String())
	}

	// Rooms discovered
	character.RoomsDiscovered = bitset.New(len(world.Rooms))
	for _, roomPosition := range characterJson.RoomsDiscovered {
		index, exists := world.RoomPositionToIndex[roomPosition]
		if !exists {
			return nil, fmt.Errorf("Character has discovered room with position %s, but no room at that position exists.", roomPosition.String())
		}

		bitset.Set(character.RoomsDiscovered, index, true)
	}

	// Race
	character.Race, exists = world.RaceData[characterJson.Race]
	if !exists {
		return nil, fmt.Errorf("Unrecognized race '%s'.", characterJson.Race)
	}

	// Class
	character.Class, exists = world.ClassData[characterJson.Class]
	if !exists {
		return nil, fmt.Errorf("Unrecognized class '%s'.", characterJson.Class)
	}

	// Job
	character.Job = nil
	if characterJson.Job != "" {
		character.Job, exists = world.JobData[characterJson.Job]
		if !exists {
			return nil, fmt.Errorf("Unrecognized job '%s'.", characterJson.Job)
		}
	}

	// Character level is cached on the Character struct but is not saved in Json
	// We re-calculate their level when we load their character file
	// If we change the level scaling, character levels will automatically update to match
	character.Level = LevelFromExpTotal(characterJson.ExpTotal)
	character.Experience = characterJson.Experience
	character.calculateAttributes()

	character.Health = characterJson.Health
	character.Mana = characterJson.Mana
	character.Wimpy = characterJson.Wimpy

	// Conditions
	character.Conditions = make([]Condition, 0, len(characterJson.Conditions))
	for index := range len(characterJson.Conditions) {
		condition, err := world.conditionFromJson(&characterJson.Conditions[index])
		if err != nil {
			return nil, err
		}

		character.Conditions = append(character.Conditions, condition)
	}

	// Inventory
	character.Inventory = NewInventory()
	for index := range characterJson.Inventory {
		item, err := world.itemFromJson(&characterJson.Inventory[index])
		if err != nil {
			return nil, err
		}

		character.Inventory.AddItem(item)
	}

	// Equipment
	character.Equipment = NewEquipment()
	for index := range characterJson.Equipment {
		equipmentSlotJson := &characterJson.Equipment[index]

		slot, ok := util.EnumFromString[EquipmentSlot](equipmentSlotJson.Slot, EQUIPMENT_SLOT_COUNT)
		if !ok {
			return nil, fmt.Errorf("Character has equipment in slot '%s' which does not exist.", equipmentSlotJson.Slot)
		}

		item, err := world.itemFromJson(&equipmentSlotJson.Item)
		if err != nil {
			return nil, err
		}

		_, wasEquipped := character.Equipment.Equip(slot, item)
		if !wasEquipped {
			return nil, fmt.Errorf("Character has item %s equipped in slot %s, but it cannot be equipped there.", item.Name, slot.String())
		}
	}

	// Spells
	var err error
	character.SpellsKnown, err = world.spellListFromStringArray(characterJson.SpellsKnown)
	if err != nil {
		return nil, err
	}
	character.SpellsPrepared, err = world.spellListFromStringArray(characterJson.SpellsPrepared)
	if err != nil {
		return nil, err
	}

	// Recipes
	character.RecipesKnown = make([]*Recipe, 0, max(1, len(characterJson.RecipesKnown)))
	for index := range len(characterJson.RecipesKnown) {
		recipeName := characterJson.RecipesKnown[index]
		recipe, exists := world.Recipes[recipeName]
		if !exists {
			return nil, fmt.Errorf("Character has recipe %s which does not exist.", recipeName)
		}

		character.RecipesKnown = append(character.RecipesKnown, recipe)
	}

	// Stances
	character.KnownStances = make([]Stance, 0, max(1, len(characterJson.KnownStances)))
	for index := range len(characterJson.KnownStances) {
		stanceName := characterJson.KnownStances[index]
		stance, ok := StanceFromString(stanceName)
		if !ok || stance == STANCE_NONE {
			return nil, fmt.Errorf("Character knows stance %s which does not exist.", stanceName)
		}

		character.LearnStance(stance)
	}

	// Current stance
	character.Stance = STANCE_NONE
	if characterJson.Stance != "" {
		stance, ok := StanceFromString(characterJson.Stance)
		if !ok {
			return nil, fmt.Errorf("Character is in stance %s which does not exist.", characterJson.Stance)
		}
		if stance != STANCE_NONE && !character.HasStance(stance) {
			return nil, fmt.Errorf("Character is in stance %s which they do not know.", characterJson.Stance)
		}
		character.Stance = stance
	}

	// Stats depend on attributes and equipment, so they are calculated once both are loaded
	character.calculateStats()

	return character, nil
}

func itemToJson(item *Item) ItemJson {
	itemJson := ItemJson {
		Name: item.Name,
		Amount: item.Amount,
		Durability: item.Durability,
		InfusionTemporaryUsesRemaining: item.InfusionTemporaryUsesRemaining,
		Infusions: [INFUSION_SLOT_COUNT]string { "", "" },
	}

	for index := range INFUSION_SLOT_COUNT {
		if item.Infusions[index] != nil {
			itemJson.Infusions[index] = item.Infusions[index].Name
		}
	}

	return itemJson
}

func (world *World) itemFromJson(itemJson *ItemJson) (Item, error) {
	itemType, exists := world.ItemTypes[itemJson.Name]
	if !exists {
		return Item{}, fmt.Errorf("Character has item %s which does not exist.", itemJson.Name)
	}

	infusions := [INFUSION_SLOT_COUNT]*Infusion { nil, nil }
	for index := range INFUSION_SLOT_COUNT {
		if itemJson.Infusions[index] != "" {
			infusion, exists := world.Infusions[itemJson.Infusions[index]]
			if !exists {
				return Item{}, fmt.Errorf("character has item with infusion '%s' which does not exist.", itemJson.Infusions[index])
			}

			infusions[index] = infusion
		}
	}

	return world.CreateItem(CreateItemParams {
		ItemType: itemType,
		Amount: itemJson.Amount,
		Durability: itemJson.Durability,
		InfusionTemporaryUsesRemaining: itemJson.InfusionTemporaryUsesRemaining,
		Infusions: infusions,
	}), nil
}

func conditionToJson(condition *Condition) ConditionJson {
	return ConditionJson {
		Type: condition.Type.Name,
		TimeToLive: condition.TimeToLive,
	}
}

func (world *World) conditionFromJson(conditionJson *ConditionJson) (Condition, error) {
	conditionType, exists := world.ConditionTypes[conditionJson.Type]
	if !exists {
		return Condition{}, fmt.Errorf("Character has condition %s which does not exist.", conditionJson.Type)
	}

	return Condition {
		Type: conditionType,
		TimeToLive: conditionJson.TimeToLive,
	}, nil
}
