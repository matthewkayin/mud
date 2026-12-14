package scenarios

import (
	"mud/game"
	"mud/world"
	"testing"
)

// The Arena in testdata/crits holds a Keen Sword (damage 5, critical_multiplier 200) and spawns a neutral Training
// Dummy (1000 HP, no resistance). A human warrior has 10 STR, so the sword deals 5 and a crit deals 200% of that.

func TestCriticalMultiplierAddsCritDamage(test *testing.T) {
	testGame := newTestGame(test, "testdata/crits", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the dummy spawns and the room loot is filled
	testGame.tick(1)

	player.do("take keen sword")
	player.expectSaw("You took")
	player.do("look at keen sword")
	player.expectSaw("Damage: 5 | Penetration: 1 | Critical Modifier: 2.0")

	player.do("equip keen sword in main hand")
	player.expectSaw("You equipped Keen Sword")
	testGame.tick(1)
	expectSheetWeapons(test, player, []game.SocketSheetWeapon {
		{ Slot: "Main Hand", Name: "Keen Sword", Damage: 5, Penetration: 1, CriticalModifier: "2.0", AttacksPerRound: 1 },
	})

	// The dummy is neutral, so Hero's attack is the only one this update
	player.do("attack dummy")
	testGame.pushCheckResult(world.CHECK_TO_HIT, true)
	testGame.pushCheckResult(world.CHECK_CRIT, true)
	testGame.tick(1)
	player.expectSaw("Critical hit! Hero struck Training Dummy for 10 damage.")
}
