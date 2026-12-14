package scenarios

import (
	"testing"
)

<<<<<<< HEAD
// Uses testdata/sheet. The test warrior has Dual Wield and the test priest doesn't.

func TestOffHandWeaponNeedsDualWield(test *testing.T) {
	testGame := newTestGame(test, "testdata/sheet", 1)
=======
// Uses testdata/dual_wield: one room, "Armory", whose "Equipment Rack" holds a Dagger and a Wooden Shield. The base
// warrior has Dual Wield and the base priest doesn't. The world adds the "Guard" class, which has Shields but not Dual
// Wield, so the only thing that can stop it from putting a shield in its off hand is a Dual Wield check.

func TestOffHandWeaponNeedsDualWield(test *testing.T) {
	testGame := newTestGame(test, "testdata/dual_wield", 1)
>>>>>>> main
	player := testGame.connect("player")
	player.createCharacter("Healer", "human", "priest")
	player.login("Healer")
	testGame.tick(1)

<<<<<<< HEAD
	player.do("take all from weapon rack")
=======
	player.do("take all from equipment rack")
>>>>>>> main
	player.expectSaw("You took")

	player.do("equip dagger in off hand")
	player.expectSaw("You need the skill Dual Wield to equip Dagger in your off hand.")

	player.do("equip dagger in main hand")
	player.expectSaw("You equipped Dagger")
}

func TestOffHandWeaponWithDualWield(test *testing.T) {
<<<<<<< HEAD
	testGame := newTestGame(test, "testdata/sheet", 1)
=======
	testGame := newTestGame(test, "testdata/dual_wield", 1)
>>>>>>> main
	player := testGame.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")
	testGame.tick(1)

<<<<<<< HEAD
	player.do("take all from weapon rack")
=======
	player.do("take all from equipment rack")
>>>>>>> main
	player.expectSaw("You took")

	player.do("equip dagger in off hand")
	player.expectSaw("You equipped Dagger")
}
<<<<<<< HEAD
=======

func TestShieldDoesNotNeedDualWield(test *testing.T) {
	testGame := newTestGame(test, "testdata/dual_wield", 1)
	player := testGame.connect("player")
	player.createCharacter("Guardian", "human", "guard")
	player.login("Guardian")
	testGame.tick(1)

	player.do("take all from equipment rack")
	player.expectSaw("You took")

	player.do("equip wooden shield")
	player.expectSaw("You equipped Wooden Shield")
}
>>>>>>> main
