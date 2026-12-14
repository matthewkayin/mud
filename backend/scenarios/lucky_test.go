package scenarios

import (
	"testing"

	"mud/world"
)

// A player who fails a check that uses luck (to-hit, crit, deflect, escape, taunt, stealth, concentration), or whose
// attacker passes a to-hit check against them, rolls CHECK_LUCKY (0.5% per LCK). If it passes, the check is rolled
// again, and if the reroll goes the player's way, the room is told "<name> got lucky!" in a message of its own, before
// the outcome's message. A hidden player is the only one told.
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
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.tick(1)
	player.expectSaw("Hero got lucky!")
	player.expectSawStartingWith("Hero struck Training Dummy for")
}

func TestLuckyCrit(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.tick(1)
	player.expectSaw("Hero got lucky!")
	player.expectSawStartingWith("Critical hit! Hero struck Training Dummy for")
}

// Each lucky reroll in one attack gets its own message
func TestLuckyHitAndCritAreBothNarrated(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.tick(1)
	player.expectSaw("Hero got lucky!")
	player.expectSaw("Hero got lucky!")
	player.expectSawStartingWith("Critical hit! Hero struck Training Dummy for")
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

func TestLuckyTaunt(test *testing.T) {
	game, player := newLuckyArenaGame(test)

	player.do("taunt dummy")
	game.pushCheckResult(world.CHECK_TAUNT, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_TAUNT, true)
	game.tick(1)
	player.expectSaw("Hero taunted Training Dummy!")
	player.expectSaw("Hero got lucky!")
	player.expectSaw("Training Dummy is now angry at Hero!")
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
	player.expectSaw("Hero got lucky!")
	player.expectSaw("Hero dodged Goblin's attack!")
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
	player.expectSaw("Hero got lucky!")
	player.expectSawStartingWith("Goblin's attack glanced off Hero for")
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
	player.expectSaw("Hero got lucky!")
	player.expectSaw("You moved into Hallway.")
	player.expectNotSaw("stopped them")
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

// A passed concentration check has no message of its own, so the lucky message says what it was for
func TestLuckyConcentration(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Ranger", "ranger" })
	ranger := clients[0]

	equipLongbow(ranger)
	startAimingAtFastDummy(game, ranger)

	// The dummy hits the ranger, who isn't lucky about the hit or the deflection, but is about their concentration
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.pushCheckResult(world.CHECK_CONCENTRATION, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, true)
	game.tick(1)
	ranger.expectSawHit("Fast Dummy", "Ranger")
	ranger.expectSaw("Ranger got lucky and kept their concentration!")
	ranger.expectSaw("Ranger loosed an arrow!")
	ranger.expectNotSaw("lost their concentration")
}

func TestLuckyHide(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	game.pushCheckResult(world.CHECK_STEALTH, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	brute.expectSaw("Shade got lucky!")
	brute.expectSaw("Shade disappeared into the shadows.")
	expectHidden(shade, true)
}

// A hidden player's luck isn't announced to the room, which would give them away
func TestLuckySneakIsOnlyToldToTheSneaker(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	brute.do("east")

	// The Den's dummy would have noticed Shade, but Shade gets lucky
	game.pushCheckResult(world.CHECK_STEALTH, false)
	game.pushCheckResult(world.CHECK_LUCKY, true)
	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("east")
	shade.expectSaw("Shade got lucky!")
	brute.expectNotSawAll("got lucky", "Shade entered the room.", "detected")
	expectHidden(shade, true)
}
