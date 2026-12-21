package world

import (
	"fmt"
	"log"
	"mud/bitset"
	"mud/util"
	"strings"
	"slices"

	"github.com/mmcdole/lunar"
)

// Escape chance starts at 1.0, meaning you have full escape chance
// Every escape attempt, whether it passes or fails, drops your escape chance to 0.0
// It recovers a little each tick. At a rate of 0.1, it is full again after 10 ticks (30s)
const MOB_ESCAPE_CHANCE_MAX float32 = 1.0
const MOB_ESCAPE_CHANCE_RECOVERY_RATE float32 = 0.1

const MOB_ALERTNESS_MAX float32 = 1.0
const MOB_ALERTNESS_COOLDOWN_RATE float32 = 0.05

const MOB_TAUNT_COOLDOWN_MAX float32 = 1.0
const MOB_TAUNT_COOLDOWN_RATE float32 = 0.1

// Each point of deflection above the attack's penetration adds this much percent chance to deflect
const MOB_DEFLECTION_PER_POINT = 5

const MOB_BOW_CHARGE_DURATION = 2

type MobFlag uint32
const (
	MOB_FLAG_HIDDEN MobFlag = 1 << iota
)

type MobMode int
const (
	MOB_MODE_IDLE MobMode = iota
	MOB_MODE_ATTACK
	MOB_MODE_CAST
	MOB_MODE_USE_ITEM
	MOB_MODE_TAUNT
)

// Target

type MobTargetType int
const (
	MOB_TARGET_NONE MobTargetType = iota
	MOB_TARGET_MOB
	MOB_TARGET_ITEM
	MOB_TARGET_ARGUMENT
)

type MobTarget struct {
	Type MobTargetType
	Value any
}

type MobValidateTargetParams struct {
	Hook *lua.Function
	Target MobTarget
	Noun string
	Verb string
	Name string
}

type MobOnUseOrCastParams struct {
	targetType TargetType
	hook *lua.Function
	validateTarget *lua.Function
	noun string
	verb string
	name string
}

type MobAttack struct {
	damage int32
	penetration int32
	// Percent of extra damage on a crit: 0 is none, 100 is double
	criticalMultiplier int32

	// Set for attacks made with an equipped weapon, so that the weapon can lose durability
	hasWeaponSlot bool
	weaponSlot EquipmentSlot

	infusions [INFUSION_SLOT_COUNT]*Infusion
}

type Mob struct {
	// Exactly one of these is set
	Character *Character
	Npc *Npc

	Handle MobHandle

	*MobData

	Mode MobMode
	Target MobTarget
	flags MobFlag

	// Created on first use by getLuaHandle so that each mob has one handle userdata
	luaHandle *lua.UserData

	// The item that MOB_MODE_USE_ITEM will use
	itemToUse ItemId

	// MOB_MODE_CAST state
	spellToCast *Spell

	// Used by both Spell charge and bow charge
	chargeTimer int

	// Set when an action is queued and cleared on the mob's turn (Mob.update)
	HasPendingAction bool

	escapeChance float32
	alertness float32
	tauntCooldown float32
}

func NewCharacterMob(character *Character) Mob {
	mob := newMob(&character.MobData)
	mob.Character = character
	return mob
}

func NewNpcMob(npc *Npc) Mob {
	mob := newMob(&npc.MobData)
	mob.Npc = npc
	return mob
}

func newMob(mobData *MobData) Mob {
	return Mob {
		MobData: mobData,

		Mode: MOB_MODE_IDLE,
		Target: MobTarget {
			Type: MOB_TARGET_NONE,
			Value: nil,
		},
		HasPendingAction: false,

		escapeChance: MOB_ESCAPE_CHANCE_MAX,
	}
}

// Owner
// These functions hide whether the mob is a character or an NPC

func (mob *Mob) IsPlayer() bool {
	return mob.Character != nil
}

func (mob *Mob) IsNpc() bool {
	return mob.Npc != nil
}

func (mob *Mob) IsMerchant() bool {
	if !mob.IsNpc() {
		return false
	}
	return len(mob.Npc.data.wares) != 0
}

func (mob *Mob) IsEvil() bool {
	if mob.IsPlayer() {
		return false
	}
	return mob.Npc.disposition != NPC_DISPOSITION_FRIENDLY
}

// Sends a message to the mob's player. Does nothing for NPCs
func (mob *Mob) Message(world *World, message string) {
	if mob.Character == nil {
		return
	}
	world.MessagePlayer(mob.Character.PlayerKey, message)
}

func (mob *Mob) DescribeToPlayer(world *World, playerKey string) {
	if mob.IsPlayer() {
		mob.Character.DescribeToPlayer(world, playerKey)
	} else {
		mob.Npc.DescribeToPlayer(world, playerKey)
	}

	world.MessagePlayer(playerKey, fmt.Sprintf("%s is %s.", mob.Name, strings.ToLower(mob.Condition().String())))
	if len(mob.Conditions) != 0 {
		conditionNames := make([]string, 0, len(mob.Conditions))
		for index := range len(mob.Conditions) {
			conditionNames = append(conditionNames, mob.Conditions[index].Type.Name)
		}
		world.MessagePlayer(playerKey, fmt.Sprintf("Their conditions are: %s.", util.CombineNames(conditionNames)))
	}
}

// SECONDARY STATS

// Stats live on MobData. Characters calculate them from their attributes and gear, NPCs copy them from their data on spawn
func (mob *Mob) Stat(stat Stat) int32 {
	return mob.Stats.Values[stat]
}

func (mob *Mob) calculateStats() {
	if mob.IsPlayer() {
		mob.Character.calculateStats()
		return
	}

	mob.Npc.calculateStats()
}

func (mob *Mob) InventoryCapacity() int32 {
	if mob.IsPlayer() {
		return mob.Character.InventoryCapacity()
	}
	return mob.Npc.InventoryCapacity()
}

func (mob *Mob) GetAttacks() []MobAttack {
	if mob.IsPlayer() {
		return mob.Character.GetAttacks()
	}
	return mob.Npc.GetAttacks()
}

func (mob *Mob) Wares() []*ItemType {
	if !mob.IsMerchant() {
		log.Printf("warn: called Wares() on non-merchant mob %s.", mob.Name)
		return []*ItemType {}
	}

	return mob.Npc.data.wares
}

func (mob *Mob) isDead() bool {
	return mob.Health <= 0
}

// Returns true if mob is an NPC that wants to fight the other mob
func (mob *Mob) isHostileTo(other *Mob) bool {
	if mob.Handle == other.Handle || mob.isDead() || other.isDead() {
		return false
	}
	if !mob.CanSee(other) {
		return false
	}
	if !mob.IsNpc() {
		return false
	}
	otherIsFriendlySummon := other.IsNpc() && other.Npc.isFriendlySummon()
	if mob.Npc.disposition == NPC_DISPOSITION_HOSTILE && (other.IsPlayer() || otherIsFriendlySummon) {
		return true
	}
	// Friendly summons fight hostile NPCs on sight
	if mob.Npc.isFriendlySummon() && other.IsNpc() && other.Npc.disposition == NPC_DISPOSITION_HOSTILE {
		return true
	}
	return mob.Npc.getThreat(other.Handle) > 0
}

// Returns true if any mob in the room is an enemy of this mob, or this mob is an enemy of any mob in the room
func (mob *Mob) IsInCombat(world *World) bool {
	room := &world.Rooms[mob.Room]
	for _, occupantHandle := range room.Occupants {
		occupant := world.Mobs.Get(occupantHandle)
		if occupant.isHostileTo(mob) || mob.isHostileTo(occupant) {
			return true
		}
	}

	return false
}

// Set Mode

// Silently resets the mob to idle. Use Stop instead when the mob chose to cancel its action
func (mob *Mob) SetModeIdle() {
	mob.Mode = MOB_MODE_IDLE
	mob.Target = MobTarget {
		Type: MOB_TARGET_NONE,
		Value: nil,
	}
	mob.HasPendingAction = false
	mob.chargeTimer = 0
}

// Cancels the mob's current action, announcing the cancellation if the action was in progress
func (mob *Mob) Stop(world *World) {
	mob.announceActionCancelled(world)
	mob.SetModeIdle()
}

func (mob *Mob) SetModeAttack(world *World, targetHandle MobHandle) {
	mob.beginAction(world, MOB_MODE_ATTACK, MobTarget {
		Type: MOB_TARGET_MOB,
		Value: targetHandle,
	})
	if mob.isWieldingBow() {
		mob.chargeTimer = MOB_BOW_CHARGE_DURATION
	}
}

func (mob *Mob) SetModeCast(world *World, spellToCast *Spell, target MobTarget) {
	mob.beginAction(world, MOB_MODE_CAST, target)
	mob.spellToCast = spellToCast
	mob.chargeTimer = int(spellToCast.CastTime)
}

func (mob *Mob) SetModeUseItem(world *World, itemToUse ItemId, target MobTarget) {
	mob.beginAction(world, MOB_MODE_USE_ITEM, target)
	mob.itemToUse = itemToUse
}

func (mob *Mob) SetModeTaunt(world *World, targetHandle MobHandle) {
	mob.beginAction(world, MOB_MODE_TAUNT, MobTarget {
		Type: MOB_TARGET_MOB,
		Value: targetHandle,
	})
}

// Every mode the mob chooses to start (attack, cast, use item) must be set through here,
// so that replacing an in-progress action always announces its cancellation
func (mob *Mob) beginAction(world *World, mode MobMode, target MobTarget) {
	mob.announceActionCancelled(world)
	mob.Mode = mode
	mob.Target = target
	mob.HasPendingAction = true
	mob.chargeTimer = 0
}

// Announces that the mob cancelled its current action. Says nothing if the action hasn't started yet,
// if its target is gone (dead or left the room), or if the action is an item use
func (mob *Mob) announceActionCancelled(world *World) {
	if mob.HasPendingAction {
		return
	}
	if !mob.isTargetValid(world) {
		return
	}

	switch mob.Mode {
		case MOB_MODE_ATTACK: {
			targetMob := world.Mobs.Get(mob.Target.Value.(MobHandle))
			world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> stopped attacking <y>%s</y>.", mob.Name, targetMob.Name))
		}

		case MOB_MODE_CAST: {
			world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> cancelled their spell.", mob.Name))
		}
	}
}

func (mob *Mob) IsAttacking(targetHandle MobHandle) bool {
	if mob.Mode != MOB_MODE_ATTACK || mob.Target.Type != MOB_TARGET_MOB {
		return false
	}
	return mob.Target.Value.(MobHandle) == targetHandle
}

func (mob *Mob) isWieldingBow() bool {
	if mob.Character == nil {
		return false
	}
	weapon := mob.Character.Equipment.Get(EQUIPMENT_SLOT_MAIN_HAND)
	return weapon != nil && weapon.Kind == ITEM_KIND_BOW
}

// Behavior

func (mob *Mob) CanWalk(world *World, direction Direction) (bool, string) {
	room := &world.Rooms[mob.Room]
	exitIndex := room.Exits[direction]
	if exitIndex == ROOM_NONE {
		return false, "There is no exit in that direction."
	}

	// TODO: return false if the exit is blocked by a lock or a troll

	return true, ""
}

// Moves the mob through the exit in that direction, rolling to escape if in combat. False if it didn't move
func (mob *Mob) Walk(world *World, direction Direction) bool {
	// Get new room index
	room := &world.Rooms[mob.Room]
	newRoomIndex := room.Exits[direction]

	// Roll to escape (players only)
	if mob.IsPlayer() && mob.IsInCombat(world) {
		escaped, blocker := mob.RollEscape(world)
		if !escaped {
			message := fmt.Sprintf("<y>%s</y> tried to escape, but <y>%s</y> stopped them.", mob.Name, blocker.Name)
			world.MessageRoom(mob.Room, message)
			return false
		}
	}

	// Clear the mob's action
	if mob.Mode == MOB_MODE_ATTACK || mob.Mode == MOB_MODE_CAST {
		mob.SetModeIdle()
	}

	// Remove from old room
	oldRoom := &world.Rooms[mob.Room]
	oldRoom.RemoveOccupant(mob.Handle)

	// Narrate exit
	if !mob.CheckFlag(MOB_FLAG_HIDDEN) {
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> left the room.", mob.Name))
	}

	// Move into new room
	mob.Room = newRoomIndex
	newRoom := &world.Rooms[newRoomIndex]

	// Narrate entrance before adding the mob to the room, so that only the mobs already there are told about it
	if !mob.CheckFlag(MOB_FLAG_HIDDEN) {
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> entered the room.", mob.Name))
	}

	newRoom.AddOccupant(mob.Handle)

	// If player, discover room and set CameFrom
	if mob.IsPlayer() {
		bitset.Set(mob.Character.RoomsDiscovered, newRoomIndex, true)
		world.PlayerMinimapChanged(mob.Character.PlayerKey)
		mob.Character.CameFrom = direction.Opposite()
	}

	if mob.CheckFlag(MOB_FLAG_HIDDEN) {
		// If mob is hidden, check stealth against the mobs in the new room
		hidden := mob.hide(world)
		if !hidden {
			world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> tried to sneak into the room, but they were detected!", mob.Name))
		}
	}

	// If player, describe the new room
	if mob.IsPlayer() {
		mob.Message(world, fmt.Sprintf("You moved into <y>%s</y>.", newRoom.Name))
		newRoom.DescribeToPlayer(world, mob.Character.PlayerKey)
	}

	return true
}

// Brings the mob's Follow summons from fromRoom through the same exit. Wimpy flees don't call this, so summons stay
// behind when their master panics
func (mob *Mob) PullFollowers(world *World, fromRoom int, direction Direction) {
	followers := world.Rooms[fromRoom].FilterOccupants(world, func (occupant *Mob) bool {
		return occupant.IsNpc() && occupant.Npc.isSummon && occupant.Npc.master == mob.Handle &&
			occupant.Npc.movementType == NPC_MOVEMENT_TYPE_FOLLOW
	})
	for _, followerHandle := range followers {
		follower := world.Mobs.Get(followerHandle)
		if follower.Walk(world, direction) {
			follower.PullFollowers(world, fromRoom, direction)
		}
	}
}

// UPDATE

func (mob *Mob) update(world *World) {
	if mob.IsNpc() {
		mob.Npc.update(world)
	}

	// This is the mob's turn, so any queued action resolves now
	mob.HasPendingAction = false

	// Heal while in a safe zone
	room := &world.Rooms[mob.Room]
	if room.IsSafeZone() {
		mob.heal(1)
	}

	// Update cooldowns
	mob.escapeChance = min(mob.escapeChance + MOB_ESCAPE_CHANCE_RECOVERY_RATE, MOB_ESCAPE_CHANCE_MAX)
	mob.alertness = max(mob.alertness - MOB_ALERTNESS_COOLDOWN_RATE, 0.0)
	mob.tauntCooldown = max(mob.tauntCooldown - MOB_TAUNT_COOLDOWN_RATE, 0.0)

	// Update conditions
	conditionIndex := 0
	for conditionIndex < len(mob.Conditions) {
		condition := &mob.Conditions[conditionIndex]
		mob.updateCondition(world, condition)

		if condition.TimeToLive == 0 {
			// removeCondition swaps the last condition into this index, so don't advance
			mob.removeCondition(world, conditionIndex)
			continue
		}

		conditionIndex++
	}

	switch mob.Mode {
		// ATTACK

		case MOB_MODE_ATTACK: {
			// Check if target exists
			if !mob.isTargetValid(world) {
				mob.SetModeIdle()
				break
			}

			// Charge bow
			if mob.isWieldingBow() {
				mob.chargeTimer--
				if mob.chargeTimer > 0 {
					if !mob.CheckFlag(MOB_FLAG_HIDDEN) {
						world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> is taking aim...", mob.Name))
					} else {
						mob.Message(world, "You are taking aim...")
					}
					break
				}
			}

			// Exit stealth
			mob.Reveal(world)

			// Announce bow shot
			if mob.isWieldingBow() {
				world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> loosed an arrow!", mob.Name))
			}

			// Attack
			targetMob := mob.getTargetMobIfExists(world)
			attacks := mob.GetAttacks()
			for _, attack := range attacks {
				mob.attackTarget(world, targetMob, attack)
			}
		}

		// CAST

		case MOB_MODE_CAST: {
			// Check if target exists
			if !mob.isTargetValid(world) {
				mob.SetModeIdle()
				break
			}

			// Exit stealth
			mob.Reveal(world)

			// Check if caster has enough mana
			if mob.Mana < mob.spellToCast.ManaCost {
				mob.SetModeIdle()
				world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> tried to cast <g>%s</g>, but they don't have enough mana.", mob.Name, mob.spellToCast.Name))
				break
			}

			// Check spell timer
			mob.chargeTimer--
			if mob.chargeTimer > 0 {
				world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> is casting a spell...", mob.Name))
				break
			}

			// Cast spell
			world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> cast <g>%s</g>!", mob.Name, mob.spellToCast.Name))
			success := mob.spellcast(world)
			if success {
				mob.Mana -= mob.spellToCast.ManaCost
			}

			mob.SetModeIdle()
		}

		// USE ITEM

		case MOB_MODE_USE_ITEM: {
			// Exit stealth
			mob.Reveal(world)

			mob.useItem(world)
			mob.SetModeIdle()
		}

		// TAUNT

		case MOB_MODE_TAUNT: {
			// Check if target exists
			if !mob.isTargetValid(world) {
				mob.SetModeIdle()
				break
			}

			// Check to make sure taunter is a player
			if !mob.IsPlayer() {
				log.Printf("warn: mob %s tried to taunt, but they are not a player.", mob.Name)
				mob.SetModeIdle()
				break
			}

			// Check to make sure target is evil
			targetMob := mob.getTargetMobIfExists(world)
			if !targetMob.IsEvil() {
				log.Printf("warn: tried to taunt against %s, but they are not an evil NPC.", targetMob.Name)
				mob.SetModeIdle()
				break
			}

			// Exit stealth
			mob.Reveal(world)

			// Narrate taunt
			world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> taunted <y>%s</y>!", mob.Name, targetMob.Name))

			// Roll taunt
			success := mob.rollTaunt(world, targetMob)
			if success {
				targetMob.Npc.setHighestThreat(world, mob.Handle, mob.Character.Attribute(ATTR_STR))
				targetMob.SetModeAttack(world, mob.Handle)
				world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> is now angry at <y>%s</y>!", targetMob.Name, mob.Name))
			} else {
				world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> ignored the taunt.", targetMob.Name))
			}

			// The taunt resolves once. Taunting again right away has no chance until the cooldown recovers
			mob.tauntCooldown = MOB_TAUNT_COOLDOWN_MAX
			mob.SetModeIdle()
		}
	}

	// Flee automatically if the character's health is at or below their wimpy setting
	if mob.IsPlayer() {
		mob.Character.updateWimpy(world, mob)
	}
}

func (mob *Mob) damage(world *World, attackerHandle MobHandle, damage int32) {
	mob.Health -= damage
	mob.alertness = MOB_ALERTNESS_MAX

	// Roll concetration
	if mob.isConcentrating() {
		concentrationBroken := !mob.rollConcentration(world, damage)
		if concentrationBroken {
			if mob.Mode == MOB_MODE_ATTACK {
				// The bow starts charging again, but the mob keeps attacking, so there's no cancellation to announce
				mob.chargeTimer = MOB_BOW_CHARGE_DURATION
			} else {
				mob.SetModeIdle()
			}
			world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> lost their concentration!", mob.Name))
		}
	}

	if mob.IsNpc() {
		mob.Npc.onAttacked(attackerHandle, damage)
	}
}

// Returns the amount of damage dealt
func (mob *Mob) magicDamage(world *World, attacker *Mob, baseDamage int32) int32 {
	damage := max(1, baseDamage + attacker.Stat(STAT_MAGIC_POWER) - mob.Stat(STAT_MAGIC_RESISTANCE))
	mob.damage(world, attacker.Handle, damage)

	return damage
}

// Returns the amount of HP healed
func (mob *Mob) heal(amount int32) int32 {
	missingHealth := mob.Stat(STAT_MAX_HEALTH) - mob.Health
	healing := min(missingHealth, amount)
	mob.Health += healing
	return healing
}

// Returns the amount of HP healed
func (mob *Mob) magicHeal(world *World, caster *Mob, baseHealing int32) int32 {
	healing := mob.heal(baseHealing + caster.Stat(STAT_MAGIC_POWER))

	// Raise threat on the healer
	// Mobs raise their threat on the healer if the person being healed is considered a threat by the enemy mob
	if caster.IsPlayer() {
		threatAmount := healing / 2
		room := &world.Rooms[caster.Room]
		for _, handle := range room.Occupants {
			occupant := world.Mobs.Get(handle)
			if !occupant.IsNpc() {
				continue
			}
			if occupant.isHostileTo(mob) {
				occupant.Npc.addThreat(caster.Handle, threatAmount)
			}
		}
	}

	return healing
}

func (mob *Mob) attackTarget(world *World, targetMob *Mob, attack MobAttack) {
	// Roll to hit
	hit := mob.rollToHit(world, targetMob)
	if !hit {
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> dodged <y>%s's</y> attack!", targetMob.Name, mob.Name))
		return
	}

	// Roll crit
	crit := mob.rollCrit(world)
	if crit {
		attack.damage = (attack.damage * attack.criticalMultiplier) / 100
	}

	// Check for deflection
	deflect := false
	if !crit {
		deflect = targetMob.rollDeflect(world, attack)
	}

	// On deflect, subtract armor
	if deflect {
		attack.damage -= (attack.damage * targetMob.Stat(STAT_DEFLECTION_AMOUNT)) / 100
	}

	// Subtract flat-damage resistance
	attack.damage -= targetMob.Stat(STAT_RESISTANCE)

	// Calculate final damage
	attack.damage = max(attack.damage, 1)

	// Broadcast result to room
	var message string
	if crit {
		message = fmt.Sprintf("<r>Critical hit!</r> <y>%s</y> struck <y>%s</y> for <r>%d damage</r>.", mob.Name, targetMob.Name, attack.damage)
	} else if deflect {
		message = fmt.Sprintf("<y>%s's</y> attack glanced off <y>%s</y> for <r>%d damage</r>.", mob.Name, targetMob.Name, attack.damage)
	} else {
		message = fmt.Sprintf("<y>%s</y> struck <y>%s</y> for <r>%d damage</r>.", mob.Name, targetMob.Name, attack.damage)
	}
	world.MessageRoom(mob.Room, message)

	// Deal damage (this is done second so that damage results like lost concentration are announced after the damage announcement)
	targetMob.damage(world, mob.Handle, attack.damage)

	// Broadcast if target is dead
	if targetMob.isDead() {
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> has <r>slain</r> <y>%s</y>.", mob.Name, targetMob.Name))
	}

	// Roll to apply conditions from attack
	if !targetMob.isDead() {
		for infusionIndex := range len(attack.infusions) {
			infusion := attack.infusions[infusionIndex]
			if infusion == nil {
				continue
			}

			for effectIndex := range len(infusion.Effects) {
				effect := &infusion.Effects[effectIndex]

				if effect.Type == INFUSION_EFFECT_TYPE_APPLY_CONDITION {
					effectValue := effect.value.(InfusionEffectValueApplyCondition)

					if mob.rollApplyCondition(world, float32(effectValue.applyChance) / 100.0) {
						targetMob.addCondition(world, Condition {
							Type: effectValue.conditionType,
							TimeToLive: effectValue.applyDuration,
						})
					}
				}
			}
		}
	}

	// Reduce weapon durability, unequipping the weapon if it breaks
	if attack.hasWeaponSlot && mob.Character != nil {
		mob.Character.subtractDurabilityFromEquipment(world, attack.weaponSlot)
		mob.Character.subtractInfusionUsesFromEquipment(world, attack.weaponSlot)
	}

	if targetMob.IsPlayer() {
		// Subtract durability from Armor and Shield

		// We don't have to check if outfit is non-nil because
		// subtractDurabilityFromEquipment will do this for us
		targetMob.Character.subtractDurabilityFromEquipment(world, EQUIPMENT_SLOT_OUTFIT)

		// But we do have to check for shield, because the offhand
		// item might not be a shield
		shield := targetMob.Character.Equipment.GetShield()
		if shield != nil {
			targetMob.Character.subtractDurabilityFromEquipment(world, EQUIPMENT_SLOT_OFF_HAND)
		}
	}
}

func (mob *Mob) spellcast(world *World) bool {
	mob.alertness = MOB_ALERTNESS_MAX

	return mob.onUseOrCast(world, MobOnUseOrCastParams {
		targetType: mob.spellToCast.TargetType,
		hook: mob.spellToCast.onCast,
		validateTarget: mob.spellToCast.ValidateTarget,
		noun: "spell",
		verb: "cast",
		name: mob.spellToCast.Name,
	})
}

func (mob *Mob) useItem(world *World) {
	if !mob.IsPlayer() {
		log.Printf("warn: NPC %s tried to call useItem()", mob.Name)
		return
	}

	// Find the item
	item, found := mob.Character.FindItem(mob.itemToUse)
	if !found {
		mob.Message(world, "You no longer have the item you were going to use.")
		return
	}
	itemType := item.ItemType

	if !mob.isTargetValid(world) {
		mob.Message(world, fmt.Sprintf("You couldn't use <g>%s</g> because your target is gone.", itemType.Name))
		return
	}

	world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> used <g>%s</g>!", mob.Name, itemType.Name))

	success := false
	switch itemType.Kind {
		case ITEM_KIND_CONSUMABLE: {
			consumableData := itemType.Data.(ItemDataConsumable)
			success = mob.onUseOrCast(world, MobOnUseOrCastParams {
				targetType: consumableData.TargetType,
				hook: consumableData.onUse,
				validateTarget: consumableData.ValidateTarget,
				noun: "item",
				verb: "use",
				name: itemType.Name,
			})
		}
		case ITEM_KIND_SPELL_SCROLL: {
			// Scrolls cast their spell right away, without mana or a cast time. spellcast casts spellToCast,
			// so set it to the scroll's spell first
			scrollData := itemType.Data.(ItemDataSpellScroll)
			mob.spellToCast = scrollData.Spell
			success = mob.spellcast(world)
		}
		default: {
			log.Printf("warn: %s tried to use item %s of kind %s, which can't be used.", mob.Name, itemType.Name, itemType.Kind.String())
		}
	}

	if !success {
		world.MessageRoom(mob.Room, "But it failed!")
		return
	}

	// Consume the item. Find it again in case the hook changed the mob's inventory
	index, found := mob.Character.Inventory.FindItemById(mob.itemToUse)
	if found {
		mob.Character.Inventory.RemoveItem(world, index)
		if mob.Character != nil {
			world.PlayerInventoryChanged(mob.Character.PlayerKey)
		}
	}
}

func (mob *Mob) onUseOrCast(world *World, params MobOnUseOrCastParams) bool {
	// Validate the target again, since the world may have changed since the item was queued
	if params.validateTarget != nil {
		err := mob.ValidateTarget(world, MobValidateTargetParams {
			Hook: params.validateTarget,
			Target: mob.Target,
			Verb: params.verb,
			Name: params.name,
			Noun: params.noun,
		})
		if err != nil {
			return false
		}
	}

	args, ok := mob.buildTargetHookArgs(world, mob.Target)
	if !ok {
		return false
	}

	functionDesc := fmt.Sprintf("%s.%s.on_%s()", params.noun, params.name, params.verb)
	_, ok = world.ScriptCall(params.hook.Value(), functionDesc, args...)
	return ok
}

// Target

// Returns false if the mob's target no longer exists, such as a target mob that died or left the room
func (mob *Mob) isTargetValid(world *World) bool {
	switch mob.Target.Type {
		case MOB_TARGET_MOB: {
			targetMob, exists := world.Mobs.GetIfExists(mob.Target.Value.(MobHandle))
			return exists && !targetMob.isDead() && targetMob.Room == mob.Room && mob.CanSee(targetMob)
		}

		case MOB_TARGET_ITEM: {
			_, found := mob.findTargetItem(world, mob.Target.Value.(ItemTarget))
			return found
		}

		default:
			return true
	}
}

func (mob *Mob) getTargetMobIfExists(world *World) *Mob {
	if mob.Target.Type == MOB_TARGET_MOB {
		targetMob, exists := world.Mobs.GetIfExists(mob.Target.Value.(MobHandle))
		if exists {
			return targetMob
		}
	}

	return nil
}

func (mob *Mob) isTargeting(mobHandle MobHandle) bool {
	return mob.Target.Type == MOB_TARGET_MOB && mob.Target.Value.(MobHandle) == mobHandle
}

func (mob *Mob) ValidateTarget(world *World, params MobValidateTargetParams) error {
	args, ok := mob.buildTargetHookArgs(world, params.Target)
	if !ok {
		return fmt.Errorf("Something went wrong.")
	}

	functionDesc := fmt.Sprintf("%s.%s.validate_target()", params.Noun, params.Name)
	result, ok := world.ScriptCall(params.Hook.Value(), functionDesc, args...)
	if !ok {
		return fmt.Errorf("Something went wrong.")
	}

	errorString, hasError := result.AsString()
	if hasError {
		return fmt.Errorf("%s", errorString)
	}

	return nil
}

// Returns a list of lua values representing the mob's target, so that the target can be passed in to a lua hook
func (mob *Mob) buildTargetHookArgs(world *World, target MobTarget) ([]lua.Value, bool) {
	args := make([]lua.Value, 0, 1)

	// Mob lua handle
	mobLuaHandle, ok := world.GetMobLuaHandle(mob.Handle)
	if !ok {
		return args, false
	}
	args = append(args, mobLuaHandle)

	// Target
	switch target.Type {
		case MOB_TARGET_NONE: {}

		case MOB_TARGET_MOB: {
			targetHandle := target.Value.(MobHandle)
			targetLuaHandle, ok := world.GetMobLuaHandle(targetHandle)
			if !ok {
				return args, false
			}

			args = append(args, targetLuaHandle)
		}

		case MOB_TARGET_ITEM: {
			itemTarget := target.Value.(ItemTarget)
			_, found := mob.findTargetItem(world, itemTarget)
			if !found {
				return args, false
			}

			args = append(args, lua.Number(float64(itemTarget.Id)))
		}

		case MOB_TARGET_ARGUMENT: {
			argument := target.Value.(string)
			args = append(args, lua.String(argument))
		}

		default: {
			log.Printf("warn: target type %d not handled in buildTargetHookArgs", target.Type)
			return args, false
		}
	}

	return args, true
}

// CONDITIONS

func (mob *Mob) updateCondition(world *World, condition *Condition) {
	// Update condition effects
	for index := range len(condition.Type.Effects) {
		effect := &condition.Type.Effects[index]

		switch effect.Type {
			case CONDITION_EFFECT_TYPE_DAMAGE_OVER_TIME,
			CONDITION_EFFECT_TYPE_HEAL_OVER_TIME: {
				effectValue := effect.value.(ConditionEffectValueDamageOverTime)

				if condition.TimeToLive % int(effectValue.rate) == 0 {
					if effect.Type == CONDITION_EFFECT_TYPE_DAMAGE_OVER_TIME {
						mob.Health -= effectValue.amount
						world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> took <r>%d damage</r> from %s.", mob.Name, effectValue.amount, condition.Type.Name))
						if mob.isDead() {
							world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> died from %s.", mob.Name, condition.Type.Name))
						}
					} else {
						healing := mob.heal(effectValue.amount)
						if healing != 0 {
							world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> gained <g>%d HP</g> from %s.", mob.Name, healing, condition.Type.Name))
						}
					}
				}
			}
		}
	}

	// Update TTL
	if condition.TimeToLive != CONDITION_TTL_INFINITE {
		condition.TimeToLive--
	}
}

// Returns the index in the condition array of the condition matching the type
// Returns -1 if the mob does not have the condition
func (mob *Mob) findCondition(conditionType *ConditionType) int {
	return slices.IndexFunc(mob.Conditions, func (condition Condition) bool {
		return condition.Type == conditionType
	})
}

func formatConditionMessage(message string, mobName string) string {
	return strings.ReplaceAll(message, "<mob>", fmt.Sprintf("<y>%s</y>", mobName))
}

func (mob *Mob) addCondition(world *World, condition Condition) {
	// Check for immunity
	if mob.isImmuneTo(condition.Type) {
		return
	}

	index := mob.findCondition(condition.Type)

	// Add condition
	if index == -1 {
		mob.Conditions = append(mob.Conditions, condition)
		if len(condition.Type.StartMessage) != 0 {
			world.MessageRoom(mob.Room, formatConditionMessage(condition.Type.StartMessage, mob.Name))
		}

		mob.calculateStats()
		return
	}

	if len(condition.Type.ExtendMessage) != 0 {
		world.MessageRoom(mob.Room, formatConditionMessage(condition.Type.ExtendMessage, mob.Name))
	}

	// Extend condition
	existingCondition := &mob.Conditions[index]

	// If the existing condition is already infinite, then nothing changes
	if existingCondition.TimeToLive == CONDITION_TTL_INFINITE {
		return
	}

	// If the incoming condition is infinite, then extend the existing to be infinite
	if condition.TimeToLive == CONDITION_TTL_INFINITE {
		existingCondition.TimeToLive = condition.TimeToLive
		return
	}

	// Otherwise, make the TTL the max of the two
	existingCondition.TimeToLive = max(existingCondition.TimeToLive, condition.TimeToLive)
}

func (mob *Mob) removeCondition(world *World, index int) {
	condition := &mob.Conditions[index]
	if len(condition.Type.EndMessage) != 0 {
		world.MessageRoom(mob.Room, formatConditionMessage(condition.Type.EndMessage, mob.Name))
	}

	mob.Conditions = util.RemoveAtUnordered(mob.Conditions, index)
	mob.calculateStats()
}

// Removes every condition, sending each one's end message
func (mob *Mob) RemoveAllConditions(world *World) {
	for len(mob.Conditions) != 0 {
		mob.removeCondition(world, len(mob.Conditions) - 1)
	}
}

func (mob *Mob) removeConditionsOfKind(world *World, kind ConditionKind) {
	index := 0
	for index < len(mob.Conditions) {
		if mob.Conditions[index].Type.Kind == kind {
			mob.removeCondition(world, index)
			continue
		}

		index++
	}
}

func (mob *Mob) isImmuneTo(conditionType *ConditionType) bool {
	// Check condition immunities
	for index := range len(mob.Conditions) {
		condition := &mob.Conditions[index]
		for effectIndex := range (condition.Type.Effects) {
			effect := &condition.Type.Effects[effectIndex]
			if effect.Type == CONDITION_EFFECT_TYPE_GRANT_IMMUNITY && effect.value.(*ConditionType) == conditionType {
				return true
			}
		}
	}

	// Check equipment for immunities
	if mob.IsPlayer() {
		for index := range EQUIPMENT_SLOT_COUNT {
			item := mob.Character.Equipment.Get(EquipmentSlot(index))
			if item == nil {
				continue
			}
			// Check equipment's immunities list
			if slices.Contains(item.Data.(ItemDataEquipment).immunities, conditionType) {
				return true
			}

			// Check the equipment's infusions
			for slotIndex := range INFUSION_SLOT_COUNT {
				infusion := item.Infusions[slotIndex]
				if infusion != nil && infusion.grantsImmunityTo(conditionType) {
					return true
				}
			}
		}
	}

	// Check NPC data for immunities
	if mob.IsNpc() && slices.Contains(mob.Npc.data.immunities, conditionType) {
		return true
	}

	return false
}

// FLAGS

func (mob *Mob) CheckFlag(flag MobFlag) bool {
	return (mob.flags & flag) == flag
}

func (mob *Mob) SetFlag(flag MobFlag, value bool) {
	if value {
		mob.flags |= flag
	} else {
		mob.flags &= ^flag
	}
}

// Returns true if mob can see other. A mob can always see itself, and no one else can see a hidden mob
func (mob *Mob) CanSee(other *Mob) bool {
	return mob.Handle == other.Handle || !other.CheckFlag(MOB_FLAG_HIDDEN)
}

// Stops the mob's action and tries to hide it. Returns true if the mob is now hidden
func (mob *Mob) hide(world *World) bool {
	mob.SetModeIdle()

	success := mob.rollStealth(world)
	mob.SetFlag(MOB_FLAG_HIDDEN, success)
	if !success {
		mob.escapeChance = 0.0
	}
	return success
}

// Calls Hide and narrates the result to the room
func (mob *Mob) NarrateHide(world *World) bool {
	hidden := mob.hide(world)
	if hidden {
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> disappeared into the shadows.", mob.Name))
	} else {
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> tried to hide, but they were detected!", mob.Name))
	}

	return hidden
}

// Reveals the mob and narrates their reveal
// Does nothing if the mob is not hidden
func (mob *Mob) Reveal(world *World) {
	if mob.CheckFlag(MOB_FLAG_HIDDEN) {
		mob.SetFlag(MOB_FLAG_HIDDEN, false)
		world.MessageRoom(mob.Room, fmt.Sprintf("<y>%s</y> is no longer hidden.", mob.Name))
	}
}

// A queued action hasn't started charging until the mob's turn, so it can't be interrupted yet
func (mob *Mob) isConcentrating() bool {
	return mob.chargeTimer > 0 && !mob.HasPendingAction
}
