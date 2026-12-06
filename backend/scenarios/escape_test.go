package scenarios

import (
	"testing"

	"mud/world"
)

// In testdata/escape, the Hallway (the start room) is empty and connects to three rooms. The Arena (north) has a hostile
// Goblin with no stickiness. The Bog (east) has a hostile Sticky Slime (stickiness 100) and a hostile Rat (no
// stickiness). The Garden (south) has a neutral Cow. The Den (west) has a neutral Bull with high initiative, then a
// hostile Goblin. Every NPC has 1000 HP and deals 1 damage, so nothing dies.
//
// The escape chance is escapeChance * (1 - highest enemy stickiness / 100). With full escape chance and no stickiness
// it is exactly 1, and with an escape chance of 0 or stickiness 100 it is exactly 0, so most of these tests need no
// forced results.

func TestEscapeFromMonsterWithoutStickiness(test *testing.T) {
	_, player := newEscapeGame(test)

	player.do("north")
	player.expectSaw("You moved into Arena.")

	// Full escape chance and a Goblin with no stickiness always lets Hero get away
	player.do("south")
	player.expectSaw("You moved into Hallway.")
	player.expectNotSaw("tried to escape")
}

func TestEscapeChanceDropsAfterEachAttemptAndRecovers(test *testing.T) {
	game, player := newEscapeGame(test)

	// The first escape works, but drops Hero's escape chance to 0
	player.do("north")
	player.do("south")
	player.expectSaw("You moved into Hallway.")

	// Running again right away fails, and the whole room is told
	player.do("north")
	player.do("south")
	player.expectSaw("Hero tried to escape, but Goblin stopped them.")
	player.expectNotSaw("You moved into Hallway.")

	// Escape chance recovers by 0.1 each update, so it's full again after 10
	game.tick(10)
	player.do("south")
	player.expectSaw("You moved into Hallway.")
}

func TestStickiestEnemyDecidesEscape(test *testing.T) {
	_, player := newEscapeGame(test)

	// Hero has full escape chance, but the Sticky Slime's 100 stickiness wins over the Rat's 0
	player.do("east")
	player.expectSaw("You moved into Bog.")
	player.do("west")
	player.expectSaw("Hero tried to escape, but Sticky Slime stopped them.")

	player.do("look")
	player.expectSaw("You are in Bog.")
}

func TestNoEscapeRollOutOfCombat(test *testing.T) {
	_, player := newEscapeGame(test)

	// The Cow is neutral and not angry at Hero, so leaving the Garden never rolls. If it did, the first roll would drop
	// Hero's escape chance to 0 and the second time leaving would fail
	for range 3 {
		player.do("south")
		player.expectSaw("You moved into Garden.")
		player.do("north")
		player.expectSaw("You moved into Hallway.")
	}
}

func TestFailedEscapeKeepsPlayerInRoom(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("north")
	game.pushCheckResult(world.CHECK_ESCAPE, false)
	player.do("south")
	player.expectSaw("Hero tried to escape, but Goblin stopped them.")

	player.do("look")
	player.expectSaw("You are in Arena.")
}

func TestEscapeBlockerTieGoesToTheAttacker(test *testing.T) {
	game, player := newEscapeGame(test)

	// After one update in the Den, the hostile Goblin is attacking Hero
	player.do("west")
	player.expectSaw("You moved into Den.")
	game.tick(1)
	player.expectSawAttack("Goblin", "Hero")

	// Hitting the Bull makes it an enemy. It took its turn before Hero's hit landed, so it isn't attacking Hero yet
	player.do("attack bull")
	player.tickUntilSawHit("Hero", "Bull", 30)
	player.expectNotSawAttack("Bull", "Hero")

	// Neither is sticky and the Bull entered the room first, but the Goblin is attacking Hero, so it's the one named
	game.pushCheckResult(world.CHECK_ESCAPE, false)
	player.do("east")
	player.expectSaw("Hero tried to escape, but Goblin stopped them.")
}

// HELPERS

// Logs Hero, a human warrior, in to the Hallway
func newEscapeGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/escape", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the NPCs spawn
	game.tick(1)

	return game, player
}
