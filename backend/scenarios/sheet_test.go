package scenarios

import (
	"testing"
)

// The Weapon Rack in testdata/sheet holds Apprenticeship Papers, which make the user a Blacksmith when used.
// The weapons on the rack are covered by equipment_view_test.go.

func TestSheetJob(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")
	testGame.tick(1)

	if player.lastSheet == nil || player.lastSheet.Job != "" {
		test.Fatalf("Expected Hero to have no job, got sheet %+v.\n%s", player.lastSheet, player.transcript())
	}

	player.do("take apprenticeship papers from weapon rack")
	player.expectSaw("You took")
	player.do("use apprenticeship papers")
	player.tickUntil(func() bool {
		return player.lastSheet.Job == "Blacksmith"
	}, 5)
	if player.lastSheet.Job != "Blacksmith" {
		test.Fatalf("Expected Hero's job to be Blacksmith, got sheet %+v.\n%s", player.lastSheet, player.transcript())
	}
}
