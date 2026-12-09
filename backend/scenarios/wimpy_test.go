package scenarios

import (
	"testing"
)

// These tests use testdata/escape (see escape_test.go). Hero, a human warrior, has 90 max health. The wimpy setting is a
// percent of max health, so 'wimpy 100' keeps wimpy triggered whenever Hero is in combat, without waiting for damage.
// Wimpy flees back the way Hero came.

func TestWimpySettingIsShownAndChanged(test *testing.T) {
	_, player := newEscapeGame(test)

	player.do("wimpy")
	player.expectSaw("You do not automatically flee combat at any health threshold.")

	player.do("wimpy 30")
	player.expectSaw("You will automatically flee when your health is at or below 30%.")
	player.do("wimpy")
	player.expectSaw("You automatically flee combat when you are at or below 30% health.")

	player.do("wimpy off")
	player.expectSaw("You no longer automatically flee combat.")
	player.do("wimpy")
	player.expectSaw("You do not automatically flee combat at any health threshold.")

	player.do("wimpy 30")
	player.do("wimpy 0")
	player.expectSaw("You no longer automatically flee combat.")

	// Out of range values are refused and leave the setting as it was
	player.do("wimpy 20")
	player.do("wimpy 101")
	player.expectSaw("You must specify a percent between 0 and 100.")
	player.do("wimpy -5")
	player.expectSaw("You must specify a percent between 0 and 100.")
	player.do("wimpy lots")
	player.expectSaw("Usage: wimpy [percent|off]")
	player.do("wimpy")
	player.expectSaw("You automatically flee combat when you are at or below 20% health.")
}

func TestWimpyFleesWhenLowAndInCombat(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("wimpy 100")
	player.do("north")
	player.expectSaw("You moved into Arena.")

	// Hero has full escape chance and the Goblin isn't sticky, so the first flee always works
	game.tick(1)
	player.expectSaw("You panic and flee south!")
	player.do("look")
	player.expectSaw("You are in Hallway.")

	// Out of combat in the Hallway, wimpy stops
	game.tick(5)
	player.expectNotSaw("You panic")
}

func TestWimpyFleesOnceDamageReachesTheCutoff(test *testing.T) {
	game, player := newEscapeGame(test)

	// 99% of 90 is 89.1, so Hero flees only after the Goblin hits
	player.do("wimpy 99")
	player.do("north")
	game.tick(1)
	player.expectNotSaw("You panic")

	player.tickUntilSaw("You panic and flee south!", 50)
	status := expectStatus(test, player)
	if status.Health > 89 {
		test.Fatalf("Expected Hero to flee only at or below 89 HP, but Hero has %d HP.\n%s", status.Health, player.transcript())
	}
}

func TestWimpyDoesNotFleeOutOfCombat(test *testing.T) {
	game, player := newEscapeGame(test)

	// The Cow is neutral, so Hero isn't in combat in the Garden
	player.do("wimpy 100")
	player.do("south")
	player.expectSaw("You moved into Garden.")

	game.tick(10)
	player.expectNotSaw("You panic")
}

func TestWimpyDoesNotFleeAboveTheCutoff(test *testing.T) {
	game, player := newEscapeGame(test)

	// 1% of 90 is 0.9, and the Goblin deals 1 damage, so 10 updates can't bring Hero from 90 HP down to it
	player.do("wimpy 1")
	player.do("north")
	game.tick(10)
	player.expectNotSaw("You panic")
}

func TestWimpyRetriesOnTheInterval(test *testing.T) {
	game, player := newEscapeGame(test)

	// The Sticky Slime makes every escape fail, and the Bog's only exit is west
	player.do("wimpy 100")
	player.do("east")
	player.expectSaw("You moved into Bog.")

	// The first attempt comes on the first update
	game.tick(1)
	player.expectSaw("You panic and flee west!")
	player.expectSaw("Hero tried to escape")

	// Then nothing for the next 3 updates
	game.tick(3)
	player.expectNotSaw("You panic")

	// And another attempt on the 4th
	game.tick(1)
	player.expectSaw("You panic and flee west!")
	player.expectSaw("Hero tried to escape")
}

func TestWimpyIsSavedWithTheCharacter(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("wimpy 25")
	player.do("logout")

	// Logging out saves the character. Reload every save from disk, so Hero logs back in from the save file
	err := game.world.LoadCharacters()
	if err != nil {
		test.Fatalf("Failed to reload character saves: %s", err.Error())
	}
	player.login("Hero")

	player.do("wimpy")
	player.expectSaw("You automatically flee combat when you are at or below 25% health.")
}

// The countdown lives on the Character, not the connection, so reconnecting doesn't give a free flee attempt
func TestWimpyCountdownSurvivesReconnecting(test *testing.T) {
	game, player := newEscapeGame(test)

	// The Sticky Slime makes every escape fail, and the Bog's only exit is west
	player.do("wimpy 100")
	player.do("east")
	player.expectSaw("You moved into Bog.")
	game.tick(1)
	player.expectSaw("You panic and flee west!")
	player.expectSaw("Hero tried to escape")

	// Reconnect. Hero logs back in to the Bog, still in combat
	player.disconnect()
	player = game.connect("player")
	player.login("Hero")

	// The countdown carries on from where it was: nothing for the next 3 updates, then an attempt on the 4th
	game.tick(3)
	player.expectNotSaw("You panic")
	game.tick(1)
	player.expectSaw("You panic and flee west!")
}

// The setting stays on the Character through a reconnect without reloading saves
func TestWimpySettingSurvivesReconnecting(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("wimpy 25")
	player.disconnect()
	player = game.connect("player")
	player.login("Hero")

	player.do("wimpy")
	player.expectSaw("You automatically flee combat when you are at or below 25% health.")
}

// The Arena has exits north (the Pit) and south (the Hallway)
func TestWimpyFleesBackTheWayItCame(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("wimpy 100")
	player.do("north")
	player.expectSaw("You moved into Arena.")
	game.tick(1)
	player.expectSaw("You panic and flee south!")

	// Come in from the Pit instead. Wait out the escape cooldown first
	player.do("wimpy off")
	game.tick(10)
	player.do("north")
	player.do("north")
	player.expectSaw("You moved into Pit.")
	player.do("wimpy 100")

	// Several times, so a random pick would very likely go south at least once
	for range 3 {
		game.tick(10)
		player.do("south")
		player.expectSaw("You moved into Arena.")
		game.tick(1)
		player.expectSaw("You panic and flee north!")
		player.do("look")
		player.expectSaw("You are in Pit.")
	}
}
