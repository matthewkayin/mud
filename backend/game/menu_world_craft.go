package game

import (
	"fmt"
	"mud/world"
	"strconv"
	"strings"
)

var MENU_WORLD_TOPICS_CRAFTING = map[string]MenuHelpTopic {
	"crafting": {
		categories: []string { "items" },
		lines: []string {
			"=== Jobs ===",
			"Every character is able to pick up a crafting job in order to begin crafting. Each job gives you a small set of attribute bonuses as well as one or more skills.",
			"The skills you get from your job allow you to craft items. Some skills, such as the Blacksmith's Repair skill, grant you access to new commands. Other skills, such as the Alchemist's Alchemy skill or the Blacksmith's Smithing skill, are accessed via the 'craft' command and the recipes system.",
			"Your character can only learn one job, and once you learn a job you cannot change it later, so choose wisely!",
			"\n",
			"=== Recipes ===",
			"Once you have acquired a crafting skill from your job, you can use that skill to learn crafting recipes. Recipes can be learned either from a recipe cookbook item or from a recipe trainer.",
			"Type 'view recipes' to see a list of the recipes you currently know. Type 'recipe info <recipe>' to see more details about a recipe you know.",
			"Most recipes produce items when crafted. You can use the 'craft' command to create items from these recipes, provided you have the necessary ingredients.",
		},
	},
}

var MENU_WORLD_ENTRIES_CRAFTING = map[string]MenuEntry {
	"recipe": {
		usage: "recipe info <recipe>",
		description: "See a description of a recipe you know.",
		categories: []string { "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) < 2 || !strings.EqualFold(args[0], "info") {
				return false
			}

			searchWords := args[1:]
			recipe, err := fuzzyFindRecipe(player.character.RecipesKnown, searchWords)
			if err != nil {
				player.send(err.Error())
				return true
			}

			recipe.DescribeToPlayer(gamestate.world, player.character)
			return true
		},
	},

	"craft": {
		usage: "craft [amount] <recipe>",
		description: "Craft a recipe",
		categories: []string { "items" },
		handler: func (gamestate *GameState, player *Player, args []string) bool {
			if len(args) == 0 {
				return false
			}

			// Check that players are in a safe zone
			room := &gamestate.world.Rooms[player.character.Room]
			if !room.IsSafeZone() {
				player.send("You must be in a safe zone to craft items.")
				return true
			}

			// Parse amount
			amount, err := strconv.Atoi(args[0])
			if err != nil {
				amount = 1
			} else {
				args = args[1:]
				if len(args) == 0 {
					return false
				}
			}
			if amount <= 0 {
				player.send("You must specify a positive amount of items to craft.")
				return true
			}

			// Fuzzy find recipe
			recipe, err := fuzzyFindRecipe(player.character.RecipesKnown, args)
			if err != nil {
				player.send(err.Error())
				return true
			}

			var recipeNameWithAmount string
			if amount != 1 {
				recipeNameWithAmount = fmt.Sprintf("%d %s", amount, recipe.Name)
			} else {
				recipeNameWithAmount = recipe.Name
			}

			// Check that the player has the materials
			if player.character.Inventory.CountOfRecipeItems(recipe.Materials) < int32(amount) {
				player.send(fmt.Sprintf("You don't have enough materials for <g>%s</g>.", recipeNameWithAmount))
				return true
			}

			// Check that the player has space in their inventory
			sizeDelta := int32(0)
			for index := range len(recipe.Materials) {
				sizeDelta -= recipe.Materials[index].ItemType.UnitSize() * recipe.Materials[index].Amount * int32(amount)
			}
			for index := range len(recipe.Outputs) {
				sizeDelta += recipe.Outputs[index].ItemType.UnitSize() * recipe.Outputs[index].Amount * int32(amount)
			}
			if !player.character.Inventory.HasSpaceFor(sizeDelta, world.INVENTORY_CAPACITY_PLAYER) {
				player.send(fmt.Sprintf("You don't have enough space in your inventory for <g>%s</g>.", recipeNameWithAmount))
				return true
			}

			// Announce craft success
			player.send(fmt.Sprintf("You crafted <g>%s</g>.", recipeNameWithAmount))

			// Remove ingredients
			player.character.Inventory.RemoveRecipeItems(recipe.Materials, int32(amount))

			// Add outputs
			for outputIndex := range len(recipe.Outputs) {
				output := &recipe.Outputs[outputIndex]
				amountToAdd := output.Amount * int32(amount)

				for amountToAdd > 0 {
					if output.ItemType.CanStack() {
						item := gamestate.world.CreateItem(world.CreateItemParams {
							ItemType: output.ItemType,
							Amount: amountToAdd,
							Durability: 0,
						})
						player.character.Inventory.AddItem(item)
						amountToAdd = 0

						player.send(fmt.Sprintf("You got <g>%s</g>.", item.NameWithAmount()))
					} else {
						item := gamestate.world.CreateItem(world.CreateItemParams {
							ItemType: output.ItemType,
							Amount: 1,
							Durability: output.ItemType.MaxDurability(),
						})
						player.character.Inventory.AddItem(item)
						amountToAdd--

						player.send(fmt.Sprintf("You got <g>%s</g>.", item.NameWithAmount()))
					}
				}
			}

			return true
		},
	},
}
