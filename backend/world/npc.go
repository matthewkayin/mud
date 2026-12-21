package world

import (
	"fmt"
	"log"
	"mud/util"
	"slices"
	"strings"

	"github.com/mmcdole/lunar"
)

// This offset is added to threat levels so that NPCs do not forget attacks as easily
// This offset also helps to ensure NPCs do not ping-pong between targets too easily
const NPC_THREAT_OFFSET int32 = (3 * 60) / WORLD_SECONDS_PER_UPDATE

// This percent is used to decide whether to switch threats. In order for an NPC to switch to a higher
// threat target, the target must have 10% more threat than the NPC's current target
const NPC_THREAT_SWITCH_PERCENT float32 = 0.10

const NPC_MOVEMENT_STEP_DURATION int = 60 / WORLD_SECONDS_PER_UPDATE

type NpcMovementType int
const (
	NPC_MOVEMENT_TYPE_STATIONARY NpcMovementType = iota
	NPC_MOVEMENT_TYPE_WANDER
	// Summons only. Follows its master when they walk
	NPC_MOVEMENT_TYPE_FOLLOW
	NPC_MOVEMENT_TYPE_COUNT
)

type NpcThreat struct {
	handle MobHandle
	level int32
}

type Npc struct {
	data *NpcData
	MobData

	disposition NpcDisposition
	movementType NpcMovementType
	mobHandle MobHandle
	instance lua.Value

	threats []NpcThreat
	movementTimer int

	// Summons vanish when they die, their master no longer exists or their lifetime (in updates) runs out
	isSummon bool
	master MobHandle
	lifetime int
}

type NpcSpawnParams struct {
	data *NpcData
	room int
	movementType NpcMovementType
	// Replaces the data's name when set
	name string
}

// A summon waiting in its room's queue. Rooms spawn them after their occupants' turns, so that no mob pointer is held
// while the mob array grows
type PendingSummon struct {
	data *NpcData
	master MobHandle
	lifetime int
	movementType NpcMovementType
}

func (movementType NpcMovementType) String() string {
	switch movementType {
		case NPC_MOVEMENT_TYPE_STATIONARY:
			return "Stationary"
		case NPC_MOVEMENT_TYPE_WANDER:
			return "Wander"
		case NPC_MOVEMENT_TYPE_FOLLOW:
			return "Follow"
		default:
			return ""
	}
}

func (world *World) spawnNpc(params NpcSpawnParams) MobHandle {
	// Init NPC
	name := params.data.name
	if params.name != "" {
		name = params.name
	}

	npc := &Npc {
		data: params.data,
		MobData: MobData {
			Name: name,
			Room: params.room,

			Health: params.data.stats.Values[STAT_MAX_HEALTH],
			Mana: params.data.stats.Values[STAT_MAX_MANA],
			Stats: params.data.stats,
		},

		disposition: params.data.startingDisposition,
		movementType: params.movementType,

		threats: make([]NpcThreat, 0, 1),
		// A new NPC waits a full step before it first moves
		movementTimer: NPC_MOVEMENT_STEP_DURATION,
	}

	// Spawn mob
	mob := NewNpcMob(npc)
	npc.mobHandle = world.Mobs.Push(mob)

	// Add to room
	world.Rooms[npc.Room].AddOccupant(npc.mobHandle)

	// Call init
	npc.instance = npc.callInit(world)

	log.Printf("Spawned NPC %s in room %s.", npc.data.id, world.Rooms[npc.Room].Name)
	return npc.mobHandle
}

// Queues npcId to be summoned into the master's room as a summon that lasts lifetime updates.
// It appears at the end of that room's next update
func (world *World) SpawnSummon(npcId string, masterHandle MobHandle, lifetime int, movementType NpcMovementType) bool {
	data, exists := world.NpcData[npcId]
	if !exists {
		log.Printf("warn: tried to summon NPC %s, which does not exist.", npcId)
		return false
	}
	master, exists := world.Mobs.GetIfExists(masterHandle)
	if !exists {
		return false
	}

	room := &world.Rooms[master.Room]
	room.pendingSummons = append(room.pendingSummons, PendingSummon {
		data: data,
		master: masterHandle,
		lifetime: lifetime,
		movementType: movementType,
	})

	return true
}

func (npc *Npc) isFriendlySummon() bool {
	return npc.isSummon && npc.disposition == NPC_DISPOSITION_FRIENDLY
}

func (npc *Npc) hasSummonExpired(world *World) bool {
	if !npc.isSummon {
		return false
	}
	if npc.Health <= 0 || npc.lifetime <= 0 {
		return true
	}
	_, masterExists := world.Mobs.GetIfExists(npc.master)
	return !masterExists
}

// MOB FUNCTIONS
// Called through the Mob functions of the same name

func (npc *Npc) DescribeToPlayer(world *World, playerKey string) {
	world.MessagePlayer(playerKey, npc.data.description)
	switch npc.disposition {
		case NPC_DISPOSITION_FRIENDLY:
			world.MessagePlayer(playerKey, "They appear <g>friendly</g>.")
		case NPC_DISPOSITION_NEUTRAL:
			world.MessagePlayer(playerKey, "They appear <y>neutral</y>.")
		case NPC_DISPOSITION_HOSTILE:
			world.MessagePlayer(playerKey, "They appear <r>hostile</r>.")
	}
}

func (npc *Npc) InventoryCapacity() int32 {
	return INVENTORY_CAPACITY_UNLIMITED
}

// UPDATE

func (npc *Npc) update(world *World) {
	if npc.isSummon {
		npc.lifetime--
	}

	// Update threats
	index := 0
	for index < len(npc.threats) {
		// Decrement threat level
		npc.threats[index].level--

		// Check if mob is still alive
		threatMob, threatExists := world.Mobs.GetIfExists(npc.threats[index].handle)
		threatIsAlive := threatExists && !threatMob.isDead()

		if npc.threats[index].level <= 0 || !threatIsAlive {
			npc.threats = util.RemoveAtUnordered(npc.threats, index)
		} else {
			index++
		}
	}

	npc.callUpdate(world)
	npcMob := world.Mobs.Get(npc.mobHandle)

	// Give up on a target the NPC no longer has a reason to fight, such as a taunter whose threat decayed
	if npcMob.Mode == MOB_MODE_ATTACK && npcMob.isTargetValid(world) {
		targetMob := npcMob.getTargetMobIfExists(world)
		if !npcMob.isHostileTo(targetMob) {
			npcMob.Stop(world)
		}
	}

	// Acquire a target from the threat table
	target, shouldSwitchTargets := npc.shouldSwitchTargets(world)
	if shouldSwitchTargets {
		npcMob.SetModeAttack(world, target)
	}

	// If hostile or a friendly summon, and idle, find a target to attack
	if (npc.disposition == NPC_DISPOSITION_HOSTILE || npc.isFriendlySummon()) && npcMob.Target.Type == MOB_TARGET_NONE {
		room := &world.Rooms[npc.Room]

		// Find a target enemy
		targetIndex := slices.IndexFunc(room.Occupants, func (handle MobHandle) bool {
			return npcMob.isHostileTo(world.Mobs.Get(handle))
		})

		// If target enemy found, set mode to attack
		if targetIndex != -1 {
			npcMob.SetModeAttack(world, room.Occupants[targetIndex])
		}
	}

	// Wandering
	if npc.movementType == NPC_MOVEMENT_TYPE_WANDER && !npcMob.IsInCombat(world) {
		npc.movementTimer--

		// Movement step
		if npc.movementTimer <= 0 {
			npcRoom := &world.Rooms[npc.Room]

			// Determine valid exit room indices
			exitDirections := make([]Direction, 0, DIRECTION_COUNT)
			for directionIndex := range DIRECTION_COUNT {
				// Check that the NPC can walk this direction
				direction := Direction(directionIndex)
				canWalk, _ := npcMob.CanWalk(world, direction)
				if !canWalk {
					continue
				}

				// Don't walk into a room that is in a different zone than the current room
				adjacentRoomIndex := npcRoom.Exits[directionIndex]
				adjacentRoom := &world.Rooms[adjacentRoomIndex]
				if npcRoom.zone != adjacentRoom.zone {
					continue
				}

				exitDirections = append(exitDirections, direction)
			}

			// Choose a room from the valid exits and move into it
			if len(exitDirections) != 0 {
				index := world.Random.IntN(len(exitDirections))
				npcMob.Walk(world, Direction(exitDirections[index]))
			}

			npc.movementTimer = NPC_MOVEMENT_STEP_DURATION
		}
	}
}

// COMBAT

func (npc *Npc) calculateStats() {
	npc.Stats = StatBlock{}
	npc.Stats = npc.Stats.Add(npc.data.stats)
	npc.Stats = npc.Stats.Add(npc.getConditionStatChanges())
}

func (npc *Npc) GetAttacks() []MobAttack {
	attacks := make([]MobAttack, 0, npc.data.attacksPerRound)
	for _ = range npc.data.attacksPerRound {
		attacks = append(attacks, MobAttack {
			damage: npc.Stats.Values[STAT_DAMAGE],
			penetration: npc.data.penetration,
			criticalMultiplier: 100,
		})
	}

	return attacks
}

func (npc *Npc) onAttacked(attackerHandle MobHandle, damage int32) {
	npc.addThreat(attackerHandle, damage)
}

func (npc *Npc) getThreat(mobHandle MobHandle) int32 {
	for index := range len(npc.threats) {
		if npc.threats[index].handle == mobHandle {
			return npc.threats[index].level
		}
	}

	return 0
}

func (npc *Npc) addThreat(mobHandle MobHandle, amount int32) {
	amount += NPC_THREAT_OFFSET

	for index := range len(npc.threats) {
		if npc.threats[index].handle == mobHandle {
			npc.threats[index].level += amount
			return
		}
	}

	npc.threats = append(npc.threats, NpcThreat {
		handle: mobHandle,
		level: amount,
	})
}

func (npc *Npc) setThreat(mobHandle MobHandle, amount int32) {
	for index := range len(npc.threats) {
		if npc.threats[index].handle == mobHandle {
			npc.threats[index].level = amount
			return
		}
	}

	npc.threats = append(npc.threats, NpcThreat {
		handle: mobHandle,
		level: amount,
	})
}

// Returns the highest threat that is alive, in the NPC's room and visible to the NPC, or a level of 0 if there is none.
// Threats outside the room or hidden stay in the table so that the NPC remembers them if they come back
func (npc *Npc) getHighestThreat(world *World) (MobHandle, int32) {
	npcMob := world.Mobs.Get(npc.mobHandle)
	highestIndex := -1
	for index := range len(npc.threats) {
		threatMob, threatExists := world.Mobs.GetIfExists(npc.threats[index].handle)
		if !threatExists || threatMob.isDead() || threatMob.Room != npc.Room || !npcMob.CanSee(threatMob) {
			continue
		}

		if highestIndex == -1 || npc.threats[index].level > npc.threats[highestIndex].level {
			highestIndex = index
		}
	}

	if highestIndex == -1 {
		return MobHandle{}, 0
	}

	return npc.threats[highestIndex].handle, npc.threats[highestIndex].level
}

func (npc *Npc) setHighestThreat(world *World, mobHandle MobHandle, bonus int32) {
	_, highestThreatLevel := npc.getHighestThreat(world)
	threatLevel := int32(float32(highestThreatLevel) * (1.0 + NPC_THREAT_SWITCH_PERCENT)) + bonus
	npc.setThreat(mobHandle, threatLevel)
}

func (npc *Npc) shouldSwitchTargets(world *World) (MobHandle, bool) {
	highestThreat, highestThreatLevel := npc.getHighestThreat(world)

	// If we have no highest threat, then don't switch targets
	if highestThreatLevel == 0 {
		return MobHandle{}, false
	}

	// If we are already targeting the highest threat, then don't switch targets
	npcMob := world.Mobs.Get(npc.mobHandle)
	if npcMob.isTargeting(highestThreat) {
		return MobHandle{}, false
	}

	// If the NPC has a current target whose threat is close to the highest threat, don't switch targets
	if npcMob.Target.Type == MOB_TARGET_MOB && npcMob.isTargetValid(world) {
		targetThreatLevel := npc.getThreat(npcMob.Target.Value.(MobHandle))
		if targetThreatLevel != 0 {
			difference := highestThreatLevel - targetThreatLevel
			percentDifference := float32(difference) / float32(targetThreatLevel)
			if percentDifference < NPC_THREAT_SWITCH_PERCENT {
				return MobHandle{}, false
			}
		}
	}

	return highestThreat, true
}

// SCRIPT

func (npc *Npc) getFunctionDesc(name string) string {
	return fmt.Sprintf("npc.%s.%s()", npc.data.id, name)
}

func (npc *Npc) callInit(world *World) lua.Value {
	// Skip if init() was not defined
	if npc.data.init == nil {
		return lua.Nil()
	}

	// Get lua handle
	selfLuaHandle, ok := world.GetMobLuaHandle(npc.mobHandle)
	if !ok {
		return lua.Nil()
	}

	// Call hook
	functionDesc := npc.getFunctionDesc("init")
	result, ok := world.ScriptCall(npc.data.init.Value(), functionDesc, selfLuaHandle)
	if !ok || result.IsNil() {
		return lua.Nil()
	}
	if result.Kind() != lua.TableKind {
		log.Printf("warn: %s returned a %s instead of a table.", functionDesc, result.Kind().String())
		return lua.Nil()
	}

	return result
}

func (npc *Npc) callUpdate(world *World) {
	if npc.data.update == nil {
		return
	}

	// Get lua handle
	selfLuaHandle, ok := world.GetMobLuaHandle(npc.mobHandle)
	if !ok {
		return
	}

	// Call hook
	functionDesc := npc.getFunctionDesc("update")
	world.ScriptCall(npc.data.update.Value(), functionDesc, selfLuaHandle, npc.instance)
}

// DIALOG

func (npc *Npc) injectDialogSubjectsIntoString(message string) string {
	words := strings.Split(message, " ")
	for index := range len(words) {
		word := words[index]

		// Leading and trailing punctuation (such as the period in "rumors.") stays outside the tag
		firstLetterIndex := strings.IndexFunc(word, isAsciiLetter)
		if firstLetterIndex == -1 {
			continue
		}
		lastLetterIndex := strings.LastIndexFunc(word, isAsciiLetter)
		prefix := word[:firstLetterIndex]
		subject := word[firstLetterIndex:lastLetterIndex + 1]
		suffix := word[lastLetterIndex + 1:]

		lowercaseSubject := strings.ToLower(subject)

		// "hail" and "default" are not linked
		if lowercaseSubject == NPC_DIALOG_KEY_HAIL || lowercaseSubject == NPC_DIALOG_KEY_DEFAULT {
			continue
		}

		_, isSubject := npc.data.dialog[lowercaseSubject]
		if isSubject {
			words[index] = fmt.Sprintf("%s<d>%s</d>%s", prefix, subject, suffix)
		}
	}

	return strings.Join(words, " ")
}

func isAsciiLetter(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func (npc *Npc) sayToPlayer(world *World, playerKey string, message string) {
	world.MessagePlayer(playerKey, fmt.Sprintf("<y>%s</y>: %s", npc.Name, npc.injectDialogSubjectsIntoString(message)))
}

func (npc *Npc) sayToRoom(world *World, message string) {
	world.MessageRoom(npc.Room, fmt.Sprintf("<y>%s</y>: %s", npc.Name, npc.injectDialogSubjectsIntoString(message)))
}

func (npc *Npc) narrateToPlayer(world *World, playerKey string, message string) {
	world.MessagePlayer(playerKey, npc.injectDialogSubjectsIntoString(message))
}

func (npc *Npc) narrateToRoom(world *World, message string) {
	world.MessageRoom(npc.Room, npc.injectDialogSubjectsIntoString(message))
}

func (npc *Npc) HandleDialog(world *World, playerMobHandle MobHandle, playerKey string, subject string) {
	if len(npc.data.dialog) == 0 {
		world.MessagePlayer(playerKey, fmt.Sprintf("<y>%s</y> doesn't seem interested in talking.", npc.Name))
		return
	}

	var handler *lua.Function
	var exists bool

	handler, exists = npc.data.dialog[subject]
	if !exists {
		handler, exists = npc.data.dialog[NPC_DIALOG_KEY_DEFAULT]
		if !exists {
			log.Printf("warn - NPC has non-empty dialog but no 'default' dialog.")
			return
		}
	}

	// Get NPC lua handle
	selfLuaHandle, ok := world.GetMobLuaHandle(npc.mobHandle)
	if !ok {
		return
	}

	// Get player mob handle
	playerLuaHandle, ok := world.GetMobLuaHandle(playerMobHandle)
	if !ok {
		return
	}

	// Call hook
	functionDesc := npc.getFunctionDesc(fmt.Sprintf("dialog.%s", subject))
	world.ScriptCall(handler.Value(), functionDesc, selfLuaHandle, npc.instance, playerLuaHandle)
}
