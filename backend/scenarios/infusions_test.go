package scenarios

import (
	"slices"
	"testing"

	"mud/game"
	"mud/world"
)

// The Workshop in testdata/infusions spawns a neutral Dummy (1000 HP), and its Workbench holds an Iron Sword, Leather
// Armor (+2 Resistance), two Moldy Apples (poison whoever eats one), Antivenom Oil (gives a sword the temporary
// infusion Antivenom, immunity to Poison, for 5 uses), two Venom Oils (give a sword the temporary infusion Venom for 2
// uses, and refuse anything but a sword with world.item_accepts_infusion) and a Sturdy Rune (enchants light armor with
// Sturdy, +3 Resistance). Venom has a 50% chance to poison whatever the weapon hits, for 10 updates.
//
// A human warrior's initiative is higher than the Dummy's, so the warrior attacks first each round, and its checks are
// the first of their type in the update.

func newInfusionsGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/infusions", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the workbench's loot and the dummy spawn
	game.tick(1)
	player.do("take all from workbench")
	player.expectSaw("You took")

	return game, player
}

// Infuses the Iron Sword with Venom and equips it in the main hand
func equipVenomSword(player *testClient) {
	player.testgame.t.Helper()

	player.do("use venom oil on iron sword")
	player.tickUntilSaw("Your Iron Sword was infused with Venom.", 3)
	player.do("equip iron sword in main hand")
	player.expectSaw("You equipped Iron Sword (Venom).")
}

// Returns the value of the stat named statName on the latest character sheet
func getSheetStat(test *testing.T, player *testClient, statName string) int32 {
	test.Helper()

	if player.lastSheet == nil {
		test.Fatalf("Expected a character sheet, got none.\n%s", player.transcript())
	}
	index := slices.IndexFunc(player.lastSheet.Stats, func(stat game.SocketSheetValue) bool {
		return stat.Name == statName
	})
	if index == -1 {
		test.Fatalf("Expected the sheet to have stat %s, got %+v.\n%s", statName, player.lastSheet.Stats, player.transcript())
	}

	return player.lastSheet.Stats[index].Value
}

func TestInfusionAppliesConditionOnHit(test *testing.T) {
	game, player := newInfusionsGame(test)
	equipVenomSword(player)

	player.do("attack dummy")
	// Force a hit, as a crit so that no lucky reroll follows the crit check, and force Venom to poison
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.pushCheckResult(world.CHECK_APPLY_CONDITION, true)
	game.tick(1)
	player.expectSawHit("Hero", "Dummy")
	player.expectSaw("Dummy has been poisoned!")

	player.tickUntilSaw("Dummy took 1 damage from Poison.", 3)
}

func TestInfusionConditionCanFailToApply(test *testing.T) {
	game, player := newInfusionsGame(test)
	equipVenomSword(player)

	player.do("attack dummy")
	// Force a hit, as a crit so that no lucky reroll follows the crit check, and force Venom (and the lucky reroll that
	// follows its failure) not to poison
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.pushCheckResult(world.CHECK_APPLY_CONDITION, false)
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.tick(1)
	player.expectSawHit("Hero", "Dummy")
	player.expectNotSaw("Dummy has been poisoned!")
}

func TestInfusionDoesNotApplyOnMiss(test *testing.T) {
	game, player := newInfusionsGame(test)
	equipVenomSword(player)

	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.pushCheckResult(world.CHECK_LUCKY, false)
	game.tick(1)
	player.expectSaw("Dummy dodged Hero's attack!")
	game.expectNotChecked(world.CHECK_APPLY_CONDITION)
}

func TestInfusionWearsOffAfterItsUses(test *testing.T) {
	game, player := newInfusionsGame(test)
	equipVenomSword(player)

	player.do("attack dummy")
	// Force a hit, as a crit so that no lucky reroll follows the crit check, and force Venom to poison
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.pushCheckResult(world.CHECK_APPLY_CONDITION, true)
	game.tick(1)
	player.expectSaw("Dummy has been poisoned!")
	player.expectNotSaw("wore off")
	player.do("look at iron sword")
	player.expectSaw("Infusion: Venom (1 uses remaining)")

	// The second hit uses the last use. Its effect still applies, and then the infusion wears off
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.pushCheckResult(world.CHECK_APPLY_CONDITION, true)
	game.tick(1)
	player.expectSawHit("Hero", "Dummy")
	player.expectSaw("Even more poison seeps into Dummy's veins!")
	player.expectSaw("The infusion on your Iron Sword wore off.")
	player.do("look at iron sword")
	player.expectNotSaw("Infusion:")

	// Later hits don't roll to apply the condition
	player.tickUntilSawHit("Hero", "Dummy", 10)
	game.expectNotChecked(world.CHECK_APPLY_CONDITION)
}

func TestInfusionCanBeRenewed(test *testing.T) {
	game, player := newInfusionsGame(test)
	equipVenomSword(player)

	player.do("attack dummy")
	// Force a hit, as a crit so that no lucky reroll follows the crit check, and force Venom to poison
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.pushCheckResult(world.CHECK_APPLY_CONDITION, true)
	game.tick(1)
	player.expectSaw("Dummy has been poisoned!")
	player.do("stop")

	// Using the second oil on the equipped sword resets its uses
	player.do("use venom oil on iron sword")
	player.tickUntilSaw("Your Iron Sword (Venom) was infused with Venom.", 3)
	game.tick(1)
	mainHand := getEquipmentSlot(test, player, "Main Hand")
	if len(mainHand.Infusions) != 1 || mainHand.Infusions[0].Name != "Venom" || mainHand.Infusions[0].UsesRemaining != 2 {
		test.Fatalf("Expected Venom with 2 uses remaining, got %+v.\n%s", mainHand.Infusions, player.transcript())
	}
}

func TestInfusionRefusesIncompatibleItem(test *testing.T) {
	game, player := newInfusionsGame(test)

	player.do("use venom oil on leather armor")
	player.expectSaw("Venom Oil can only be used on a sword.")

	game.tick(1)
	player.expectNotSaw("was infused")
	// Both oils are kept, since the refused use never happened
	player.expectInventoryView("Venom Oil", 2)
}

func TestInfusionGrantsImmunityWhileEquipped(test *testing.T) {
	game, player := newInfusionsGame(test)

	player.do("use antivenom oil on iron sword")
	player.tickUntilSaw("Your Iron Sword was infused with Antivenom.", 3)

	// The infusion only protects while the sword is equipped
	player.do("equip iron sword in main hand")
	player.expectSaw("You equipped Iron Sword (Antivenom).")
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectNotSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{})

	player.do("remove from main hand")
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{"Poison"})
}

func TestEnchantmentAddsStatsWhileEquipped(test *testing.T) {
	game, player := newInfusionsGame(test)

	baseResistance := getSheetStat(test, player, "Resistance")

	player.do("use sturdy rune on leather armor")
	player.tickUntilSaw("Your Leather Armor was enchanted with Sturdy.", 3)

	// Leather Armor gives 2 Resistance and Sturdy 3 more
	player.do("equip leather armor")
	player.expectSaw("You equipped Leather Armor (Sturdy).")
	game.tick(1)
	resistance := getSheetStat(test, player, "Resistance")
	if resistance != baseResistance + 5 {
		test.Fatalf("Expected Resistance %d with enchanted Leather Armor, got %d.\n%s", baseResistance + 5, resistance, player.transcript())
	}

	player.do("remove leather armor")
	game.tick(1)
	resistance = getSheetStat(test, player, "Resistance")
	if resistance != baseResistance {
		test.Fatalf("Expected Resistance %d without armor, got %d.\n%s", baseResistance, resistance, player.transcript())
	}
}

func TestEnchantingEquippedItemUpdatesStats(test *testing.T) {
	game, player := newInfusionsGame(test)

	baseResistance := getSheetStat(test, player, "Resistance")

	player.do("equip leather armor")
	player.expectSaw("You equipped Leather Armor.")
	player.do("use sturdy rune on leather armor")
	player.tickUntilSaw("Your Leather Armor was enchanted with Sturdy.", 3)

	game.tick(1)
	resistance := getSheetStat(test, player, "Resistance")
	if resistance != baseResistance + 5 {
		test.Fatalf("Expected Resistance %d after enchanting the worn Leather Armor, got %d.\n%s", baseResistance + 5, resistance, player.transcript())
	}
}

func TestInfusionsKeptAfterLoggingOut(test *testing.T) {
	testGame, player := newInfusionsGame(test)
	equipVenomSword(player)
	player.do("use sturdy rune on leather armor")
	player.tickUntilSaw("Your Leather Armor was enchanted with Sturdy.", 3)
	player.do("equip leather armor")
	player.expectSaw("You equipped Leather Armor (Sturdy).")

	// Use up one of Venom's two uses
	player.do("attack dummy")
	// Force a hit, as a crit so that no lucky reroll follows the crit check, and force Venom to poison
	testGame.pushCheckResult(world.CHECK_TO_HIT, true)
	testGame.pushCheckResult(world.CHECK_CRIT, true)
	testGame.pushCheckResult(world.CHECK_APPLY_CONDITION, true)
	testGame.tick(1)
	player.expectSaw("Dummy has been poisoned!")
	player.do("stop")

	// Log out and back in
	player.disconnect()
	player = testGame.connect("player")
	player.login("Hero")
	testGame.tick(1)

	mainHand := getEquipmentSlot(test, player, "Main Hand")
	expectedSwordInfusions := []game.SocketEquipmentInfusion {
		{ Slot: "Infusion", Name: "Venom", UsesRemaining: 1, Effects: []string { "50% chance Poison on hit" } },
	}
	if mainHand.Name != "Iron Sword (Venom)" || !isEquipmentInfusionListEqual(mainHand.Infusions, expectedSwordInfusions) {
		test.Fatalf("Expected Iron Sword with infusions %+v, got %+v.\n%s", expectedSwordInfusions, mainHand, player.transcript())
	}

	outfit := getEquipmentSlot(test, player, "Outfit")
	expectedArmorInfusions := []game.SocketEquipmentInfusion {
		{ Slot: "Enchantment", Name: "Sturdy", UsesRemaining: 0, Effects: []string { "+3 Resistance" } },
	}
	if outfit.Name != "Leather Armor (Sturdy)" || !isEquipmentInfusionListEqual(outfit.Infusions, expectedArmorInfusions) {
		test.Fatalf("Expected Leather Armor with infusions %+v, got %+v.\n%s", expectedArmorInfusions, outfit, player.transcript())
	}
}
