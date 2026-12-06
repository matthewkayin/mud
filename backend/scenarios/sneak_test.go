package scenarios

import (
	"mud/world"
	"slices"
	"testing"
)

// testdata/sneak has two rooms: the Hideout, a safe zone holding a Spellbook of Bless, a focus and a Potion, and the
// Den to its east. Each has a neutral Training Dummy with lots of health. Hiding only rolls stealth against enemies,
// so the dummies are what the stealth checks roll against: player characters never count as observers.

type sneakCharacter struct {
	name string
	class string
}

// Creates and logs in each character, then waits for the first update so that the dummies and the Hideout's loot spawn.
// Characters connected before the update are in the room's occupants ahead of the dummy
func newSneakGame(test *testing.T, characters ...sneakCharacter) (*testGame, []*testClient) {
	test.Helper()

	sneakGame := newTestGame(test, "testdata/sneak", 1)
	clients := make([]*testClient, 0, len(characters))
	for _, character := range characters {
		client := sneakGame.connect(character.name)
		client.createCharacter(character.name, "human", character.class)
		client.login(character.name)
		clients = append(clients, client)
	}

	sneakGame.tick(1)
	return sneakGame, clients
}

// Has the priest learn and prepare Bless. The priest must be in the Hideout, which is a safe zone
func prepareBless(priest *testClient) {
	priest.testgame.t.Helper()

	priest.do("take bless")
	priest.do("take focus")
	priest.do("equip focus in main hand")
	priest.do("use bless")
	priest.do("prepare bless")
	priest.expectSaw("You prepared Bless")
}

func roomMobNames(client *testClient) []string {
	names := make([]string, 0, len(client.lastRoomMobs))
	for _, roomMob := range client.lastRoomMobs {
		names = append(names, roomMob.Name)
	}
	return names
}

func expectHidden(client *testClient, expected bool) {
	client.testgame.t.Helper()

	if client.lastStatus == nil || client.lastStatus.Hidden != expected {
		client.testgame.t.Fatalf("%s expected status hidden to be %t, got %+v.\n%s", client.key, expected, client.lastStatus, client.transcript())
	}
}

// Scenario 1
func TestSneakOnlyCharactersWithSneakCanHide(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	brute.do("hide")
	brute.expectSaw("You don't know how to do that.")
	expectHidden(brute, false)

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	shade.expectSaw("Shade disappeared into the shadows.")
	expectHidden(shade, true)
}

// Scenario 2
func TestSneakHiddenMobIsInvisibleToOthers(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	brute.do("look")
	brute.expectSaw("Shade")
	brute.do("look at shade")
	brute.expectSaw("Shade is unharmed.")

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	brute.expectSaw("Shade disappeared into the shadows.")
	expectHidden(shade, true)

	brute.do("look")
	brute.expectSaw("Training Dummy")
	brute.expectNotSaw("Shade")
	brute.do("look at shade")
	brute.expectNotSaw("Shade is unharmed.")

	// The hidden mob still sees everyone, itself included
	shade.do("look")
	shade.expectSaw("Brute")
	shade.do("look at brute")
	shade.expectSaw("Brute is unharmed.")
	shade.do("look at self")
	shade.expectSaw("Shade is unharmed.")
	shade.do("look at shade")
	shade.expectSaw("Shade is unharmed.")
}

// Scenario 3
func TestSneakFailedHideStaysVisible(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	game.pushCheckResult(world.CHECK_STEALTH, false)
	shade.do("hide")
	brute.expectSaw("Shade tried to hide, but they were detected!")
	expectHidden(shade, false)

	brute.do("look at shade")
	brute.expectSaw("Shade is unharmed.")
}

// Scenario 4
func TestSneakHiddenMobCantBeTargeted(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Cleric", "priest" }, sneakCharacter{ "Shade", "thief" })
	cleric, shade := clients[0], clients[1]
	prepareBless(cleric)

	cleric.do("cast bless on shade")
	game.tick(1)
	cleric.expectSawAll("Cleric cast Bless!", "Shade received a Blessing of Might!")

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")

	cleric.do("cast bless on shade")
	cleric.expectSaw("No target in the room matches the name 'shade'.")
	game.tick(1)
	cleric.expectNotSaw("Cleric cast Bless!")
}

// Scenario 5
func TestSneakFailedHideCanStillBeTargeted(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Cleric", "priest" }, sneakCharacter{ "Shade", "thief" })
	cleric, shade := clients[0], clients[1]
	prepareBless(cleric)

	cleric.do("cast bless on shade")
	game.tick(1)
	cleric.expectSawAll("Cleric cast Bless!", "Shade received a Blessing of Might!")

	game.pushCheckResult(world.CHECK_STEALTH, false)
	shade.do("hide")
	cleric.expectSaw("Shade tried to hide, but they were detected!")

	cleric.do("cast bless on shade")
	game.tick(1)
	cleric.expectSawAll("Cleric cast Bless!", "Shade's Blessing of Might was extended!")
}

// Scenario 6
func TestSneakHidingBeforeCastResolvesLosesTheCaster(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Cleric", "priest" }, sneakCharacter{ "Shade", "thief" })
	cleric, shade := clients[0], clients[1]
	prepareBless(cleric)

	cleric.do("cast bless on shade")
	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")

	game.tick(1)
	cleric.expectNotSawAll("Cleric cast Bless!", "Shade received a Blessing of Might!")
}

// Scenario 7
func TestSneakHidingDropsAggroUntilRevealed(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	// Fight the Den's dummy, since the Hideout is a safe zone
	brute.do("east")
	shade.do("east")

	shade.do("attack dummy")
	shade.tickUntilSawAttack("Training Dummy", "Shade", 10)
	brute.do("attack dummy")
	brute.tickUntilSawAttack("Brute", "Training Dummy", 5)

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	shade.expectSaw("Shade disappeared into the shadows.")

	// The dummy can't see the thief, so it turns on the warrior, and the hidden thief isn't attacking
	brute.tickUntilSawAttack("Training Dummy", "Brute", 5)
	game.tick(5)
	brute.expectSawAttack("Training Dummy", "Brute")
	brute.expectNotSawAttack("Training Dummy", "Shade")
	brute.expectNotSawAttack("Shade", "Training Dummy")

	brute.do("stop")
	shade.do("attack dummy")
	game.tick(1)
	brute.expectSaw("Shade is no longer hidden.")
	brute.expectSawAttack("Shade", "Training Dummy")
	expectHidden(shade, false)

	// Once the thief's threat is far enough above the warrior's, the dummy switches back
	brute.tickUntilSawAttack("Training Dummy", "Shade", 200)
}

// Scenario 8
func TestSneakRevealAndRevealingActions(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	shade.do("take potion")
	shade.expectSaw("You took")

	shade.do("reveal")
	shade.expectSaw("You are not hidden right now.")

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	shade.expectSaw("Shade disappeared into the shadows.")

	// Already hidden, so there's no roll
	shade.do("hide")
	shade.expectSaw("You are already hidden.")

	shade.do("reveal")
	brute.expectSaw("Shade is no longer hidden.")
	expectHidden(shade, false)
	brute.do("look at shade")
	brute.expectSaw("Shade is unharmed.")

	// Using an item reveals the user
	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	shade.do("use potion")
	game.tick(1)
	brute.expectSawAll("Shade is no longer hidden.", "Shade used Potion!")
	expectHidden(shade, false)
}

// Scenario 9
func TestSneakMovingWhileHidden(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")

	// Rolls against the Den's dummy, and succeeds
	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("east")
	brute.expectNotSaw("Shade left the room.")
	shade.expectNotSaw("Shade entered the room.")
	expectHidden(shade, true)

	game.tick(5)
	shade.expectNotSawAttack("Training Dummy", "Shade")

	// Rolls against the Hideout's dummy on the way back, and succeeds
	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("west")
	brute.expectNotSaw("Shade entered the room.")
	expectHidden(shade, true)

	// This time the Den's dummy notices
	game.pushCheckResult(world.CHECK_STEALTH, false)
	shade.do("east")
	shade.expectSaw("Shade tried to sneak into the room, but they were detected!")
	expectHidden(shade, false)
}

// Scenario 10
func TestSneakHiddenMobLeftOutOfMobsTable(test *testing.T) {
	game, clients := newSneakGame(test, sneakCharacter{ "Brute", "warrior" }, sneakCharacter{ "Shade", "thief" })
	brute, shade := clients[0], clients[1]

	expectRoomMobs := func(client *testClient, expected []string) {
		test.Helper()
		names := roomMobNames(client)
		if !slices.Equal(names, expected) {
			test.Fatalf("%s expected mobs table %v, got %v.", client.key, expected, names)
		}
	}
	expectRoomMobs(brute, []string{ "Brute", "Shade", "Training Dummy" })

	game.pushCheckResult(world.CHECK_STEALTH, true)
	shade.do("hide")
	// Other players get their heartbeat on the next update
	game.tick(1)
	expectRoomMobs(brute, []string{ "Brute", "Training Dummy" })
	expectRoomMobs(shade, []string{ "Brute", "Shade", "Training Dummy" })

	// The occupant after the hidden thief is still the one found
	brute.do("look at dummy")
	brute.expectSaw("Training Dummy is unharmed.")
}
