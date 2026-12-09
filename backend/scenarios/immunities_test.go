package scenarios

import (
	"testing"
)

// The Crypt in testdata/immunities spawns a neutral Rat and a neutral Skeleton (1000 HP and 1 damage each). The
// Skeleton is immune to Debuff and Poison, and the Rat has no immunities. The Crypt's loot is two Moldy Apples (poison
// whoever eats one for 10 updates), a Concoction (gives whoever drinks it Debuff and Poison for 10 updates), a Plague
// Mask (an accessory that makes its wearer immune to Poison) and two Scrolls of Venom (cast Venom, which gives its
// target Poison and Debuff for 10 updates) and a Ward Charm (gives whoever uses it Warded for 5 updates). Poison deals 1
// damage every 3 updates, and Warded makes its mob immune to Poison.

func newImmunitiesGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/immunities", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the room's loot spawns
	game.tick(1)
	player.do("take all")
	player.expectSaw("You took")

	return game, player
}

func TestImmunitiesEquipmentBlocksCondition(test *testing.T) {
	game, player := newImmunitiesGame(test)

	player.do("equip mask")
	player.expectSaw("Plague Mask")

	// Using an item resolves on the next update
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectNotSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{})

	// Longer than the poison would have lasted, so any damage from it would show up
	game.tick(10)
	player.expectNotSaw("damage from Poison")
}

func TestImmunitiesEndWhenEquipmentIsRemoved(test *testing.T) {
	game, player := newImmunitiesGame(test)

	player.do("equip mask")
	player.expectSaw("Plague Mask")
	player.do("remove mask")
	player.expectSaw("Plague Mask")

	// The mask only protects its wearer, so carrying it doesn't help
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{"Poison"})

	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)
}

func TestImmunitiesOnlyBlockListedConditions(test *testing.T) {
	game, player := newImmunitiesGame(test)

	player.do("equip mask")
	player.expectSaw("Plague Mask")

	// The mask blocks the Concoction's Poison but not its Debuff
	player.do("use concoction")
	game.tick(1)
	player.expectSaw("Hero used Concoction!")
	player.expectSaw("Hero received a Debuff!")
	player.expectNotSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{"Debuff"})
}

func TestImmunitiesNpcBlocksConditions(test *testing.T) {
	game, player := newImmunitiesGame(test)

	// The Rat has no immunities
	player.do("use scroll on rat")
	player.tickUntilSaw("Hero used Scroll of Venom!", 1)
	player.expectSawAll("Rat has been poisoned!", "Rat received a Debuff!")

	// The Skeleton is immune to both of Venom's conditions
	player.do("use scroll on skeleton")
	player.tickUntilSaw("Hero used Scroll of Venom!", 1)
	player.expectNotSawAll("Skeleton has been poisoned!", "Skeleton received a Debuff!")

	// Longer than the poison lasts. The Rat takes damage from it and the Skeleton never does
	game.tick(10)
	player.expectSaw("Rat took 1 damage from Poison.")
	player.expectNotSaw("Skeleton took 1 damage from Poison.")
}

func TestImmunitiesConditionBlocksCondition(test *testing.T) {
	game, player := newImmunitiesGame(test)

	player.do("use ward charm")
	game.tick(1)
	player.expectSaw("Hero used Ward Charm!")
	player.expectSaw("Hero is warded against poison!")
	expectStatusConditions(test, player, []string{"Warded"})

	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectNotSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{"Warded"})
}

func TestImmunitiesEndWhenConditionExpires(test *testing.T) {
	game, player := newImmunitiesGame(test)

	player.do("use ward charm")
	game.tick(1)
	player.expectSaw("Hero is warded against poison!")

	player.tickUntilSaw("Hero's ward fades.", 10)
	expectStatusConditions(test, player, []string{})

	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Hero has been poisoned!")
	expectStatusConditions(test, player, []string{"Poison"})
}

func TestImmunitiesFromConditionDontRemoveExistingCondition(test *testing.T) {
	game, player := newImmunitiesGame(test)

	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero has been poisoned!")

	// Becoming immune to Poison doesn't cure it
	player.do("use ward charm")
	game.tick(1)
	player.expectSaw("Hero is warded against poison!")
	player.expectNotSaw("Hero is no longer poisoned.")
	expectStatusConditions(test, player, []string{"Poison", "Warded"})

	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)
}
