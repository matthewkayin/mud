package scenarios

import (
	"testing"
)

// The Pantry in testdata/conditions holds two Moldy Apples, which poison whoever eats one for 10 updates, and an
// Antidote, which removes Poison. Poison deals 1 damage every 3 updates. It also holds a Concotion, which gives
// whoever uses it Blessing of Might (a boon), Debuff and Poison (both ailments) for 10 updates, and a Spellbook of
// Purify and a focus, so that a priest can learn and cast Purify, which removes every ailment.

func TestConditionsAntidoteCuresPoison(test *testing.T) {
	game := newTestGame(test, "testdata/conditions", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the room's loot spawns
	game.tick(1)
	player.do("take all")
	player.expectSaw("You took")

	// Using an item resolves on the next update
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Hero has been poisoned!")

	// Poison deals damage over time
	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)
	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)

	player.do("use antidote")
	game.tick(1)
	player.expectSaw("Hero used Antidote!")
	player.expectSaw("Hero is no longer poisoned.")

	// Longer than the rest of the poison's duration, so any damage that continued would show up
	game.tick(10)
	player.expectNotSaw("damage from Poison")
}

func TestConditionsSecondMoldyAppleExtendsPoison(test *testing.T) {
	game := newTestGame(test, "testdata/conditions", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the room's loot spawns
	game.tick(1)
	player.do("take all")
	player.expectSaw("You took")

	// Using an item resolves on the next update
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Hero has been poisoned!")

	player.tickUntilSaw("Hero took 1 damage from Poison.", 3)

	// The poison has 8 updates left. The second apple's update ticks it once more, then resets it to the apple's full 10
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero used Moldy Apple!")
	player.expectSaw("Even more poison seeps into Hero's veins!")
	player.expectNotSaw("Hero has been poisoned!")

	// Without the extension, the poison would end within these updates (7 were left). It keeps dealing damage instead
	game.tick(9)
	player.expectSaw("Hero took 1 damage from Poison.")
	player.expectNotSaw("Hero is no longer poisoned.")

	// It ends exactly 10 updates after the second apple
	game.tick(1)
	player.expectSaw("Hero is no longer poisoned.")
}

func TestConditionsPurifyRemovesAilmentsOnly(test *testing.T) {
	game := newTestGame(test, "testdata/conditions", 1)
	player := game.connect("player")
	// Priests have the Prayer skill, which Purify requires
	player.createCharacter("Hero", "human", "priest")
	player.login("Hero")

	// Wait for the first update so that the room's loot spawns
	game.tick(1)
	player.do("take concotion")
	player.expectSaw("You took")
	player.do("take purify")
	player.expectSaw("You took")
	player.do("take focus")
	player.expectSaw("You took")
	player.do("equip focus in main hand")

	// Using an item resolves on the next update
	player.do("use concotion")
	game.tick(1)
	player.expectSawAll(
		"Hero used Concotion!",
		"Hero received a Blessing of Might!",
		"Hero received a Debuff!",
		"Hero has been poisoned!",
	)

	player.do("use purify")
	player.do("prepare purify")
	player.expectSaw("You prepared Purify")

	// Purify removes the ailments but leaves the boon
	player.do("cast purify on hero")
	game.tick(1)
	player.expectSawAll("Hero cast Purify", "Hero is no longer poisoned.", "Hero's Debuff expired.")
	player.expectNotSaw("Hero's Blessing of Might expired.")

	// The blessing runs out on its own 10 updates after the Concotion was used
	game.tick(10)
	player.expectSaw("Hero's Blessing of Might expired.")
}
