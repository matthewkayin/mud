package world

import (
	"fmt"
	"log"
	"sort"
	"slices"

	"mud/util"
	"github.com/mmcdole/lunar"
)

const ROOM_NONE int = -1
const ROOM_DATA_FOLDER = "rooms"
const ROOM_RESET_FREQUENCY uint32 = (5 * 60) / WORLD_SECONDS_PER_UPDATE

type RoomPosition struct {
	X int
	Y int
	Z int
}

type Room struct {
	index int
	Name string
	Description string
	zone string
	Position RoomPosition
	ShrineDescription string

	Details map[string]string
	reset *lua.Function
	Interactions map[string]*lua.Function
	Exits [DIRECTION_COUNT]int

	Inventory Inventory
	lootTable LootTable
	npcSpawners []NpcSpawner
	pendingSummons []PendingSummon

	State lua.Value
	Occupants []MobHandle
	Chests []Chest
}

func (room *Room) IsSafeZone() bool {
	return room.zone == "safe"
}

func (room *Room) HasShrine() bool {
	return len(room.ShrineDescription) != 0
}

func (room *Room) FilterOccupants(world *World, filter func (occupant *Mob) bool) []MobHandle {
	occupants := make([]MobHandle, 0, len(room.Occupants))
	for _, handle := range room.Occupants {
		occupant := world.Mobs.Get(handle)
		if filter(occupant) {
			occupants = append(occupants, handle)
		}
	}

	return occupants
}

// The occupants viewer can see, in room.Occupants order
func (room *Room) VisibleOccupants(world *World, viewer *Mob) []MobHandle {
	return room.FilterOccupants(world, func (occupant *Mob) bool {
		return viewer.CanSee(occupant)
	})
}

// Describes the room to a player: description, exits, chests, shrine, who else is here, and safe zone
func (room *Room) DescribeToPlayer(world *World, playerKey string) {
	// Description
	world.MessagePlayer(playerKey, room.Description)

	// Exits
	exitNames := make([]string, 0, DIRECTION_COUNT)
	for directionIndex := range DIRECTION_COUNT {
		direction := Direction(directionIndex)

		if room.Exits[direction] == ROOM_NONE {
			continue
		}

		exitNames = append(exitNames, fmt.Sprintf("<p>%s</p>", direction.String()))
	}
	if len(exitNames) == 0 {
		world.MessagePlayer(playerKey, "This room has no exits.")
	} else {
		world.MessagePlayer(playerKey, fmt.Sprintf("Exits: %s", util.CombineNames(exitNames)))
	}

	// Send the list of chests
	if len(room.Chests) != 0 {
		chestNames := make([]string, 0, len(room.Chests))
		for index := range len(room.Chests) {
			chestNames = append(chestNames, room.Chests[index].Name)
		}

		world.MessagePlayer(playerKey, fmt.Sprintf("You see %s.", util.CombineNames(chestNames)))
	}

	// Describe the shrine
	if room.HasShrine() {
		world.MessagePlayer(playerKey, room.ShrineDescription)
	}

	// Find the player's mob, which is in this room
	var viewer *Mob
	for _, handle := range room.Occupants {
		occupant := world.Mobs.Get(handle)
		if occupant.IsPlayer() && occupant.Character.PlayerKey == playerKey {
			viewer = occupant
			break
		}
	}

	// Send the list of visible occupants
	if viewer != nil {
		visibleOccupants := room.VisibleOccupants(world, viewer)
		occupantNames := make([]string, 0, len(visibleOccupants))
		for _, handle := range visibleOccupants {
			// Don't tell the player about themselves
			if handle == viewer.Handle {
				continue
			}

			occupant := world.Mobs.Get(handle)
			occupantNames = append(occupantNames, fmt.Sprintf("<y>%s</y>", occupant.Name))
		}

		if len(occupantNames) != 0 {
			isString := "are"
			if len(occupantNames) == 1 {
				isString = "is"
			}

			world.MessagePlayer(playerKey, fmt.Sprintf("%s %s here.", util.CombineNames(occupantNames), isString))
		}
	}

	// Tell them if it's a safe zone
	if room.IsSafeZone() {
		world.MessagePlayer(playerKey, "This is a <g>Safe Zone</g>. You will regain HP while you stay here.")
	}
}

func (room *Room) AddOccupant(handle MobHandle) {
	room.Occupants = append(room.Occupants, handle)
}

func (room *Room) RemoveOccupant(handle MobHandle) {
	occupantIndex := slices.IndexFunc(room.Occupants, func (occupantHandle MobHandle) bool {
		return handle == occupantHandle
	})
	if occupantIndex == -1 {
		log.Printf("warn: tried to remove occupant with handle %s from %s, but no such occupant was found.",
			handle.String(), room.Name)
		return
	}

	room.removeOccupantByIndex(occupantIndex)
}

// Occupants are removed using ordered removal because it preserves the order for the "view mobs" panel
func (room *Room) removeOccupantByIndex(index int) {
	room.Occupants = slices.Delete(room.Occupants, index, index + 1)
}

func (room *Room) Reset(world *World) {
	room.lootTable.replenish(world, &room.Inventory, 0)

	if room.reset != nil {
		world.ScriptCall(room.reset.Value(), "reset")
	}
}

func (room *Room) update(world *World) {
	// Update NPC spawners
	for index := range len(room.npcSpawners) {
		room.npcSpawners[index].update(world, room.index)
	}

	// Update occupants
	occupants := room.sortOccupantsByInitiativeOrder(world)
	for _, occupantHandle := range occupants {
		occupant := world.Mobs.Get(occupantHandle)
		if occupant.isDead() {
			continue
		}

		occupant.update(world)
	}

	// Remove dead occupants and expired summons
	index := 0
	for index < len(room.Occupants) {
		occupantHandle := room.Occupants[index]
		occupant := world.Mobs.Get(occupantHandle)
		if occupant.IsNpc() && occupant.Npc.hasSummonExpired(world) {
			world.MessageRoom(room.index, fmt.Sprintf("<y>%s</y> vanishes into the ether.", occupant.Name))
			room.removeOccupantByIndex(index)
			world.Mobs.Remove(occupantHandle)
		} else if occupant.isDead() {
			room.removeOccupantByIndex(index)
			room.grantExperienceFrom(world, occupant)
			room.createCorpse(world, occupant)
			world.Mobs.Remove(occupantHandle)
		} else {
			index++
		}
	}

	// Spawn queued summons. A summon's init may summon again, so the queue can grow during this loop
	for summonIndex := 0; summonIndex < len(room.pendingSummons); summonIndex++ {
		pending := room.pendingSummons[summonIndex]

		// Skip summons whose master died this update
		master, masterExists := world.Mobs.GetIfExists(pending.master)
		if !masterExists {
			continue
		}

		handle := world.spawnNpc(NpcSpawnParams {
			data: pending.data,
			room: room.index,
			movementType: pending.movementType,
			name: fmt.Sprintf("%s's %s", master.Name, pending.data.name),
		})

		npc := world.Mobs.Get(handle).Npc
		npc.isSummon = true
		npc.master = pending.master
		npc.lifetime = pending.lifetime
	}
	room.pendingSummons = room.pendingSummons[:0]

	// Update chests
	index = 0
	for index < len(room.Chests) {
		chest := &room.Chests[index]
		chest.update()

		if chest.isRottedCorpse() {
			room.Chests = util.RemoveAtUnordered(room.Chests, index)
		} else {
			index++
		}
	}
}

func (room *Room) sortOccupantsByInitiativeOrder(world *World) []MobHandle {
	occupants := slices.Clone(room.Occupants)
	sort.SliceStable(occupants, func(i int, j int) bool {
		mobI := world.Mobs.Get(occupants[i])
		mobJ := world.Mobs.Get(occupants[j])

		// The sort is stable, so mobs with the same initiative keep their order in room.Occupants.
		// This ensures a fair initiative over subsequent rounds, otherwise we end up with
		// unfair initiatives like A B B A, where B gets two turns in a row over A
		if mobI.Stat(STAT_INITIATIVE) == mobJ.Stat(STAT_INITIATIVE) {
			return false
		}

		return mobI.Stat(STAT_INITIATIVE) > mobJ.Stat(STAT_INITIATIVE)
	})

	return occupants
}

func (room *Room) createCorpse(world *World, mob *Mob) {
	var corpse Chest
	if mob.IsPlayer() {
		mob.Character.dumpEquipment(world)
		corpse = NewPlayerCorpse(mob.Character)
	} else {
		corpse = NewCorpse(mob.Name, &mob.Npc.data.loot)
	}
	room.Chests = append(room.Chests, corpse)
}

func (room *Room) grantExperienceFrom(world *World, deadMob *Mob) {
	// Don't grant experience for non-NPC kills
	if !deadMob.IsNpc() {
		return
	}

	// Gather a list of all player mobs
	players := make([]*Mob, 0, len(room.Occupants))
	for index := range room.Occupants {
		occupant := world.Mobs.Get(room.Occupants[index])
		if occupant.IsPlayer() {
			players = append(players, occupant)
		}
	}

	// Nobody is here to get the experience, such as when poison kills an NPC after its attacker left
	if len(players) == 0 {
		return
	}

	expPerPlayer := deadMob.Npc.data.experienceWorth / int32(len(players))
	for _, player := range players {
		player.Character.grantExperience(world, expPerPlayer)
	}
}

func (position RoomPosition) String() string {
	return fmt.Sprintf("<%d, %d, %d>", position.X, position.Y, position.Z)
}
