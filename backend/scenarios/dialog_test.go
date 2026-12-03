package scenarios

import (
	"testing"
)

// In testdata/dialog, the Tavern holds a Barkeep and a Guard, and the Street (north) is empty. The Barkeep talks about
// ale (also called beer or drink) and rumors, and the Guard talks about a secret. Each line of dialog is different, so
// the speaker and subject of every reply can be told apart.

func TestDialogTalkToNpcHails(test *testing.T) {
	_, player := newDialogGame(test)

	player.do("talk to barkeep")
	player.expectSaw("Barkeep: Welcome, traveler! Ask me about ale or rumors.")
}

func TestDialogTalkAboutWithoutConversation(test *testing.T) {
	_, player := newDialogGame(test)

	player.do("talk about ale")
	player.expectSaw("You are not currently talking to anyone.")
	player.expectNotSaw("Our ale is the finest in town.")
}

func TestDialogUnknownSubjectFallsBackToDefault(test *testing.T) {
	_, player := newDialogGame(test)

	player.do("talk to barkeep")
	player.expectSaw("Barkeep: Welcome, traveler!")

	player.do("talk about dragons")
	player.expectSaw("Barkeep: I don't know anything about that.")
}

func TestDialogTalkAboutFollowsUpWithNpc(test *testing.T) {
	_, player := newDialogGame(test)

	player.do("talk to barkeep")
	player.expectSaw("Barkeep: Welcome, traveler!")

	// Follow-ups go to the Barkeep, and each subject gets its own reply
	player.do("talk about ale")
	player.expectSaw("Barkeep: Our ale is the finest in town.")
	player.expectNotSawAll("Guard:", "I don't know anything about that.")

	player.do("talk about rumors")
	player.expectSaw("Barkeep: They say the guard knows a secret.")
	player.expectNotSawAll("Guard:", "Our ale is the finest in town.", "I don't know anything about that.")
}

func TestDialogSubjectAliases(test *testing.T) {
	_, player := newDialogGame(test)

	player.do("talk to barkeep")
	player.expectSaw("Barkeep: Welcome, traveler!")

	player.do("talk about beer")
	player.expectSaw("Barkeep: Our ale is the finest in town.")

	player.do("talk about drink")
	player.expectSaw("Barkeep: Our ale is the finest in town.")
}

func TestDialogTalkAboutFailsAfterLeavingRoom(test *testing.T) {
	_, player := newDialogGame(test)

	player.do("talk to barkeep")
	player.expectSaw("Barkeep: Welcome, traveler!")

	player.do("north")
	player.expectSaw("Street")

	player.do("talk about ale")
	player.expectSaw("The person you were talking to is no longer here.")
	player.expectNotSaw("Our ale is the finest in town.")
}

func TestDialogTalkToAboutJumpsToSubject(test *testing.T) {
	_, player := newDialogGame(test)

	// Skips the hail even though Hero hasn't talked to anyone yet
	player.do("talk to guard about secret")
	player.expectSaw("Guard: The password is swordfish.")
	player.expectNotSaw("Move along, citizen.")

	// Follow-ups go to the Guard, so the Barkeep's subject gets the Guard's default reply
	player.do("talk about ale")
	player.expectSaw("Guard: I have nothing to say about that.")
	player.expectNotSawAll("Barkeep:", "Our ale is the finest in town.")
}

func newDialogGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/dialog", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the NPCs are spawned
	game.tick(1)

	return game, player
}
