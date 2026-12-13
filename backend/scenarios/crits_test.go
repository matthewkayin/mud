package scenarios

import (
	"mud/world"
	"testing"
)

// The Arena in testdata/crits holds a Keen Sword (damage 5, critical_multiplier 100) and spawns a neutral Training
// Dummy (1000 HP, no resistance). A human warrior has 10 STR, so the sword deals 5 and a crit adds 100% more.

func TestCriticalMultiplierAddsCritDamage(test *testing.T) {
	game := newTestGame(test, "testdata/crits", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the dummy spawns and the room loot is filled
	game.tick(1)

	player.do("take keen sword")
	player.expectSaw("You took")
	player.do("equip keen sword in main hand")
	player.expectSaw("You equipped Keen Sword")

	// The dummy is neutral, so Hero's attack is the only one this update
	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, true)
	game.tick(1)
	player.expectSaw("Critical hit! Hero struck Training Dummy for 10 damage.")
}
