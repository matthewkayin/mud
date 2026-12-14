package scenarios

import (
	"testing"
)

// Uses testdata/sheet. The test warrior has Dual Wield and the test priest doesn't.

func TestOffHandWeaponNeedsDualWield(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
	player := testGame.connect("player")
	player.createCharacter("Healer", "human", "priest")
	player.login("Healer")
	testGame.tick(1)

	player.do("take all from weapon rack")
	player.expectSaw("You took")

	player.do("equip dagger in off hand")
	player.expectSaw("You need the skill Dual Wield to equip Dagger in your off hand.")

	player.do("equip dagger in main hand")
	player.expectSaw("You equipped Dagger")
}

func TestOffHandWeaponWithDualWield(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")
	testGame.tick(1)

	player.do("take all from weapon rack")
	player.expectSaw("You took")

	player.do("equip dagger in off hand")
	player.expectSaw("You equipped Dagger")
}
