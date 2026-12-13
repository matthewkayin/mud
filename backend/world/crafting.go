package world

import (
	"fmt"

	"github.com/mmcdole/lunar"
)

const RECIPE_DATA_FOLDER = "recipes"

type RecipeItem struct {
	ItemType *ItemType
	Amount int32
}

type Recipe struct {
	Name string
	Description string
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
	recipe.Description = parser.getString(table, "description")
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
	itemList := make([]RecipeItem, 0, itemCount)
	for index := 1; index <= itemCount; index++ {
		key := fmt.Sprintf("%s[%d]", key, index)

		valueTable, ok := parser.rawGetIndex(table, index).AsTable()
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

		itemList = append(itemList, RecipeItem {
			ItemType: itemType,
			Amount: amount,
		})
	}

	return itemList
}
