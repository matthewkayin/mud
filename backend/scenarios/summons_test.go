package scenarios

import (
	"mud/world"
	"testing"
)

// Summons are named after their master, such as Hero's Skeleton. In testdata/summons, Room 1 (the start room) has exits
// east to Room 2 and north to the Arena, and 2 Bone Whistles on the floor. Using a Bone Whistle calls world.mob_summon
// to summon a stationary Skeleton for 5 updates. The Skeleton is friendly and the Ghoul is hostile; neither is spawned
// by a room. The Arena has a hostile Goblin. The Ghoul and the Goblin never die and barely hurt. Hero, a human warrior,
// has 90 max health, so 'wimpy 100' flees as soon as Hero is in combat

func TestFriendlySummonDoesNotAttack(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	hero.do("look")
	hero.expectSaw("Hero's Skeleton is here.")
	hero.do("look at skeleton")
	hero.expectSaw("They appear friendly.")

	game.tick(10)
	hero.expectNotSawAttack("Hero's Skeleton", "Hero")
}

func TestSummonVanishesWhenLifetimeEnds(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	// The Skeleton lasts 5 updates after the one it was summoned in
	summon(test, game, hero, 5, world.NPC_MOVEMENT_TYPE_STATIONARY)
	game.tick(4)
	hero.expectNotSaw("Hero's Skeleton vanishes into the ether.")
	game.tick(1)
	hero.expectSaw("Hero's Skeleton vanishes into the ether.")

	hero.do("look")
	hero.expectNotSaw("Hero's Skeleton is here.")
}

func TestSummonVanishesWhenMasterLogsOut(test *testing.T) {
	game, players := newSummonsGame(test, "Master", "Watcher")
	master := players[0]
	watcher := players[1]

	summon(test, game, master, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	master.disconnect()
	game.tick(1)
	watcher.expectSaw("Master's Skeleton vanishes into the ether.")

	watcher.do("look")
	watcher.expectNotSaw("Skeleton")
}

func TestSummonStaysWhenMasterLeavesRoom(test *testing.T) {
	game, players := newSummonsGame(test, "Master", "Watcher")
	master := players[0]
	watcher := players[1]

	summon(test, game, master, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	master.do("east")
	master.expectNotSaw("Master's Skeleton entered the room.")

	game.tick(10)
	watcher.expectNotSaw("Master's Skeleton vanishes into the ether.")
	watcher.do("look")
	watcher.expectSaw("Master's Skeleton is here.")
}

func TestItemSummonsWithLua(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	hero.do("take all")
	hero.expectSaw("2 Bone Whistle")
	hero.do("use whistle")
	game.tick(1)
	hero.expectSaw("Hero used Bone Whistle!")
	hero.do("look")
	hero.expectSaw("Hero's Skeleton is here.")

	// Hero uses one whistle, then goes idle, keeping the other
	game.tick(1)
	hero.expectNotSaw("Hero used Bone Whistle!")
	hero.expectInventoryView("Bone Whistle", 1)

	// The Skeleton lasts 5 updates after the one it was summoned in
	game.tick(3)
	hero.expectNotSaw("Hero's Skeleton vanishes into the ether.")
	game.tick(1)
	hero.expectSaw("Hero's Skeleton vanishes into the ether.")
}

func TestDeadSummonVanishesWithoutCorpse(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	skeleton := summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	game.world.Mobs.Get(skeleton).Health = 0
	game.tick(1)
	hero.expectSaw("Hero's Skeleton vanishes into the ether.")

	hero.do("look")
	hero.expectNotSaw("Skeleton")
}

func TestFollowingSummonFollowsMaster(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_FOLLOW)
	hero.do("east")
	hero.expectSaw("You moved into Room 2.")
	hero.expectSaw("Hero's Skeleton entered the room.")

	hero.do("look")
	hero.expectSaw("Hero's Skeleton is here.")
}

func TestSummonsOfFollowingSummonsFollow(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	skeleton := summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_FOLLOW)
	if !game.world.SpawnSummon("skeleton", skeleton, 100, world.NPC_MOVEMENT_TYPE_FOLLOW) {
		test.Fatalf("The Skeleton couldn't summon a Skeleton.")
	}
	game.tick(1)

	hero.do("east")
	hero.expectSaw("Hero's Skeleton entered the room.")
	hero.expectSaw("Hero's Skeleton's Skeleton entered the room.")
}

func TestFollowingSummonStaysWhenMasterFlees(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_FOLLOW)
	hero.do("wimpy 100")
	hero.do("north")
	hero.expectSaw("You moved into Arena.")
	hero.expectSaw("Hero's Skeleton entered the room.")

	game.tick(1)
	hero.expectSaw("You panic and flee south!")
	hero.expectNotSaw("Hero's Skeleton entered the room.")

	hero.do("look")
	hero.expectSaw("You are in Room 1.")
	hero.expectNotSaw("Skeleton")
}

// The Skeleton's and Goblin's hail dialog says who world.npc_get_master returns for them
func TestLuaGetsSummonsMaster(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	hero.do("talk to skeleton")
	hero.expectSaw("Hero's Skeleton: I serve Hero.")

	hero.do("north")
	hero.do("talk to goblin")
	hero.expectSaw("Goblin: I serve no one.")
}

// A summon takes its disposition from its data, so a hostile summon attacks players, even its master, and players can
// attack it
func TestHostileSummonActsHostile(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summonNpc(test, game, hero, "ghoul", "Ghoul", 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	hero.do("look at ghoul")
	hero.expectSaw("They appear hostile.")
	hero.tickUntilSawAttack("Hero's Ghoul", "Hero", 5)

	hero.do("attack ghoul")
	hero.expectNotSaw("Hero's Ghoul is not an enemy.")
	hero.tickUntilSawAttack("Hero", "Hero's Ghoul", 5)
}

func TestFriendlySummonAttacksHostileNpcOnSight(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_FOLLOW)
	hero.do("north")
	hero.expectSaw("Hero's Skeleton entered the room.")
	hero.tickUntilSawAttack("Hero's Skeleton", "Goblin", 5)
}

// Hero leaves the Skeleton and the Ghoul alone in Room 1. The Ghoul acts first, before the Skeleton can give it any
// threat, so it attacks the Skeleton only because it is a friendly summon
func TestHostileNpcAttacksFriendlySummonOnSight(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	skeleton := summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	ghoul := summonNpc(test, game, hero, "ghoul", "Ghoul", 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	hero.do("east")
	hero.expectSaw("You moved into Room 2.")

	game.tick(1)
	if game.world.Mobs.Get(ghoul).Target.Value != skeleton {
		test.Fatalf("Hero's Ghoul didn't attack Hero's Skeleton on sight.")
	}
}

func TestHostileSummonsAndHostileNpcsDoNotFight(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summonNpc(test, game, hero, "ghoul", "Ghoul", 100, world.NPC_MOVEMENT_TYPE_FOLLOW)
	hero.do("north")
	hero.expectSaw("Hero's Ghoul entered the room.")

	game.tick(10)
	hero.expectNotSawAttack("Hero's Ghoul", "Goblin")
	hero.expectNotSawAttack("Goblin", "Hero's Ghoul")
}

func TestFriendlyAndHostileSummonsFight(test *testing.T) {
	game, players := newSummonsGame(test, "Hero")
	hero := players[0]

	summon(test, game, hero, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	summonNpc(test, game, hero, "ghoul", "Ghoul", 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	hero.tickUntilSawAttack("Hero's Skeleton", "Hero's Ghoul", 5)
}

func TestFriendlySummonsDoNotFightEachOther(test *testing.T) {
	game, players := newSummonsGame(test, "Master", "Watcher")
	master := players[0]
	watcher := players[1]

	summon(test, game, master, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	summon(test, game, watcher, 100, world.NPC_MOVEMENT_TYPE_STATIONARY)
	game.tick(10)
	master.expectNotSawAttack("Master's Skeleton", "Watcher's Skeleton")
	master.expectNotSawAttack("Watcher's Skeleton", "Master's Skeleton")
}

// HELPERS

// Logs in a human warrior with each name to Room 1
func newSummonsGame(test *testing.T, names ...string) (*testGame, []*testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/summons", 1)
	players := make([]*testClient, 0, len(names))
	for _, name := range names {
		player := game.connect(name)
		player.createCharacter(name, "human", "warrior")
		player.login(name)
		players = append(players, player)
	}

	game.tick(1)
	return game, players
}

// Summons a Skeleton for master that lasts lifetime updates, then runs the update that spawns it, and returns it
func summon(test *testing.T, game *testGame, master *testClient, lifetime int, movement world.NpcMovementType) world.MobHandle {
	test.Helper()
	return summonNpc(test, game, master, "skeleton", "Skeleton", lifetime, movement)
}

// Summons the NPC npcId, whose data names it name, for master, then runs the update that spawns it, and returns it
func summonNpc(test *testing.T, game *testGame, master *testClient, npcId string, name string, lifetime int, movement world.NpcMovementType) world.MobHandle {
	test.Helper()

	masterRoom := -1
	masterName := ""
	for roomIndex, room := range game.world.Rooms {
		for _, handle := range room.Occupants {
			mob := game.world.Mobs.Get(handle)
			if mob.IsPlayer() && mob.Character.PlayerKey == master.key {
				masterName = mob.Name
				if !game.world.SpawnSummon(npcId, handle, lifetime, movement) {
					test.Fatalf("Couldn't summon %s for %s.", name, master.key)
				}
				masterRoom = roomIndex
			}
		}
	}
	if masterRoom == -1 {
		test.Fatalf("%s has no mob.", master.key)
	}

	// Summons are named after their master
	game.tick(1)
	summonName := masterName + "'s " + name
	for _, handle := range game.world.Rooms[masterRoom].Occupants {
		if game.world.Mobs.Get(handle).Name == summonName {
			return handle
		}
	}
	test.Fatalf("No %s appeared for %s.", summonName, master.key)
	return world.MobHandle{}
}
