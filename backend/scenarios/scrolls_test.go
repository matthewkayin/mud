package scenarios

import (
	"testing"
)

// In testdata/scrolls, the Library (the start room) spawns a neutral Training Dummy (15 HP) and its loot is two Scrolls
// of Firebolt. The Hallway (north of the Library) is empty. Firebolt (from the base world) deals 20 base magic damage
// and costs 4 MP, and the scroll casts it without a focus, mana or a prepared spell.

func TestScrollCastsSpellWithoutFocusManaOrPreparation(test *testing.T) {
	_, player := newScrollsGame(test)
	manaBefore := expectStatus(test, player).Mana

	// Hero is a warrior with no focus and no spells, but anyone can use a scroll
	player.do("use scroll on dummy")
	player.tickUntilSaw("Hero used Scroll of Firebolt!", 1)
	player.expectSawAll("A bolt of fire flew from Hero's hands!", "Training Dummy took")

	manaAfter := expectStatus(test, player).Mana
	if manaAfter != manaBefore {
		test.Fatalf("Expected using a scroll to leave Hero's mana at %d, got %d.\n%s", manaBefore, manaAfter, player.transcript())
	}

	// Scrolls stack, and only the one that was used is gone
	player.do("look at scroll in inventory")
	player.expectSawStartingWith("Scroll of Firebolt (Spell Scroll)")
}

func TestScrollWithoutTargetIsRefused(test *testing.T) {
	_, player := newScrollsGame(test)

	player.do("use scroll")
	player.expectSaw("Firebolt is a single-target spell. You must specify a target.")

	player.do("look at scroll in inventory")
	player.expectSawStartingWith("2 Scroll of Firebolt (Spell Scroll)")
}

func TestScrollIsKeptWhenTargetIsGone(test *testing.T) {
	game, player := newScrollsGame(test)

	// Queue the scroll, then leave the dummy behind before Hero's turn comes
	player.do("use scroll on dummy")
	player.do("north")
	game.tick(1)
	player.expectSaw("You couldn't use Scroll of Firebolt because your target is gone.")
	player.expectNotSaw("A bolt of fire flew")

	player.do("look at scroll in inventory")
	player.expectSawStartingWith("2 Scroll of Firebolt (Spell Scroll)")
}

// HELPERS

// Logs Hero, a human warrior, in to the Library and picks up both scrolls
func newScrollsGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/scrolls", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the dummy spawns and the room's loot is filled
	game.tick(1)

	player.do("take all scroll")
	player.expectSaw("You took 2 Scroll of Firebolt from the room.")

	return game, player
}
