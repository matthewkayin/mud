package scenarios

import (
	"mud/world"
	"testing"
)

// In testdata/wandering, three rooms run east in a line: Room 1 (the start room), Room 2 and Room 3. Rooms 1 and 2 are
// in zone "A" and Room 3 is in zone "B". Room 2 spawns a neutral Wolf (30 HP, 1 damage, 100 accuracy) that wanders.
// A wandering NPC only walks into rooms in its own zone, so the wolf's path is always Room 2, Room 1, Room 2, ...

// A wandering NPC takes one step every minute (60 seconds at 3 seconds per update)
const WANDER_STEP_UPDATES = 20

func TestWanderingNpcStaysInItsZone(test *testing.T) {
	game, players := newWanderingGame(test, "Stayer", "Traveler")
	stayer := players[0]
	traveler := players[1]

	// The traveler passes the wolf in Room 2 on the way to Room 3
	traveler.do("east")
	traveler.expectSaw("Wolf is here.")
	traveler.do("east")
	traveler.expectSaw("You moved into Room 3")

	// Within a minute the wolf wanders into Room 1, and the stayer is told without looking
	stayer.tickUntilSaw("Wolf entered the room.", WANDER_STEP_UPDATES)

	// A minute later it wanders out again
	stayer.tickUntilSaw("Wolf left the room.", WANDER_STEP_UPDATES)

	// The wolf keeps wandering between Rooms 1 and 2, but never crosses into zone B
	game.tick(10 * WANDER_STEP_UPDATES)
	stayer.expectSaw("Wolf entered the room.")
	traveler.expectNotSaw("Wolf entered the room.")
}

func TestWanderingNpcDoesNotLeaveDuringCombat(test *testing.T) {
	game, players := newWanderingGame(test, "Hero")
	player := players[0]

	player.tickUntilSaw("Wolf entered the room.", WANDER_STEP_UPDATES)

	// About 50 seconds later, the wolf is a few updates away from wandering off
	game.tick(17)

	// Hitting the wolf gives it threat on Hero, so it's in combat even after Hero stops
	player.do("attack wolf")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.tick(1)
	player.expectSawHit("Hero", "Wolf")
	player.do("stop")
	player.expectSaw("Hero stopped attacking Wolf")

	// About 20 seconds later, past when it would have left, the wolf is still here and fighting
	game.tick(7)
	player.expectSawAttack("Wolf", "Hero")
	player.expectNotSaw("Wolf left the room.")

	player.do("look")
	player.expectSaw("Wolf is here.")
}

// HELPERS

// Logs in a human warrior with each name to Room 1, then runs the first update, which spawns the wolf in Room 2
func newWanderingGame(test *testing.T, names ...string) (*testGame, []*testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/wandering", 1)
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
