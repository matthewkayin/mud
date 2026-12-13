package scenarios

import (
	"slices"
	"testing"

	"mud/game"
)

// The Weapon Rack in testdata/sheet holds an Iron Sword (damage 5, penetration 1), a Dagger (damage 3, penetration 2)
// and a Greatsword (two-handed, damage 9, penetration 3). A human warrior has 10 STR (a Damage stat of 5) and 4 AGI.
// A human priest has 8 STR. Weapons deal damage * STR / 10. The off hand loses (1 - AGI / 29) * 50% of that,
// where 29 is a base 10 AGI at level 20.
// It also holds Apprenticeship Papers, which make the user a Blacksmith when used.

// Fails unless the latest character sheet's weapons are exactly expected
func expectSheetWeapons(test *testing.T, player *testClient, expected []game.SocketSheetWeapon) {
	test.Helper()

	if player.lastSheet == nil {
		test.Fatalf("Expected a character sheet, got none.\n%s", player.transcript())
	}
	if !slices.Equal(player.lastSheet.Weapons, expected) {
		test.Fatalf("Expected sheet weapons %+v, got %+v.\n%s", expected, player.lastSheet.Weapons, player.transcript())
	}
}

func TestSheetWeapons(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the rack's loot spawns and the first sheet is sent
	testGame.tick(1)

	damageStatIndex := slices.IndexFunc(player.lastSheet.Stats, func(stat game.SocketSheetValue) bool {
		return stat.Name == "Damage"
	})
	if damageStatIndex == -1 || player.lastSheet.Stats[damageStatIndex].Value != 5 {
		test.Fatalf("Expected Hero's Damage stat to be 5, got sheet %+v.", player.lastSheet)
	}

	// Unarmed attacks deal the Damage stat
	expectSheetWeapons(test, player, []game.SocketSheetWeapon {
		{ Slot: "Unarmed", Damage: 5, Penetration: 0, CriticalModifier: "1.0", AttacksPerRound: 1 },
	})

	player.do("take all from weapon rack")
	player.expectSaw("You took")

	// 5 * 10 / 10
	player.do("equip iron sword in main hand")
	player.expectSaw("You equipped Iron Sword")
	testGame.tick(1)
	expectSheetWeapons(test, player, []game.SocketSheetWeapon {
		{ Slot: "Main Hand", Name: "Iron Sword", Damage: 5, Penetration: 1, CriticalModifier: "1.0", AttacksPerRound: 1 },
	})

	// 3 * 10 / 10 * (1 - (1 - 4 / 29) * 0.5) = 1.7
	player.do("equip dagger in off hand")
	player.expectSaw("You equipped Dagger")
	testGame.tick(1)
	expectSheetWeapons(test, player, []game.SocketSheetWeapon {
		{ Slot: "Main Hand", Name: "Iron Sword", Damage: 5, Penetration: 1, CriticalModifier: "1.0", AttacksPerRound: 1 },
		{ Slot: "Off Hand", Name: "Dagger", Damage: 1, Penetration: 2, CriticalModifier: "1.0", AttacksPerRound: 1 },
	})

	// A two-handed weapon is the only weapon
	player.do("remove from main hand")
	player.do("remove from off hand")
	player.do("equip greatsword")
	player.expectSaw("You equipped Greatsword")
	testGame.tick(1)
	expectSheetWeapons(test, player, []game.SocketSheetWeapon {
		{ Slot: "Both Hands", Name: "Greatsword", Damage: 9, Penetration: 3, CriticalModifier: "1.0", AttacksPerRound: 1 },
	})
}

func TestSheetWeaponsScaleWithStrength(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
	player := testGame.connect("player")
	player.createCharacter("Healer", "human", "priest")
	player.login("Healer")
	testGame.tick(1)

	player.do("take all from weapon rack")
	player.expectSaw("You took")

	// 3 * 8 / 10 = 2.4
	player.do("equip dagger in main hand")
	player.expectSaw("You equipped Dagger")
	testGame.tick(1)
	expectSheetWeapons(test, player, []game.SocketSheetWeapon {
		{ Slot: "Main Hand", Name: "Dagger", Damage: 2, Penetration: 2, CriticalModifier: "1.0", AttacksPerRound: 1 },
	})
}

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
