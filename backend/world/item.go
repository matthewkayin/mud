package world

import (
	"fmt"
	"log"
	"github.com/mmcdole/lunar"
)

type ItemId uint64

type Item struct {
	// A unique ID for this item instance.
	// When a spell or item targets another item, they use this ID to refer to their target.
	Id ItemId
	*ItemType
	Amount int32
	Durability int32
}

type ItemLocation int
const (
	ITEM_LOCATION_INVENTORY ItemLocation = iota
	ITEM_LOCATION_EQUIPMENT
	ITEM_LOCATION_ROOM
	ITEM_LOCATION_CHEST
)

type ItemKind int
const (
	ITEM_KIND_CONSUMABLE = iota
	ITEM_KIND_MISC
	ITEM_KIND_EQUIPMENT_ONE_HANDED_SWORD
	ITEM_KIND_EQUIPMENT_ONE_HANDED_AXE
	ITEM_KIND_EQUIPMENT_ONE_HANDED_HAMMER
	ITEM_KIND_EQUIPMENT_ONE_HANDED_BASIC_WEAPON
	ITEM_KIND_EQUIPMENT_TWO_HANDED_SWORD
	ITEM_KIND_EQUIPMENT_TWO_HANDED_AXE
	ITEM_KIND_EQUIPMENT_TWO_HANDED_HAMMER
	ITEM_KIND_EQUIPMENT_TWO_HANDED_BASIC_WEAPON
	ITEM_KIND_EQUIPMENT_TWO_HANDED_BOW
	ITEM_KIND_EQUIPMENT_SHIELD
	ITEM_KIND_EQUIPMENT_OUTFIT_CLOTHING
	ITEM_KIND_EQUIPMENT_OUTFIT_LIGHT_ARMOR
	ITEM_KIND_EQUIPMENT_OUTFIT_HEAVY_ARMOR
	ITEM_KIND_EQUIPMENT_ACCESSORY
	ITEM_KIND_SPELLBOOK
	ITEM_KIND_SPELL_SCROLL
	ITEM_KIND_COUNT
)

func (location ItemLocation) String() string {
	switch location {
		case ITEM_LOCATION_INVENTORY:
			return "Inventory"
		case ITEM_LOCATION_EQUIPMENT:
			return "Equipment"
		case ITEM_LOCATION_ROOM:
			return "Room"
		case ITEM_LOCATION_CHEST:
			return "Chest"
		default:
			panic(fmt.Sprintf("Item location %d not handled.", location))
	}
}

func (kind ItemKind) String() string {
	switch kind {
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_SWORD:
		return "Sword (One-Handed)"
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_AXE:
		return "Axe (One-Handed)"
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_HAMMER:
		return "Hammer (One-Handed)"
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_BASIC_WEAPON:
		return "Basic Weapon (One-Handed)"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_SWORD:
		return "Sword (Two-Handed)"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_AXE:
		return "Axe (Two-Handed)"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_HAMMER:
		return "Hammer (Two-Handed)"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_BASIC_WEAPON:
		return "Basic Weapon (Two-Handed)"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_BOW:
		return "Bow"
	case ITEM_KIND_EQUIPMENT_SHIELD:
		return "Shield"
	case ITEM_KIND_EQUIPMENT_OUTFIT_CLOTHING:
		return "Clothing"
	case ITEM_KIND_EQUIPMENT_OUTFIT_LIGHT_ARMOR:
		return "Light Armor"
	case ITEM_KIND_EQUIPMENT_OUTFIT_HEAVY_ARMOR:
		return "Heavy Armor"
	case ITEM_KIND_EQUIPMENT_ACCESSORY:
		return "Accessory"
	case ITEM_KIND_SPELLBOOK:
		return "Spellbook"
	case ITEM_KIND_SPELL_SCROLL:
		return "Spell Scroll"
	case ITEM_KIND_CONSUMABLE:
		return "Consumable"
	case ITEM_KIND_MISC:
		return "Misc"
	default:
		log.Printf("Item kind %d not handled", kind)
		return ""
	}
}

func (kind ItemKind) toScriptEnum() string {
	switch kind {
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_SWORD:
		return "ONE_HANDED_SWORD"
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_AXE:
		return "ONE_HANDED_AXE"
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_HAMMER:
		return "ONE_HANDED_HAMMER"
	case ITEM_KIND_EQUIPMENT_ONE_HANDED_BASIC_WEAPON:
		return "ONE_HANDED_BASIC_WEAPON"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_SWORD:
		return "TWO_HANDED_SWORD"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_AXE:
		return "TWO_HANDED_AXE"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_HAMMER:
		return "TWO_HANDED_HAMMER"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_BASIC_WEAPON:
		return "TWO_HANDED_BASIC_WEAPON"
	case ITEM_KIND_EQUIPMENT_TWO_HANDED_BOW:
		return "BOW"
	case ITEM_KIND_EQUIPMENT_SHIELD:
		return "SHIELD"
	case ITEM_KIND_EQUIPMENT_OUTFIT_CLOTHING:
		return "CLOTHING"
	case ITEM_KIND_EQUIPMENT_OUTFIT_LIGHT_ARMOR:
		return "LIGHT_ARMOR"
	case ITEM_KIND_EQUIPMENT_OUTFIT_HEAVY_ARMOR:
		return "HEAVY_ARMOR"
	case ITEM_KIND_EQUIPMENT_ACCESSORY:
		return "ACCESSORY"
	case ITEM_KIND_SPELLBOOK:
		return "SPELLBOOK"
	case ITEM_KIND_SPELL_SCROLL:
		return "SPELL_SCROLL"
	case ITEM_KIND_CONSUMABLE:
		return "CONSUMABLE"
	case ITEM_KIND_MISC:
		return "MISC"
	default:
		panic(fmt.Sprintf("Item kind %d not handled", kind))
	}
}

type ItemType struct {
	Name string
	Description string

	Kind ItemKind
	Price int32
	size int32
	// Character level needed to equip or use the item. 0 means none. Spellbooks use their spell's
	RequiredLevel int32
	Data any
}

type ItemDataConsumable struct {
	TargetType TargetType
	ValidateTarget *lua.Function
	onUse *lua.Function
}

type ItemDataEquipment struct {
	maxDurability int32
	reinforcedPrefix string

	// Weapon-only stats
	damage int32
	penetration int32

	stats StatBlock
	immunities []*ConditionType
}

type ItemDataSpellbook struct {
	Spell *Spell
}

// A single-use item that casts its spell when used
type ItemDataSpellScroll struct {
	Spell *Spell
}

type CreateItemParams struct {
	ItemType *ItemType
	Amount int32
	DurabilityPercent int32
	Durability int32
}

// Creates a new item and assigns it a unique ID. All Item instances should be created this way
// When specifying the item's durability, you should use the durability field or the durabilityPercent field, not both
func (world *World) CreateItem(params CreateItemParams) Item {
	itemId := world.NextItemId
	world.NextItemId++

	durability := params.Durability
	if durability == 0 && params.DurabilityPercent != 0 {
		durability = (params.DurabilityPercent * params.ItemType.MaxDurability()) / 100
	}

	return Item {
		Id: itemId,
		ItemType: params.ItemType,
		Amount: params.Amount,
		Durability: durability,
	}
}

func (item *Item) NameWithCondition() string {
	maxDurability := item.MaxDurability()
	if maxDurability == 0 {
		return item.Name
	}

	if item.Durability < maxDurability / 2 {
		return "Damaged " + item.Name
	}

	reinforcedPrefix, hasReinforcedPrefix := item.GetReinforcedPrefix()
	if item.Durability > maxDurability && hasReinforcedPrefix {
		return reinforcedPrefix + " " + item.Name
	}

	return item.Name
}

func (item *Item) NameWithAmount() string {
	if item.Amount == 1 {
		return item.NameWithCondition()
	}
	return fmt.Sprintf("%d %s", item.Amount, item.NameWithCondition())
}

// Durability is deliberately not shown. Players only see an item's condition through NameWithCondition
func (item *Item) DescribeToPlayer(world *World, playerKey string) {
	world.MessagePlayer(playerKey, fmt.Sprintf("<g>%s</g> (%s).", item.NameWithAmount(), item.Kind.String()))
	world.MessagePlayer(playerKey, item.Description)

	requiredLevel := item.LevelRequirement()
	if requiredLevel > 0 {
		world.MessagePlayer(playerKey, fmt.Sprintf("Requires level %d.", requiredLevel))
	}

	if item.IsEquipment() {
		data := item.Data.(ItemDataEquipment)
		if item.IsWeapon() {
			world.MessagePlayer(playerKey, fmt.Sprintf("Damage: %d | Penetration: %d", data.damage, data.penetration))
		}
		for _, line := range data.stats.ToStringArray(true) {
			world.MessagePlayer(playerKey, line)
		}
	}
}

// The character level needed to equip, use or learn from the item. 0 means none
func (itemType *ItemType) LevelRequirement() int32 {
	if itemType.Kind == ITEM_KIND_SPELLBOOK {
		return itemType.Data.(ItemDataSpellbook).Spell.RequiredLevel
	}
	return itemType.RequiredLevel
}

func (item *Item) Size() int32 {
	return item.size * item.Amount
}

func (itemType *ItemType) UnitSize() int32 {
	return itemType.size
}

func (itemType *ItemType) CanStack() bool {
	switch itemType.Kind {
		case ITEM_KIND_CONSUMABLE,
		  ITEM_KIND_SPELL_SCROLL,
		  ITEM_KIND_MISC:
			return true
		default:
			return false
	}
}

func (itemType *ItemType) IsEquipment() bool {
	switch itemType.Kind {
		case ITEM_KIND_EQUIPMENT_ONE_HANDED_SWORD,
		ITEM_KIND_EQUIPMENT_ONE_HANDED_AXE,
		ITEM_KIND_EQUIPMENT_ONE_HANDED_HAMMER,
		ITEM_KIND_EQUIPMENT_ONE_HANDED_BASIC_WEAPON,
		ITEM_KIND_EQUIPMENT_TWO_HANDED_SWORD,
		ITEM_KIND_EQUIPMENT_TWO_HANDED_AXE,
		ITEM_KIND_EQUIPMENT_TWO_HANDED_HAMMER,
		ITEM_KIND_EQUIPMENT_TWO_HANDED_BASIC_WEAPON,
		ITEM_KIND_EQUIPMENT_TWO_HANDED_BOW,
		ITEM_KIND_EQUIPMENT_OUTFIT_CLOTHING,
		ITEM_KIND_EQUIPMENT_OUTFIT_LIGHT_ARMOR,
		ITEM_KIND_EQUIPMENT_OUTFIT_HEAVY_ARMOR,
		ITEM_KIND_EQUIPMENT_SHIELD,
		ITEM_KIND_EQUIPMENT_ACCESSORY:
			return true
		default:
			return false
	}
}

func (itemType *ItemType) IsWeapon() bool {
	return itemType.IsOneHandedWeapon() || itemType.IsTwoHandedWeapon()
}

func (itemType *ItemType) IsOneHandedWeapon() bool {
	switch itemType.Kind {
	 	case ITEM_KIND_EQUIPMENT_ONE_HANDED_SWORD,
	   		 ITEM_KIND_EQUIPMENT_ONE_HANDED_AXE,
			 ITEM_KIND_EQUIPMENT_ONE_HANDED_HAMMER,
			 ITEM_KIND_EQUIPMENT_ONE_HANDED_BASIC_WEAPON:
			 return true
		default:
			 return false
	}
}

func (itemType *ItemType) IsTwoHandedWeapon() bool {
	switch itemType.Kind {
	 	case ITEM_KIND_EQUIPMENT_TWO_HANDED_SWORD,
	   		 ITEM_KIND_EQUIPMENT_TWO_HANDED_AXE,
			 ITEM_KIND_EQUIPMENT_TWO_HANDED_HAMMER,
			 ITEM_KIND_EQUIPMENT_TWO_HANDED_BASIC_WEAPON,
			 ITEM_KIND_EQUIPMENT_TWO_HANDED_BOW:
			 return true
		default:
			 return false
	}
}

func (itemType *ItemType) IsOutfit() bool {
	switch itemType.Kind {
	 	case ITEM_KIND_EQUIPMENT_OUTFIT_CLOTHING,
	   		 ITEM_KIND_EQUIPMENT_OUTFIT_LIGHT_ARMOR,
			 ITEM_KIND_EQUIPMENT_OUTFIT_HEAVY_ARMOR:
			 return true
		default:
			 return false
	}
}

func (itemType *ItemType) IsShield() bool {
	switch itemType.Kind {
		case ITEM_KIND_EQUIPMENT_SHIELD:
			return true
		default:
			return false
	}
}

func (itemType *ItemType) IsAccessory() bool {
	switch itemType.Kind {
		case ITEM_KIND_EQUIPMENT_ACCESSORY:
			return true
		default:
			return false
	}
}

// Returns the skill which items of this kind require, and whether the kind has a skill requirement
func (kind ItemKind) requiredSkill() (Skill, bool) {
	switch kind {
		case ITEM_KIND_EQUIPMENT_ONE_HANDED_SWORD,
			 ITEM_KIND_EQUIPMENT_TWO_HANDED_SWORD:
			return SKILL_SWORDS, true
		case ITEM_KIND_EQUIPMENT_ONE_HANDED_AXE,
			 ITEM_KIND_EQUIPMENT_TWO_HANDED_AXE:
			return SKILL_AXES, true
		case ITEM_KIND_EQUIPMENT_ONE_HANDED_HAMMER,
			 ITEM_KIND_EQUIPMENT_TWO_HANDED_HAMMER:
			return SKILL_HAMMERS, true
		case ITEM_KIND_EQUIPMENT_TWO_HANDED_BOW:
			return SKILL_BOWS, true
		case ITEM_KIND_EQUIPMENT_OUTFIT_LIGHT_ARMOR:
			return SKILL_LIGHT_ARMOR, true
		case ITEM_KIND_EQUIPMENT_OUTFIT_HEAVY_ARMOR:
			return SKILL_HEAVY_ARMOR, true
		case ITEM_KIND_EQUIPMENT_SHIELD:
			return SKILL_SHIELDS, true
		default:
			return 0, false
	}
}

func (itemType *ItemType) EquipmentSlotForItem() (EquipmentSlot, bool) {
	if itemType.IsWeapon() {
		return EQUIPMENT_SLOT_MAIN_HAND, true
	} else if itemType.IsShield() {
		return EQUIPMENT_SLOT_OFF_HAND, true
	} else if itemType.IsOutfit() {
		return EQUIPMENT_SLOT_OUTFIT, true
	} else if itemType.IsAccessory() {
		return EQUIPMENT_SLOT_ACCESSORY, true
	} else {
		return EQUIPMENT_SLOT_COUNT, false
	}
}

// Returns 0 for item types which have no durability
func (itemType *ItemType) MaxDurability() int32 {
	if itemType.IsEquipment() {
		return itemType.Data.(ItemDataEquipment).maxDurability
	}

	return 0
}

// Returns the prefix shown on an item whose durability is above its max durability
func (itemType *ItemType) GetReinforcedPrefix() (string, bool) {
	if itemType.IsEquipment() {
		return itemType.Data.(ItemDataEquipment).reinforcedPrefix, true
	}

	return "", false
}
