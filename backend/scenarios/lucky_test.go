package scenarios

import (
	"testing"

	"mud/world"
)

// A player who fails a hit, crit, evade, deflect or escape roll rolls CHECK_LUCKY (0.5% per LCK). If it passes, the
// failed roll is rolled again, and if that passes the message starts with "<name> got lucky!".
// testdata/arena has a neutral Training Dummy, so only Hero attacks. testdata/escape has a hostile Goblin (Arena,
// north) and a Sticky Slime with 100 stickiness (Bog, east).

func newLuckyArenaGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/arena", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the dummy spawns
	game.tick(1)

	return game, player
}

func TestLuckyHit(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.tick(1)
	player.expectSawStartingWith("Hero got lucky! Hero struck Training Dummy for")
}

func TestLuckyCrit(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.tick(1)
	player.expectSawStartingWith("Hero got lucky! Critical hit! Hero struck Training Dummy for")
}

func TestLuckFailsKeepsTheMiss(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.tick(1)
	player.expectSaw("Training Dummy dodged Hero's attack!")
	player.expectNotSaw("got lucky")

	// The miss isn't rolled again
	if count := game.world.CheckCount(world.CHECK_TO_HIT); count != 1 {
		test.Fatalf("Expected 1 to-hit check, got %d.\n%s", count, player.transcript())
	}
}

func TestLuckyRerollCanMissToo(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	// The lucky roll passes, but the reroll misses too
	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	player.expectSaw("Training Dummy dodged Hero's attack!")
	player.expectNotSaw("got lucky")
}

func TestLuckyEvade(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("north")
	player.expectSaw("You moved into Arena.")

	// The Goblin hits, Hero gets lucky, and the Goblin's reroll misses
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	player.expectSaw("Hero got lucky! Hero dodged Goblin's attack!")
}

func TestLuckyDeflect(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("north")
	player.expectSaw("You moved into Arena.")

	// The Goblin hits and Hero isn't lucky about it, then Hero fails to deflect, gets lucky, and deflects
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_DEFLECT, true)
	game.tick(1)
	player.expectSawStartingWith("Hero got lucky! Goblin's attack glanced off Hero for")
}

func TestLuckyEscape(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("east")
	player.expectSaw("You moved into Bog.")

	// The Sticky Slime always stops Hero, unless Hero gets lucky
	game.pushCheckResult(world.CHECK_ESCAPE, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_ESCAPE, true)
	player.do("west")
	player.expectSaw("Hero got lucky! They slipped past Sticky Slime and escaped!.")
	player.expectSaw("You moved into Hallway.")
}

func TestNpcsDontGetLucky(test *testing.T) {
	game, player := newEscapeGame(test)

	player.do("north")
	player.expectSaw("You moved into Arena.")

	// The Goblin misses, which is a success for Hero, and NPCs never roll for luck on their own failures
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	player.expectSaw("Hero dodged Goblin's attack!")
	game.expectNotChecked(world.CHECK_LUCKY)
}
