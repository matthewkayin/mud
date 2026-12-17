package world

import (
	"fmt"
	"log"
	"strings"
	"slices"
	"mud/util"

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
	InfusionTemporaryUsesRemaining int32
	Infusions [INFUSION_SLOT_COUNT]*Infusion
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
	ITEM_KIND_SWORD_1H
	ITEM_KIND_SWORD_2H
	ITEM_KIND_AXE_1H
	ITEM_KIND_AXE_2H
	ITEM_KIND_HAMMER_1H
	ITEM_KIND_HAMMER_2H
	ITEM_KIND_SIMPLE_WEAPON_1H
	ITEM_KIND_SIMPLE_WEAPON_2H
	ITEM_KIND_BOW
	ITEM_KIND_SHIELD
	ITEM_KIND_CLOTHING
	ITEM_KIND_LIGHT_ARMOR
	ITEM_KIND_HEAVY_ARMOR
	ITEM_KIND_ACCESSORY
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
	case ITEM_KIND_SWORD_1H:
		return "Sword (One-Handed)"
	case ITEM_KIND_SWORD_2H:
		return "Sword (Two-Handed)"
	case ITEM_KIND_AXE_1H:
		return "Axe (One-Handed)"
	case ITEM_KIND_AXE_2H:
		return "Axe (Two-Handed)"
	case ITEM_KIND_HAMMER_1H:
		return "Hammer (One-Handed)"
	case ITEM_KIND_HAMMER_2H:
		return "Hammer (Two-Handed)"
	case ITEM_KIND_SIMPLE_WEAPON_1H:
		return "Simple Weapon (One-Handed)"
	case ITEM_KIND_SIMPLE_WEAPON_2H:
		return "Simple Weapon (Two-Handed)"
	case ITEM_KIND_BOW:
		return "Bow"
	case ITEM_KIND_SHIELD:
		return "Shield"
	case ITEM_KIND_CLOTHING:
		return "Clothing"
	case ITEM_KIND_LIGHT_ARMOR:
		return "Light Armor"
	case ITEM_KIND_HEAVY_ARMOR:
		return "Heavy Armor"
	case ITEM_KIND_ACCESSORY:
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
	case ITEM_KIND_SWORD_1H:
		return "SWORD_1H"
	case ITEM_KIND_SWORD_2H:
		return "SWORD_2H"
	case ITEM_KIND_AXE_1H:
		return "AXE_1H"
	case ITEM_KIND_AXE_2H:
		return "AXE_2H"
	case ITEM_KIND_HAMMER_1H:
		return "HAMMER_1H"
	case ITEM_KIND_HAMMER_2H:
		return "HAMMER_2H"
	case ITEM_KIND_SIMPLE_WEAPON_1H:
		return "SIMPLE_WEAPON_1H"
	case ITEM_KIND_SIMPLE_WEAPON_2H:
		return "SIMPLE_WEAPON_2H"
	case ITEM_KIND_BOW:
		return "BOW"
	case ITEM_KIND_SHIELD:
		return "SHIELD"
	case ITEM_KIND_CLOTHING:
		return "CLOTHING"
	case ITEM_KIND_LIGHT_ARMOR:
		return "LIGHT_ARMOR"
	case ITEM_KIND_HEAVY_ARMOR:
		return "HEAVY_ARMOR"
	case ITEM_KIND_ACCESSORY:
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
	requiredLevel int32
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
	// Percent of damage dealt on a crit: 100 is normal, 200 is double
	criticalMultiplier int32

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
	InfusionTemporaryUsesRemaining int32
	Infusions [INFUSION_SLOT_COUNT]*Infusion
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
		InfusionTemporaryUsesRemaining: params.InfusionTemporaryUsesRemaining,
		Infusions: params.Infusions,
	}
}

// The item's name with its durability prefix ("Damaged" or its reinforced prefix), followed by the names of its
// infusions in parentheses, in slot order, such as "Damaged Iron Sword (Venom, Keen)"
func (item *Item) NameWithCondition() string {
	infusionNames := make([]string, 0, INFUSION_SLOT_COUNT)
	for index := range INFUSION_SLOT_COUNT {
		if item.Infusions[index] != nil {
			infusionNames = append(infusionNames, item.Infusions[index].Name)
		}
	}

	name := item.nameWithDurabilityPrefix()
	if len(infusionNames) == 0 {
		return name
	}
	return fmt.Sprintf("%s (%s)", name, strings.Join(infusionNames, ", "))
}

func (item *Item) nameWithDurabilityPrefix() string {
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
// The crit damage multiplier, rounded down to one decimal: 100 is "1.0", 121 is "1.2", 200 is "2.0"
func CriticalModifierString(criticalMultiplier int32) string {
	return fmt.Sprintf("%d.%d", criticalMultiplier / 100, (criticalMultiplier % 100) / 10)
}

func (item *Item) DescribeToPlayer(world *World, playerKey string) {
	world.MessagePlayer(playerKey, fmt.Sprintf("<g>%s</g> (%s).", item.NameWithAmount(), item.Kind.String()))
	world.MessagePlayer(playerKey, item.Description)

	requiredLevel := item.LevelRequirement()
	if requiredLevel > 0 {
		world.MessagePlayer(playerKey, fmt.Sprintf("Requires level %d.", requiredLevel))
	}

	if item.IsEquipment() {
		data := item.Data.(ItemDataEquipment)
		// Weapon stats
		if item.IsWeapon() {
			world.MessagePlayer(playerKey, fmt.Sprintf("Damage: %d | Penetration: %d | Critical Modifier: %s",
				data.damage, data.penetration, CriticalModifierString(data.criticalMultiplier)))
		}

		// Stat bonuses
		for _, line := range data.stats.ToStringArray(true) {
			world.MessagePlayer(playerKey, line)
		}

		// Immunities
		if len(data.immunities) > 0 {
			immunityNames := make([]string, 0, len(data.immunities))
			for index := range len(data.immunities) {
				immunityNames = append(immunityNames, data.immunities[index].Name)
			}
			world.MessagePlayer(playerKey, fmt.Sprintf("Grants immunity to %s.", util.CombineNames(immunityNames)))
		}

		// Infusions
		for index := range INFUSION_SLOT_COUNT {
			slot := InfusionSlot(index)
			infusion := item.Infusions[slot]
			if infusion == nil {
				continue
			}

			world.MessagePlayer(playerKey, "\n")
			if slot == INFUSION_SLOT_TEMPORARY {
				world.MessagePlayer(playerKey, fmt.Sprintf("Infusion: %s (%d uses remaining)", infusion.Name, item.InfusionTemporaryUsesRemaining))
			} else {
				world.MessagePlayer(playerKey, fmt.Sprintf("Enchantment: %s", infusion.Name))
			}
			for effectIndex := range len(infusion.Effects) {
				effect := &infusion.Effects[effectIndex]
				for _, line := range effect.Description() {
					world.MessagePlayer(playerKey, fmt.Sprintf("  %s", line))
				}
			}
		}
	}
}

func (itemType *ItemType) LevelRequirement() int32 {
	switch itemType.Kind {
		case ITEM_KIND_SPELLBOOK:
			return itemType.Data.(ItemDataSpellbook).Spell.RequiredLevel
		case ITEM_KIND_SPELL_SCROLL:
			return itemType.Data.(ItemDataSpellScroll).Spell.RequiredLevel
		default:
			return itemType.requiredLevel
	}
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

func (kind ItemKind) IsEquipment() bool {
	switch kind {
		case ITEM_KIND_SWORD_1H,
		ITEM_KIND_SWORD_2H,
		ITEM_KIND_AXE_1H,
		ITEM_KIND_AXE_2H,
		ITEM_KIND_HAMMER_1H,
		ITEM_KIND_HAMMER_2H,
		ITEM_KIND_SIMPLE_WEAPON_1H,
		ITEM_KIND_SIMPLE_WEAPON_2H,
		ITEM_KIND_BOW,
		ITEM_KIND_SHIELD,
		ITEM_KIND_CLOTHING,
		ITEM_KIND_LIGHT_ARMOR,
		ITEM_KIND_HEAVY_ARMOR,
		ITEM_KIND_ACCESSORY:
			return true
		default:
			return false
	}
}

func (kind ItemKind) IsOneHandedWeapon() bool {
	switch kind {
	 	case ITEM_KIND_SWORD_1H,
	   		 ITEM_KIND_AXE_1H,
			 ITEM_KIND_HAMMER_1H,
			 ITEM_KIND_SIMPLE_WEAPON_1H:
			 return true
		default:
			 return false
	}
}

func (kind ItemKind) IsTwoHandedWeapon() bool {
	switch kind {
	 	case ITEM_KIND_SWORD_2H,
	   		 ITEM_KIND_AXE_2H,
			 ITEM_KIND_HAMMER_2H,
			 ITEM_KIND_SIMPLE_WEAPON_2H,
			 ITEM_KIND_BOW:
			 return true
		default:
			 return false
	}
}

func (kind ItemKind) IsWeapon() bool {
	return kind.IsOneHandedWeapon() || kind.IsTwoHandedWeapon()
}

func (kind ItemKind) IsOutfit() bool {
	switch kind {
	 	case ITEM_KIND_CLOTHING,
	   		 ITEM_KIND_LIGHT_ARMOR,
			 ITEM_KIND_HEAVY_ARMOR:
			 return true
		default:
			 return false
	}
}

func (itemType *ItemType) IsEquipment() bool {
	return itemType.Kind.IsEquipment()
}

func (itemType *ItemType) IsWeapon() bool {
	return itemType.IsOneHandedWeapon() || itemType.IsTwoHandedWeapon()
}

func (itemType *ItemType) IsOneHandedWeapon() bool {
	return itemType.Kind.IsOneHandedWeapon()
}

func (itemType *ItemType) IsTwoHandedWeapon() bool {
	return itemType.Kind.IsTwoHandedWeapon()
}

func (itemType *ItemType) IsOutfit() bool {
	return itemType.Kind.IsOutfit()
}

func (itemType *ItemType) IsShield() bool {
	switch itemType.Kind {
		case ITEM_KIND_SHIELD:
			return true
		default:
			return false
	}
}

func (itemType *ItemType) IsAccessory() bool {
	switch itemType.Kind {
		case ITEM_KIND_ACCESSORY:
			return true
		default:
			return false
	}
}

// Returns the skill which items of this kind require, and whether the kind has a skill requirement
func (kind ItemKind) requiredSkill() (Skill, bool) {
	switch kind {
		case ITEM_KIND_SWORD_1H,
			 ITEM_KIND_SWORD_2H:
			return SKILL_SWORDS, true
		case ITEM_KIND_AXE_1H,
			 ITEM_KIND_AXE_2H:
			return SKILL_AXES, true
		case ITEM_KIND_HAMMER_1H,
			 ITEM_KIND_HAMMER_2H:
			return SKILL_HAMMERS, true
		case ITEM_KIND_BOW:
			return SKILL_BOWS, true
		case ITEM_KIND_LIGHT_ARMOR:
			return SKILL_LIGHT_ARMOR, true
		case ITEM_KIND_HEAVY_ARMOR:
			return SKILL_HEAVY_ARMOR, true
		case ITEM_KIND_SHIELD:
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

func (item *Item) getStatBonuses() StatBlock {
	if !item.IsEquipment() {
		return StatBlock{}
	}

	equipmentData := item.Data.(ItemDataEquipment)
	stats := equipmentData.stats

	for slotIndex := range INFUSION_SLOT_COUNT {
		infusion := item.Infusions[slotIndex]
		if infusion == nil {
			continue
		}

		for effectIndex := range len(infusion.Effects) {
			effect := &infusion.Effects[effectIndex]
			if effect.Type == INFUSION_EFFECT_TYPE_STAT_CHANGE {
				stats = stats.Add(effect.value.(StatBlock))
			}
		}
	}

	return stats
}

// The stat bonuses of the equipment's own data, as ToBonusStrings entries, without the effects of its infusions
// Returns an empty list for items that aren't equipment
func (item *Item) BaseStatBonuses() []string {
	if !item.IsEquipment() {
		return []string{}
	}

	stats := item.Data.(ItemDataEquipment).stats
	return stats.ToBonusStrings()
}

func (item *Item) acceptsInfusion(infusion *Infusion) bool {
	return slices.Contains(infusion.CompatibleItemKinds, item.Kind)
}
