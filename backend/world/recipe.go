package world

import (
	"fmt"
	"mud/util"
	"slices"

	"github.com/mmcdole/lunar"
)

const RECIPE_DATA_FOLDER = "recipes"

type RecipeItem struct {
	ItemType *ItemType
	Amount int32
}

type Recipe struct {
	Name string

	RequiredSkill Skill
	RequiredLevel int32

	Materials []RecipeItem
	Outputs []RecipeItem
}

func (world *World) loadRecipes() []ScriptProblem {
	files, problems := world.scriptLoadFolder(RECIPE_DATA_FOLDER)

	world.Recipes = make(map[string]*Recipe)

	for _, file := range files {
		// Parse recipe
		parser := newScriptParser(file.path, file.table)
		recipe := parser.parseRecipe(world, file.table)
		if recipe == nil {
			problems = append(problems, parser.problems...)
			continue
		}

		// Check for duplicates
		_, duplicateRecipeName := world.Recipes[recipe.Name]
		if duplicateRecipeName {
			parser.addProblem("name", fmt.Errorf("Recipe has name '%s' which is a duplicate of another recipe.", recipe.Name))
			problems = append(problems, parser.problems...)
			continue
		}

		world.Recipes[recipe.Name] = recipe
	}

	return problems
}

func (parser *ScriptParser) parseRecipe(world *World, table *lua.Table) *Recipe {
	recipe := &Recipe{}

	recipe.Name = parser.getString(table, "name")

	recipe.RequiredSkill = parser.getSkill(table, "required_skill")
	recipe.RequiredLevel = parser.getOptionalInt32(table, "required_level", 1)
	parser.checkInt32Positive(recipe.RequiredLevel, "required_level")

	recipe.Materials = parser.getRecipeItemList(world, table, "materials")
	recipe.Outputs = parser.getRecipeItemList(world, table, "outputs")

	parser.reportUnreadFields()
	if len(parser.problems) != 0 {
		return nil
	}

	return recipe
}

func (parser *ScriptParser) getRecipeItemList(world *World, table *lua.Table, key string) []RecipeItem {
	itemListTable := parser.getTable(table, key)
	if itemListTable == nil {
		return []RecipeItem{}
	}

	itemCount := parser.rawLen(itemListTable)
	if itemCount == 0 {
		parser.addProblem(key, fmt.Errorf("item list cannot be empty."))
	}

	itemList := make([]RecipeItem, 0, itemCount)
	for index := 1; index <= itemCount; index++ {
		key := fmt.Sprintf("%s[%d]", key, index)

		valueTable, ok := parser.rawGetIndex(itemListTable, index).AsTable()
		if !ok {
			parser.addProblem(key, fmt.Errorf("invalid type. %s should be a table", key))
			continue
		}

		itemTypeString := parser.getString(valueTable, "item")
		itemType, ok := world.ItemTypes[itemTypeString]
		if !ok {
			parser.addProblem("item", fmt.Errorf("unrecognized item type '%s' on %s.item.", itemTypeString, key))
			continue
		}

		amount := parser.getInt32(valueTable, "amount")
		parser.checkInt32Positive(amount, "amount")

		// Check for duplicates of the same item type in the list
		duplicate := slices.ContainsFunc(itemList, func (recipeItem RecipeItem) bool {
			return recipeItem.ItemType == itemType
		})
		if duplicate {
			parser.addProblem("item", fmt.Errorf("item type '%s' already appears in this item list.", itemType.Name))
			continue
		}

		itemList = append(itemList, RecipeItem {
			ItemType: itemType,
			Amount: amount,
		})
	}

	return itemList
}

func recipeItemListToString(recipeItems []RecipeItem) string {
	itemNames := make([]string, 0, len(recipeItems))
	for index := range len(recipeItems) {
		itemNames = append(itemNames, fmt.Sprintf("<g>%d %s</g>", recipeItems[index].Amount, recipeItems[index].ItemType.Name))
	}

	return util.CombineNames(itemNames)
}

func (recipe *Recipe) DescribeToPlayer(world *World, character *Character) {
	world.MessagePlayer(character.PlayerKey, fmt.Sprintf("%s (%s)", recipe.Name, recipe.RequiredSkill.String()))
	world.MessagePlayer(character.PlayerKey, fmt.Sprintf("Requires level %d.", recipe.RequiredLevel))
	world.MessagePlayer(character.PlayerKey, fmt.Sprintf("You can make %d | You have %d",
		character.Inventory.CountOfRecipeItems(recipe.Materials),
		character.Inventory.CountOfRecipeItems(recipe.Outputs),
	))
	world.MessagePlayer(character.PlayerKey, fmt.Sprintf("Ingredients: %s", recipeItemListToString(recipe.Materials)))
	world.MessagePlayer(character.PlayerKey, fmt.Sprintf("Outputs: %s", recipeItemListToString(recipe.Outputs)))
}
