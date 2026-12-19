package scenarios

import (
	"mud/world"
	"testing"
)

// The base warrior has the Stances skill and the base priest doesn't. The refusal tests use testdata/arena. The tome
// tests use testdata/stances, whose Training Hall holds two Guard Stance Tomes; using one teaches Guard Stance.

func newStanceGame(test *testing.T, class string) *testClient {
	game := newTestGame(test, "testdata/arena", 1)
	player := game.connect("alice")
	player.createCharacter("Hero", "human", class)
	player.login("Hero")
	return player
}

func TestStanceNeedsTheStancesSkill(test *testing.T) {
	player := newStanceGame(test, "priest")

	player.do("stance guard")
	player.expectSaw("You don't know how to do that.")
	player.do("stance none")
	player.expectSaw("You don't know how to do that.")
	player.do("stance")
	player.expectSaw("You don't know how to do that.")
}

func TestStanceNeedsAStanceName(test *testing.T) {
	player := newStanceGame(test, "warrior")

	player.do("stance")
	player.expectSaw("You must specify a stance, or say 'stance none'.")
	player.do("stance sleepy")
	player.expectSaw("There is no stance called 'sleepy'.")
}

func TestStanceMustBeKnown(test *testing.T) {
	player := newStanceGame(test, "warrior")

	player.do("stance berzerker")
	player.expectSaw("You don't know Berzerker.")
	player.expectNotSaw("You take up")

	// Names ignore case
	player.do("stance GUARD")
	player.expectSaw("You don't know Guard.")
	player.expectNotSaw("You take up")
}

func TestStanceNoneIsAlwaysAllowed(test *testing.T) {
	player := newStanceGame(test, "warrior")

	player.do("stance none")
	player.expectSaw("You leave your stance.")
}

func newStanceTomeGame(test *testing.T, class string) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/stances", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", class)
	player.login("Hero")

	// Wait for the first update so that the room's loot is filled
	game.tick(1)

	player.do("take all")
	player.expectSaw("Guard Stance Tome")

	return game, player
}

func TestStanceTomeTeachesGuardStance(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("stance guard")
	player.expectSaw("You don't know Guard.")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard!")

	player.do("stance guard")
	player.expectSaw("You take up Guard.")

	// Only the taught stance is known
	player.do("stance berzerker")
	player.expectSaw("You don't know Berzerker.")

	player.do("stance none")
	player.expectSaw("You leave your stance.")
}

func TestStanceTomeTwiceSaysAlreadyKnown(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard!")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You already know Guard.")
	player.expectNotSaw("You learned")
}

func TestKnownStancesAreSavedWithTheCharacter(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard!")

	// Logging out saves the character. Reload every save from disk, so Hero logs back in from the save file
	player.do("logout")
	err := game.world.LoadCharacters()
	if err != nil {
		test.Fatalf("Failed to reload character saves: %s", err.Error())
	}
	player.login("Hero")

	player.do("stance guard")
	player.expectSaw("You take up Guard.")
}

// The hook doesn't check the skill, so anyone can learn a stance, but only those with Stances can take one
func TestStanceTomeDoesNotGrantTheSkill(test *testing.T) {
	game, player := newStanceTomeGame(test, "priest")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard!")

	player.do("stance guard")
	player.expectSaw("You don't know how to do that.")
}

// Stance names are fuzzy matched against every stance, known or not
func TestStanceShortNames(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard!")

	player.do("stance g")
	player.expectSaw("You take up Guard.")
	player.do("stance GUA")
	player.expectSaw("You take up Guard.")
	player.do("stance n")
	player.expectSaw("You leave your stance.")

	// Short names of unknown stances still say which stance was meant
	player.do("stance berz")
	player.expectSaw("You don't know Berzerker.")
	player.do("stance duel")
	player.expectSaw("You don't know Dueling.")
}

func TestStanceAmbiguousName(test *testing.T) {
	player := newStanceGame(test, "warrior")

	// "e" is in none, Berzerker and Dueling
	player.do("stance e")
	player.expectSaw("There are multiple stances matching the name 'e'.")
	player.expectNotSaw("You take up")
	player.expectNotSaw("You leave your stance.")
}

func TestCurrentStanceIsSavedWithTheCharacter(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.do("stance guard")
	player.expectSaw("You take up Guard.")

	// Reload every save from disk, so the stance must come from the save file
	player.do("logout")
	err := game.world.LoadCharacters()
	if err != nil {
		test.Fatalf("Failed to reload character saves: %s", err.Error())
	}
	character, exists := game.world.GetCharacterIfExists("Hero")
	if !exists {
		test.Fatalf("Hero is missing after reloading saves")
	}
	if character.Stance != world.STANCE_GUARD {
		test.Fatalf("expected Hero to be in Guard after reloading, got %s", world.StanceToString(character.Stance))
	}

	// Logging back in keeps the stance
	player.login("Hero")
	if character.Stance != world.STANCE_GUARD {
		test.Fatalf("expected Hero to be in Guard after logging in, got %s", world.StanceToString(character.Stance))
	}
}
