package scenarios

import (
	"testing"
)

// testdata/levels has two rooms. The Study (the start room) is a safe zone holding an Iron Mace, a Healing Draught and a
// Scroll of Mend, which each require level 2, and a Spellbook of Mend, whose spell requires level 2. The Pit, to its
// north, has a neutral 1 HP Pinata worth enough experience to reach level 2.

// Creates and logs in a priest, then waits for the first update and takes everything in the Study
func newLevelsGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/levels", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "priest")
	player.login("Hero")
	game.tick(1)

	for _, item := range []string { "iron mace", "healing draught", "scroll of mend", "spellbook of mend" } {
		player.do("take " + item)
		player.expectSaw("You took")
	}

	return game, player
}

func TestLevelRequirementsAreShown(test *testing.T) {
	_, player := newLevelsGame(test)

	player.do("look at mace")
	player.expectSaw("Requires level 2.")
	player.do("look at draught")
	player.expectSaw("Requires level 2.")
	player.do("look at scroll")
	player.expectSaw("Requires level 2.")

	// A spellbook shows its spell's level
	player.do("look at spellbook")
	player.expectSaw("Requires level 2.")
}

func TestLevelRequirementsRefuseLowLevelCharacters(test *testing.T) {
	game, player := newLevelsGame(test)

	player.do("equip mace in main hand")
	player.expectSaw("You must be level 2 to equip Iron Mace.")
	player.do("use draught")
	player.expectSaw("You must be level 2 to use Healing Draught.")
	player.do("use scroll on self")
	player.expectSaw("You must be level 2 to use Scroll of Mend.")
	player.do("use spellbook")
	player.expectSaw("You must be level 2 to learn Mend.")

	// Nothing was queued
	game.tick(1)
	player.expectNotSawAll("You drink the draught.", "Hero is mended.")
}

func TestLevelRequirementsAllowCharactersAtTheLevel(test *testing.T) {
	game, player := newLevelsGame(test)

	player.do("north")
	player.do("attack pinata")
	player.tickUntilSaw("Level up! You are now level 2.", 30)
	player.do("south")

	player.do("equip mace in main hand")
	player.expectSaw("You equipped Iron Mace")

	player.do("use spellbook")
	player.expectSaw("You learned Mend!")
	player.do("study mend")
	player.expectSaw("Requires level 2.")

	player.do("use draught")
	game.tick(1)
	player.expectSaw("You drink the draught.")

	player.do("use scroll on self")
	game.tick(1)
	player.expectSaw("Hero is mended.")
}
