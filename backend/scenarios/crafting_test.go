package scenarios

import (
	"slices"
	"testing"
)

// In testdata/crafting, the Workshop (the start room) is a safe zone whose loot is 5 Herbs, 2 Water Flasks, 4 Iron
// Ingots, an Alchemy Manual, a Torn Page and an Advanced Tome, all size 1. The Yard (north) is not a safe zone. Using
// the Alchemy Manual teaches the Healing Salve, Iron Sword and Anvil recipes, the Torn Page teaches Healing Salve, and
// the Advanced Tome teaches Greater Salve. Every recipe requires the Alchemy skill, which the fixture's Alchemist class
// has and the base Warrior class doesn't.
//
// Recipes:
// - Healing Salve: 2 Herb and 1 Water Flask make 2 Healing Salve (stacks)
// - Iron Sword: 2 Iron Ingot make 1 Iron Sword (doesn't stack, max durability 100)
// - Anvil: 1 Iron Ingot makes 1 Anvil (size 60, so a player's inventory of 100 only fits one)
// - Greater Salve: requires level 2. 4 Herb make 1 Healing Salve

func TestLearnRecipesFromItem(test *testing.T) {
	game, player := newCraftingGame(test, "alchemist")

	if player.lastRecipes == nil || len(*player.lastRecipes) != 0 {
		test.Fatalf("Expected Hero to know no recipes, got %v.\n%s", player.lastRecipes, player.transcript())
	}

	player.do("use manual")
	game.tick(1)
	player.expectSaw("You learned Healing Salve!")
	player.expectSaw("You learned Iron Sword!")
	player.expectSaw("You learned Anvil!")

	// The recipes view gets the new recipes in the next heartbeat
	expectedRecipes := []string{ "Healing Salve", "Iron Sword", "Anvil" }
	player.tickUntil(func() bool {
		return slices.Equal(*player.lastRecipes, expectedRecipes)
	}, 5)
	if !slices.Equal(*player.lastRecipes, expectedRecipes) {
		test.Fatalf("Expected Hero's recipes to be %v, got %v.\n%s", expectedRecipes, *player.lastRecipes, player.transcript())
	}
}

func TestLearnRecipeRequiresSkill(test *testing.T) {
	game, player := newCraftingGame(test, "warrior")

	player.do("use manual")
	game.tick(1)
	player.expectSaw("You need the Alchemy skill to learn Healing Salve.")
	player.expectNotSaw("You learned")

	player.do("recipe info salve")
	player.expectSaw("You have no recipe named 'salve'.")
}

func TestLearnRecipeRequiresLevel(test *testing.T) {
	game, player := newCraftingGame(test, "alchemist")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You must be level 2 to learn Greater Salve.")
	player.expectNotSaw("You learned")
}

func TestLearnRecipeAlreadyKnown(test *testing.T) {
	game, player := newCraftingGame(test, "alchemist")
	player.learnManualRecipes()

	player.do("use page")
	game.tick(1)
	player.expectSaw("You already know Healing Salve.")
	player.expectNotSaw("You learned")
}

func TestLearnRecipeRequiresSafeZone(test *testing.T) {
	game, player := newCraftingGame(test, "alchemist")

	player.do("north")
	player.expectSaw("Yard")

	player.do("use manual")
	game.tick(1)
	player.expectSaw("You must be in a safe zone to learn recipes.")
	player.expectNotSaw("You learned")
}

func TestRecipeInfo(test *testing.T) {
	_, player := newCraftingGame(test, "alchemist")

	player.do("recipe info salve")
	player.expectSaw("You have no recipe named 'salve'.")

	player.learnManualRecipes()

	player.do("recipe info salve")
	player.expectSaw("Healing Salve (Alchemy)")
	player.expectSaw("Requires level 1.")
	player.expectSaw("You can make 2 | You have 0")
	player.expectSaw("Ingredients: 2 Herb and 1 Water Flask")
	player.expectSaw("Outputs: 2 Healing Salve")
}

func TestCraftStackingOutput(test *testing.T) {
	_, player := newCraftingGame(test, "alchemist")
	player.learnManualRecipes()

	player.do("craft 2 salve")
	player.expectSaw("You crafted 2 Healing Salve.")
	player.expectSaw("You got 4 Healing Salve.")

	player.expectInventoryHas("4 Healing Salve")
	player.expectInventoryHas("Herb (")

	// The emptied Water Flask stack is gone from the inventory
	player.do("look at flask in inventory")
	player.expectSaw("There is no item called 'flask' in your inventory.")
}

func TestCraftNonStackingOutput(test *testing.T) {
	_, player := newCraftingGame(test, "alchemist")
	player.learnManualRecipes()

	player.do("craft 2 sword")
	player.expectSaw("You crafted 2 Iron Sword.")
	player.expectSaw("You got Iron Sword.")
	player.expectSaw("You got Iron Sword.")

	// Each sword is its own item, at full durability
	player.do("look at sword 1 in inventory")
	player.expectSawStartingWith("Iron Sword (")
	player.do("look at sword 2 in inventory")
	player.expectSawStartingWith("Iron Sword (")
	player.do("look at sword 3 in inventory")
	player.expectSaw("There is no 'sword 3' matching that number in your inventory.")

	player.do("look at ingot in inventory")
	player.expectSaw("There is no item called 'ingot' in your inventory.")
}

func TestCraftRefusals(test *testing.T) {
	_, player := newCraftingGame(test, "alchemist")

	player.do("craft salve")
	player.expectSaw("You have no recipe named 'salve'.")

	player.learnManualRecipes()

	player.do("craft dragon")
	player.expectSaw("You have no recipe named 'dragon'.")

	player.do("craft 3 salve")
	player.expectSaw("You don't have enough materials for 3 Healing Salve.")

	player.do("craft 0 salve")
	player.expectSaw("You must specify a positive amount of items to craft.")

	player.do("craft -1 salve")
	player.expectSaw("You must specify a positive amount of items to craft.")

	player.do("north")
	player.expectSaw("Yard")
	player.do("craft salve")
	player.expectSaw("You must be in a safe zone to craft items.")

	// Nothing was crafted
	player.expectInventoryHas("5 Herb")
	player.expectInventoryHas("2 Water Flask")
	player.do("look at healing salve in inventory")
	player.expectSaw("There is no item called 'healing salve' in your inventory.")
}

// The space check must cover every craft, not just one. Hero starts with 13 items of size 1, so one Anvil fits but
// two don't
func TestCraftChecksInventorySpaceForEveryCraft(test *testing.T) {
	_, player := newCraftingGame(test, "alchemist")
	player.learnManualRecipes()

	player.do("craft 2 anvil")
	player.expectSaw("You don't have enough space in your inventory for 2 Anvil.")
	player.expectInventoryHas("4 Iron Ingot")

	player.do("craft anvil")
	player.expectSaw("You crafted Anvil.")
	player.expectSaw("You got Anvil.")
	player.expectInventoryHas("3 Iron Ingot")

	player.do("craft anvil")
	player.expectSaw("You don't have enough space in your inventory for Anvil.")
	player.expectInventoryHas("3 Iron Ingot")
}

// HELPERS

// Logs Hero, a human of the given class, in to the Workshop and picks up its loot
func newCraftingGame(test *testing.T, class string) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/crafting", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", class)
	player.login("Hero")

	// Wait for the first update so that the room's loot is filled
	game.tick(1)

	player.do("take all")
	player.expectSawAll("5 Herb", "2 Water Flask", "4 Iron Ingot", "Alchemy Manual", "Torn Page", "Advanced Tome")

	return game, player
}

// Uses the Alchemy Manual, which teaches the Healing Salve, Iron Sword and Anvil recipes. The client must be an
// Alchemist in the Workshop
func (client *testClient) learnManualRecipes() {
	client.testgame.t.Helper()

	client.do("use manual")
	client.testgame.tick(1)
	client.expectSawAll("You learned Healing Salve!", "You learned Iron Sword!", "You learned Anvil!")
}
