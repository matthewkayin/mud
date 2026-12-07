package scenarios

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

// In testdata/shop, the Market (the start room) holds a Merchant and a Guard, and its loot is 100 Gold and a Pebble. The
// Street (north) is empty. The Merchant sells a Health Potion (10 gold, stacks), an Iron Sword (50 gold, doesn't stack)
// and an Anvil (1 gold, size 60, so a player's inventory of 100 only fits one). The Guard sells nothing. The Pebble
// (price 1) isn't for sale. Merchants buy items other than gold back for half their price, rounded down.

func TestShopListsWares(test *testing.T) {
	_, player := newShopGame(test)

	player.do("shop with merchant")
	player.expectSaw("You started shopping with Merchant. Here is a list of their wares:")
	player.expectSawTableRow("Merchant's Wares")
	player.expectSawTableRow("Item", "Type", "Price")
	player.expectSawTableRow("Health Potion", "Consumable", "10 Gold")
	player.expectSawTableRow("Iron Sword", "Sword (One-Handed)", "50 Gold")
	player.expectSawTableRow("Anvil", "Misc", "1 Gold")

	player.do("buy list")
	player.expectSawTableRow("Merchant's Wares")
	player.expectSawTableRow("Health Potion", "Consumable", "10 Gold")

	player.do("shop with merchant")
	player.expectSaw("You are already shopping with Merchant.")
	player.expectNotSaw("Merchant's Wares")
}

func TestShopWithNonMerchantIsRefused(test *testing.T) {
	_, player := newShopGame(test)

	player.do("shop with guard")
	player.expectSaw("Guard doesn't have anything to sell.")

	player.do("buy potion")
	player.expectSaw("You are not currently shopping with anyone.")

	player.do("sell pebble")
	player.expectSaw("You are not currently shopping with anyone.")
	player.expectInventoryHas("Pebble")
}

func TestBuyStackingItemChargesGold(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")

	player.do("buy 3 potion")
	player.expectSaw("You bought 3 Health Potion for 30 gold.")
	player.expectGold(70)
	player.expectInventoryHas("3 Health Potion")

	// Buying more adds to the same stack
	player.do("buy potion")
	player.expectSaw("You bought 1 Health Potion for 10 gold.")
	player.expectGold(60)
	player.expectInventoryHas("4 Health Potion")
}

func TestBuyNonStackingItemCreatesSeparateItems(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")

	player.do("buy 2 sword")
	player.expectSaw("You bought 2 Iron Sword for 100 gold.")

	// All of Hero's gold is spent, and each sword is its own item
	player.do("look at gold in inventory")
	player.expectSaw("There is no item called 'gold' in your inventory.")
	player.do("look at sword in inventory")
	player.expectSaw("There are multiple items matching 'sword' in your inventory.")
	player.do("look at sword 2 in inventory")
	player.expectSawStartingWith("Iron Sword (")
	player.do("look at sword 3 in inventory")
	player.expectSaw("There is no 'sword 3' matching that number in your inventory.")
}

func TestBuyRefusals(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")

	player.do("buy 0 potion")
	player.expectSaw("You must specify a positive amount of items to buy.")

	player.do("buy dragon")
	player.expectSaw("Merchant is not selling anything called 'dragon'.")

	player.do("buy 11 potion")
	player.expectSaw("You don't have enough gold to buy 11 Health Potion.")

	player.do("buy 2 anvil")
	player.expectSaw("You don't have enough inventory space for 2 Anvil.")

	// Nothing was bought
	player.expectGold(100)
	player.do("look at potion in inventory")
	player.expectSaw("There is no item called 'potion' in your inventory.")
}

func TestSellPaysHalfPrice(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")
	player.do("buy 3 potion")
	player.do("buy sword")
	player.expectGold(20)

	player.do("sell list")
	player.expectSawTableRow("Your Wares")
	player.expectSawTableRow("Item", "Type", "Price")
	player.expectSawTableRow("Health Potion", "Consumable", "5 Gold")
	player.expectSawTableRow("Iron Sword", "Sword (One-Handed)", "25 Gold")

	player.do("sell sword")
	player.expectSaw("You sold 1 Iron Sword for 25 gold.")
	player.expectGold(45)
	player.do("look at sword in inventory")
	player.expectSaw("There is no item called 'sword' in your inventory.")

	player.do("sell 2 potion")
	player.expectSaw("You sold 2 Health Potion for 10 gold.")
	player.expectGold(55)
	player.expectInventoryHas("Health Potion (")
}

// Selling a whole stack removes it from the inventory, which moves the last item into its place. The sale must still
// pay for the item that was sold
func TestSellWholeStackThatIsNotLastInInventory(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")
	player.do("buy 3 potion")
	player.do("buy sword")
	player.expectGold(20)

	player.do("sell all potion")
	player.expectSaw("You sold 3 Health Potion for 15 gold.")
	player.expectGold(35)
	player.expectInventoryHas("Iron Sword (")
	player.do("look at potion in inventory")
	player.expectSaw("There is no item called 'potion' in your inventory.")
}

func TestSellRefusals(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")
	player.do("buy sword")
	player.expectGold(50)

	player.do("sell 2 sword")
	player.expectSaw("You can only sell 1 Iron Sword at a time.")

	player.do("sell 2 pebble")
	player.expectSaw("You only have 1 Pebble.")

	player.do("sell 0 pebble")
	player.expectSaw("You must specify a positive amount of items to sell.")

	player.do("sell dragon")
	player.expectSaw("There is no item called 'dragon' in your inventory.")

	// Nothing was sold
	player.expectGold(50)
	player.expectInventoryHas("Iron Sword (")
	player.expectInventoryHas("Pebble")
}

func TestSellGoldIsRefused(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")

	player.do("sell gold")
	player.expectSaw("You cannot sell gold.")

	player.do("sell 10 gold")
	player.expectSaw("You cannot sell gold.")

	player.do("sell all gold")
	player.expectSaw("You cannot sell gold.")

	player.expectGold(100)

	// The sell list doesn't offer gold
	player.do("sell list")
	player.expectSawTableRow("Pebble", "Misc", "0 Gold")
	player.expectNotSaw("| Gold ")
}

func TestShoppingEndsWhenLeavingRoom(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")

	player.do("north")
	player.expectSaw("Street")

	player.do("buy potion")
	player.expectSaw("The person you were shopping with is no longer here.")

	player.do("sell pebble")
	player.expectSaw("The person you were shopping with is no longer here.")

	player.expectGold(100)
}

func TestTalkingToAnotherNpcEndsShopping(test *testing.T) {
	_, player := newShopGame(test)
	player.do("shop with merchant")

	player.do("talk to guard")
	player.expectSaw("Guard: Move along, citizen.")

	player.do("buy potion")
	player.expectSaw("You are not currently shopping with anyone.")
	player.expectGold(100)
}

// HELPERS

// Logs Hero, a human warrior, in to the Market and picks up its 100 Gold and the Pebble
func newShopGame(test *testing.T) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/shop", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	// Wait for the first update so that the NPCs spawn and the room's loot is filled
	game.tick(1)

	player.do("take all")
	player.expectSawAll("100 Gold", "Pebble")
	player.expectGold(100)

	return game, player
}

// Fails unless the client's inventory holds exactly amount gold
func (client *testClient) expectGold(amount int) {
	client.testgame.t.Helper()

	client.do("look at gold in inventory")
	if amount == 0 {
		client.expectSaw("There is no item called 'gold' in your inventory.")
		return
	}
	client.expectSawStartingWith(fmt.Sprintf("%d Gold (", amount))
}

// Fails unless looking at an inventory item whose description starts with prefix succeeds. The item is looked up by
// prefix's last word, so use its name (e.g. "3 Health Potion" or "Iron Sword (")
func (client *testClient) expectInventoryHas(prefix string) {
	client.testgame.t.Helper()

	words := strings.Fields(strings.TrimSuffix(prefix, "("))
	client.do("look at " + strings.ToLower(words[len(words) - 1]) + " in inventory")
	client.expectSawStartingWith(prefix)
}

// Fails unless a message in the latest step, after the last match, is a row of a table printed by printTable
// (backend/game/print_table.go) with exactly the given cells. Moves past the matching message
func (client *testClient) expectSawTableRow(cells ...string) {
	client.testgame.t.Helper()

	client.expectSawMatching([]*regexp.Regexp{ tableRowPattern(cells...) }, "the table row " + strings.Join(cells, " | "))
}

func tableRowPattern(cells ...string) *regexp.Regexp {
	quotedCells := make([]string, 0, len(cells))
	for _, cell := range cells {
		quotedCells = append(quotedCells, regexp.QuoteMeta(cell) + ` +`)
	}
	return regexp.MustCompile(`^\| ` + strings.Join(quotedCells, `\| `) + `\|$`)
}
