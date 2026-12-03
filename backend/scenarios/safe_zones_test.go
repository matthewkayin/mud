package scenarios

import (
	"slices"
	"testing"

	"mud/game"
)

// In testdata/safe_zones, the Training Yard (the start room) is not a safe zone. It holds a neutral Training Dummy, a
// Spellbook of Bless, The Ruler of Focus and a Moldy Apple. The Chapel (east of the yard) is a safe zone without a
// shrine. The Shrine Room (west of the yard) has a shrine but is not a safe zone, so praying there can be checked
// without safe zone healing. Bless is a Prayer spell that costs 4 MP and gives its target a Blessing of Might (a boon)
// for 100 updates. The Moldy Apple poisons whoever eats it, and Poison deals 1 damage every 3 updates.

func TestSafeZoneRegeneratesHealth(test *testing.T) {
	game, player := newSafeZonesGame(test)

	player.do("attack dummy")
	player.tickUntilSaw("Priest has slain Training Dummy", 40)
	status := expectStatus(test, player)
	if status.Health >= status.MaxHealth {
		test.Fatalf("Expected the dummy to have damaged Priest, but Priest has %d/%d HP.\n%s", status.Health, status.MaxHealth, player.transcript())
	}

	// The yard is not a safe zone, so Priest doesn't regain HP while staying here
	damagedHealth := status.Health
	game.tick(5)
	status = expectStatus(test, player)
	if status.Health != damagedHealth {
		test.Fatalf("Expected Priest to stay at %d HP outside a safe zone, got %d.\n%s", damagedHealth, status.Health, player.transcript())
	}

	// The chapel is a safe zone, so Priest regains 1 HP every update
	player.do("east")
	player.expectSaw("This is a Safe Zone")
	game.tick(5)
	status = expectStatus(test, player)
	expectedHealth := min(damagedHealth + 5, status.MaxHealth)
	if status.Health != expectedHealth {
		test.Fatalf("Expected Priest to have %d HP after 5 updates in a safe zone, got %d.\n%s", expectedHealth, status.Health, player.transcript())
	}
}

func TestSafeZoneRequiredForLearningPreparingAndForgettingSpells(test *testing.T) {
	_, player := newSafeZonesGame(test)

	player.do("take bless")
	player.expectSaw("You took")

	player.do("use bless")
	player.expectSaw("You must be in a safe zone to learn spells.")
	player.do("east")
	player.do("use bless")
	player.expectSaw("You learned Bless!")

	player.do("west")
	player.do("prepare bless")
	player.expectSaw("You must be in a safe zone to prepare spells.")
	player.do("east")
	player.do("prepare bless")
	player.expectSaw("You prepared Bless.")

	player.do("west")
	player.do("forget bless")
	player.expectSaw("You must be in a safe zone to forget spells.")
	player.do("east")
	player.do("forget bless")
	player.expectSaw("You forgot Bless.")
}

func TestPrayAtShrineRestoresManaAndCuresConditions(test *testing.T) {
	game, player := newSafeZonesGame(test)

	player.do("take all")
	player.expectSaw("You took")
	player.do("equip focus in main hand")
	player.expectSaw("You equipped The Ruler of Focus")

	// Learn and prepare Bless in the chapel, then go back to the yard, where Priest doesn't regain HP
	player.do("east")
	player.do("use bless")
	player.expectSaw("You learned Bless!")
	player.do("prepare bless")
	player.expectSaw("You prepared Bless.")
	player.do("west")

	player.do("cast bless on priest")
	game.tick(1)
	player.expectSawAll("Priest cast Bless", "Priest received a Blessing of Might!")
	status := expectStatus(test, player)
	if status.Mana != status.MaxMana - 4 {
		test.Fatalf("Expected Priest to have %d MP after casting Bless, got %d.\n%s", status.MaxMana - 4, status.Mana, player.transcript())
	}
	expectStatusConditions(test, player, []string{ "Blessing of Might" })

	// Using an item resolves on the next update
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Priest has been poisoned!")
	expectStatusConditions(test, player, []string{ "Blessing of Might", "Poison" })

	healthBeforePoison := expectStatus(test, player).Health
	player.tickUntilSaw("Priest took 1 damage from Poison.", 3)
	status = expectStatus(test, player)
	if status.Health >= healthBeforePoison {
		test.Fatalf("Expected Poison to lower Priest's HP from %d, got %d.\n%s", healthBeforePoison, status.Health, player.transcript())
	}

	// Without a shrine, praying does nothing
	player.do("pray")
	player.expectSaw("There is no shrine here")
	game.tick(1)
	status = expectStatus(test, player)
	if status.Mana != status.MaxMana - 4 {
		test.Fatalf("Expected praying without a shrine to leave Priest at %d MP, got %d.\n%s", status.MaxMana - 4, status.Mana, player.transcript())
	}
	expectStatusConditions(test, player, []string{ "Blessing of Might", "Poison" })

	player.do("west")
	player.expectSaw("A stone shrine glows softly.")
	healthBeforePraying := expectStatus(test, player).Health

	// Praying at the shrine restores MP and removes every condition, boons included, but not HP
	player.do("pray")
	player.expectSawAll("You pray at the shrine", "Priest is no longer poisoned.", "Priest's Blessing of Might expired.")
	game.tick(1)
	status = expectStatus(test, player)
	if status.Mana != status.MaxMana {
		test.Fatalf("Expected praying at the shrine to restore Priest to %d MP, got %d.\n%s", status.MaxMana, status.Mana, player.transcript())
	}
	expectStatusConditions(test, player, []string{})
	if status.Health != healthBeforePraying || status.Health >= status.MaxHealth {
		test.Fatalf("Expected praying to leave Priest at %d/%d HP, got %d.\n%s", healthBeforePraying, status.MaxHealth, status.Health, player.transcript())
	}
}

// HELPERS

// Logs Priest, a human priest, in to the Training Yard
func newSafeZonesGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/safe_zones", 1)
	player := game.connect("player")
	player.createCharacter("Priest", "human", "priest")
	player.login("Priest")

	// Wait for the first update so that the dummy spawns and the room's loot is filled
	game.tick(1)

	return game, player
}

// Returns the latest status the server sent, failing if it hasn't sent one
func expectStatus(test *testing.T, player *testClient) *game.SocketPlayerStatus {
	test.Helper()

	if player.lastStatus == nil {
		test.Fatalf("Expected a status, got none.\n%s", player.transcript())
	}
	return player.lastStatus
}

// Fails unless the latest status's conditions are exactly expected, which must be sorted by name
func expectStatusConditions(test *testing.T, player *testClient, expected []string) {
	test.Helper()

	status := expectStatus(test, player)
	if !slices.Equal(status.Conditions, expected) {
		test.Fatalf("Expected conditions %v, got %v.\n%s", expected, status.Conditions, player.transcript())
	}
}
