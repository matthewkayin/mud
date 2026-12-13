package scenarios

import (
	"testing"
)

// In testdata/movement, the South Room (the start room) and the North Room (north of it) are empty, so the only
// messages a step produces come from the players in them.
//
// A player who walks into a room sees the movement narration ("You moved into <room>." and the room's description).
// The players already in that room see "<name> entered the room.".

func TestWalkingPlayerDoesNotSeeTheirOwnEntrance(test *testing.T) {
	_, alice, _ := newMovementGame(test)

	alice.do("north")
	alice.expectSaw("You moved into North Room.")
	alice.expectNotSaw("Alice entered the room.")
}

func TestPlayersInTheNewRoomSeeTheEntrance(test *testing.T) {
	_, alice, bob := newMovementGame(test)

	bob.do("north")
	bob.expectSaw("You moved into North Room.")

	alice.do("north")
	bob.expectSaw("Alice entered the room.")
	alice.expectSaw("You moved into North Room.")
	alice.expectNotSaw("Alice entered the room.")
}

// HELPERS

// Logs Alice and Bob, both human warriors, in to the South Room
func newMovementGame(test *testing.T) (*testGame, *testClient, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/movement", 1)
	alice := game.connect("alice")
	alice.createCharacter("Alice", "human", "warrior")
	alice.login("Alice")
	bob := game.connect("bob")
	bob.createCharacter("Bob", "human", "warrior")
	bob.login("Bob")

	game.tick(1)

	return game, alice, bob
}
