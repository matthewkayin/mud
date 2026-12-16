package scenarios

import (
	"slices"
	"testing"

	"mud/game"
)

// The Weapon Rack in testdata/sheet holds an Iron Sword (damage 5, penetration 1), a Dagger (damage 3, penetration 2)
// and a Greatsword (two-handed, damage 9, penetration 3). A human warrior has 10 STR and 4 AGI.
// A human priest has 8 STR. Weapons deal damage * STR / 10. The off hand loses (1 - AGI / 29) * 50% of that,
// where 29 is a base 10 AGI at level 20.
//
// The Workbench in testdata/infusions holds an Iron Sword, Leather Armor (+10% Deflection Amount, +2 Resistance),
// Antivenom Oil, which gives a sword the temporary infusion Antivenom (immunity to Poison) for 5 uses, and a Sturdy
// Rune, which enchants light armor with Sturdy (+3 Resistance).

// Returns the latest equipment entry whose slot is slotName, failing the test if there is none
func getEquipmentSlot(test *testing.T, player *testClient, slotName string) game.SocketEquipmentSlot {
	test.Helper()

	if player.lastEquipment == nil {
		test.Fatalf("Expected equipment, got none.\n%s", player.transcript())
	}
	index := slices.IndexFunc(player.lastEquipment, func(slot game.SocketEquipmentSlot) bool {
		return slot.Slot == slotName
	})
	if index == -1 {
		test.Fatalf("Expected an equipment slot %s, got %+v.\n%s", slotName, player.lastEquipment, player.transcript())
	}

	return player.lastEquipment[index]
}

// Fails unless the latest equipment's slotName holds itemName and makes exactly the expected attack (nil for none)
func expectEquipmentWeapon(test *testing.T, player *testClient, slotName string, itemName string, expected *game.SocketEquipmentWeapon) {
	test.Helper()

	slot := getEquipmentSlot(test, player, slotName)
	if slot.Name != itemName {
		test.Fatalf("Expected %s to hold '%s', got '%s'.\n%s", slotName, itemName, slot.Name, player.transcript())
	}
	if (slot.Weapon == nil) != (expected == nil) || (expected != nil && *slot.Weapon != *expected) {
		test.Fatalf("Expected %s's weapon to be %+v, got %+v.\n%s", slotName, expected, slot.Weapon, player.transcript())
	}
}

func TestEquipmentWeapons(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the rack's loot spawns and the first equipment is sent
	testGame.tick(1)

	damageStatIndex := slices.IndexFunc(player.lastSheet.Stats, func(stat game.SocketSheetValue) bool {
		return stat.Name == "Damage"
	})
	if damageStatIndex == -1 || player.lastSheet.Stats[damageStatIndex].Value != 0 {
		test.Fatalf("Expected Hero's Damage stat to be 0 without gear, got sheet %+v.", player.lastSheet)
	}

	// Unarmed attacks deal STR / 2, and are shown on the first empty hand
	expectEquipmentWeapon(test, player, "Main Hand", "", &game.SocketEquipmentWeapon { Damage: 5, Penetration: 0, CriticalModifier: "1.0" })
	expectEquipmentWeapon(test, player, "Off Hand", "", nil)

	player.do("take all from weapon rack")
	player.expectSaw("You took")

	// 5 * 10 / 10
	player.do("equip iron sword in main hand")
	player.expectSaw("You equipped Iron Sword")
	testGame.tick(1)
	expectEquipmentWeapon(test, player, "Main Hand", "Iron Sword", &game.SocketEquipmentWeapon { Damage: 5, Penetration: 1, CriticalModifier: "1.0" })
	expectEquipmentWeapon(test, player, "Off Hand", "", nil)

	// 3 * 10 / 10 * (1 - (1 - 4 / 29) * 0.5) = 1.7
	player.do("equip dagger in off hand")
	player.expectSaw("You equipped Dagger")
	testGame.tick(1)
	expectEquipmentWeapon(test, player, "Main Hand", "Iron Sword", &game.SocketEquipmentWeapon { Damage: 5, Penetration: 1, CriticalModifier: "1.0" })
	expectEquipmentWeapon(test, player, "Off Hand", "Dagger", &game.SocketEquipmentWeapon { Damage: 1, Penetration: 2, CriticalModifier: "1.0" })

	// A two-handed weapon is the only weapon, and the off hand entry is left blank
	player.do("remove from main hand")
	player.do("remove from off hand")
	player.do("equip greatsword")
	player.expectSaw("You equipped Greatsword")
	testGame.tick(1)
	expectEquipmentWeapon(test, player, "Both Hands", "Greatsword", &game.SocketEquipmentWeapon { Damage: 9, Penetration: 3, CriticalModifier: "1.0" })
	expectEquipmentWeapon(test, player, "", "", nil)
}

func TestEquipmentWeaponsScaleWithStrength(test *testing.T) {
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
	expectEquipmentWeapon(test, player, "Main Hand", "Dagger", &game.SocketEquipmentWeapon { Damage: 2, Penetration: 2, CriticalModifier: "1.0" })
}

func TestEquipmentStats(test *testing.T) {
	testGame := newTestGame(test, "testdata/infusions", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")
	testGame.tick(1)

	player.do("take leather armor from workbench")
	player.expectSaw("You took")
	player.do("equip leather armor")
	player.expectSaw("You equipped Leather Armor")
	testGame.tick(1)

	outfit := getEquipmentSlot(test, player, "Outfit")
	expectedStats := []string { "+10% Deflection Amount", "+2 Resistance" }
	if outfit.Name != "Leather Armor" || !slices.Equal(outfit.Stats, expectedStats) || len(outfit.Infusions) != 0 || outfit.Weapon != nil {
		test.Fatalf("Expected Leather Armor with stats %v and no infusions or weapon, got %+v.\n%s", expectedStats, outfit, player.transcript())
	}
}

func TestInfusionNamesFollowItemName(test *testing.T) {
	testGame := newTestGame(test, "testdata/infusions", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")
	testGame.tick(1)

	player.do("take iron sword from workbench")
	player.do("take antivenom oil from workbench")
	player.expectSaw("You took")

	// The message names the item as it was before the infusion
	player.do("use antivenom oil on iron sword")
	player.tickUntilSaw("Your Iron Sword was infused with Antivenom.", 3)

	player.do("equip iron sword in main hand")
	player.expectSaw("You equipped Iron Sword (Antivenom).")
}

func TestEquipmentShowsInfusionsAndEnchantments(test *testing.T) {
	testGame := newTestGame(test, "testdata/infusions", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")
	testGame.tick(1)

	player.do("take all from workbench")
	player.expectSaw("You took")
	player.do("use antivenom oil on iron sword")
	player.tickUntilSaw("Your Iron Sword was infused with Antivenom.", 3)
	player.do("use sturdy rune on leather armor")
	player.tickUntilSaw("Your Leather Armor was enchanted with Sturdy.", 3)

	player.do("equip iron sword in main hand")
	player.expectSaw("You equipped Iron Sword (Antivenom).")
	player.do("equip leather armor")
	player.expectSaw("You equipped Leather Armor (Sturdy).")
	// Equipment views update on the next heartbeat
	testGame.tick(1)

	mainHand := getEquipmentSlot(test, player, "Main Hand")
	expectedSwordInfusions := []game.SocketEquipmentInfusion {
		{ Slot: "Infusion", Name: "Antivenom", UsesRemaining: 5, Effects: []string { "Grants immunity to Poison" } },
	}
	if !isEquipmentInfusionListEqual(mainHand.Infusions, expectedSwordInfusions) {
		test.Fatalf("Expected main hand infusions %+v, got %+v.\n%s", expectedSwordInfusions, mainHand.Infusions, player.transcript())
	}

	// The enchantment's stats are listed under it, not added to the armor's own stats
	outfit := getEquipmentSlot(test, player, "Outfit")
	expectedArmorInfusions := []game.SocketEquipmentInfusion {
		{ Slot: "Enchantment", Name: "Sturdy", UsesRemaining: 0, Effects: []string { "+3 Resistance" } },
	}
	if !isEquipmentInfusionListEqual(outfit.Infusions, expectedArmorInfusions) {
		test.Fatalf("Expected outfit infusions %+v, got %+v.\n%s", expectedArmorInfusions, outfit.Infusions, player.transcript())
	}
	if !slices.Equal(outfit.Stats, []string { "+10% Deflection Amount", "+2 Resistance" }) {
		test.Fatalf("Expected the outfit's own stats only, got %v.\n%s", outfit.Stats, player.transcript())
	}
}

func isEquipmentInfusionListEqual(infusions []game.SocketEquipmentInfusion, other []game.SocketEquipmentInfusion) bool {
	return slices.EqualFunc(infusions, other, func(infusion game.SocketEquipmentInfusion, otherInfusion game.SocketEquipmentInfusion) bool {
		return infusion.Slot == otherInfusion.Slot &&
			infusion.Name == otherInfusion.Name &&
			infusion.UsesRemaining == otherInfusion.UsesRemaining &&
			slices.Equal(infusion.Effects, otherInfusion.Effects)
	})
}
