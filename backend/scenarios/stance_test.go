package scenarios

import (
	"mud/world"
	"testing"
)

// The base warrior has the Stances skill and the base priest doesn't. The refusal tests use testdata/arena. The tome
// tests use testdata/stances, whose Training Hall holds two Guard Stance Tomes; using one teaches Guard Stance.

func newStanceGame(test *testing.T, class string) *testClient {
	game := newTestGame(test, "testdata/arena", 1)
	player := game.connect("alice")
	player.createCharacter("Hero", "human", class)
	player.login("Hero")
	return player
}

func TestStanceNeedsTheStancesSkill(test *testing.T) {
	player := newStanceGame(test, "priest")

	player.do("stance guard")
	player.expectSaw("You don't know how to do that.")
	player.do("stance none")
	player.expectSaw("You don't know how to do that.")
	player.do("stance")
	player.expectSaw("You don't know how to do that.")
}

func TestStanceNeedsAStanceName(test *testing.T) {
	player := newStanceGame(test, "warrior")

	player.do("stance")
	player.expectSaw("You must specify a stance, or say 'stance none'.")
	player.do("stance sleepy")
	player.expectSaw("There is no stance called 'sleepy'.")
}

func TestStanceMustBeKnown(test *testing.T) {
	player := newStanceGame(test, "warrior")

	player.do("stance berzerker")
	player.expectSaw("You don't know Berzerker stance.")
	player.expectNotSaw("You enter")

	// Names ignore case
	player.do("stance GUARD")
	player.expectSaw("You don't know Guard stance.")
	player.expectNotSaw("You enter")
}

func TestStanceNoneIsAlwaysAllowed(test *testing.T) {
	player := newStanceGame(test, "warrior")

	player.do("stance none")
	player.expectSaw("You leave your stance.")
}

func newStanceTomeGame(test *testing.T, class string) (*testGame, *testClient) {
	test.Helper()

	game := newTestGame(test, "testdata/stances", 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", class)
	player.login("Hero")

	// Wait for the first update so that the room's loot is filled
	game.tick(1)

	player.do("take all")
	player.expectSaw("Guard Stance Tome")

	return game, player
}

func TestStanceTomeTeachesGuardStance(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("stance guard")
	player.expectSaw("You don't know Guard stance.")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard stance!")

	player.do("stance guard")
	player.expectSaw("You enter Guard stance.")

	// Only the taught stance is known
	player.do("stance berzerker")
	player.expectSaw("You don't know Berzerker stance.")

	player.do("stance none")
	player.expectSaw("You leave your stance.")
}

func TestStanceTomeTwiceSaysAlreadyKnown(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard stance!")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You already know Guard stance.")
	player.expectNotSaw("You learned")
}

func TestKnownStancesAreSavedWithTheCharacter(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard stance!")

	// Logging out saves the character. Reload every save from disk, so Hero logs back in from the save file
	player.do("logout")
	err := game.world.LoadCharacters()
	if err != nil {
		test.Fatalf("Failed to reload character saves: %s", err.Error())
	}
	player.login("Hero")

	player.do("stance guard")
	player.expectSaw("You enter Guard stance.")
}

// The hook doesn't check the skill, so anyone can learn a stance, but only those with Stances can take one
func TestStanceTomeDoesNotGrantTheSkill(test *testing.T) {
	game, player := newStanceTomeGame(test, "priest")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard stance!")

	player.do("stance guard")
	player.expectSaw("You don't know how to do that.")
}

// Stance names are fuzzy matched against every stance, known or not
func TestStanceShortNames(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.expectSaw("You learned Guard stance!")

	player.do("stance g")
	player.expectSaw("You enter Guard stance.")
	player.do("stance GUA")
	player.expectSaw("You enter Guard stance.")
	player.do("stance n")
	player.expectSaw("You leave your stance.")

	// Short names of unknown stances still say which stance was meant
	player.do("stance berz")
	player.expectSaw("You don't know Berzerker stance.")
	player.do("stance duel")
	player.expectSaw("You don't know Dueling stance.")
}

func TestStanceAmbiguousName(test *testing.T) {
	player := newStanceGame(test, "warrior")

	// "e" is in none, Berzerker and Dueling
	player.do("stance e")
	player.expectSaw("There are multiple stances matching the name 'e'.")
	player.expectNotSaw("You enter")
	player.expectNotSaw("You leave your stance.")
}

func TestCurrentStanceIsSavedWithTheCharacter(test *testing.T) {
	game, player := newStanceTomeGame(test, "warrior")

	player.do("use tome")
	game.tick(1)
	player.do("stance guard")
	player.expectSaw("You enter Guard stance.")

	// Reload every save from disk, so the stance must come from the save file
	player.do("logout")
	err := game.world.LoadCharacters()
	if err != nil {
		test.Fatalf("Failed to reload character saves: %s", err.Error())
	}
	character, exists := game.world.GetCharacterIfExists("Hero")
	if !exists {
		test.Fatalf("Hero is missing after reloading saves")
	}
	if character.Stance != world.STANCE_GUARD {
		test.Fatalf("expected Hero to be in Guard after reloading, got %s", world.StanceToString(character.Stance))
	}

	// Logging back in keeps the stance
	player.login("Hero")
	if character.Stance != world.STANCE_GUARD {
		test.Fatalf("expected Hero to be in Guard after logging in, got %s", world.StanceToString(character.Stance))
	}

	// The loaded stats include Guard's bonus
	inGuard := character.Stats
	player.do("stance none")
	expectStanceStats(test, inGuard, character.Stats, world.STANCE_GUARD)
}

// STAT CHANGES

// The tests compare against Stance.GetStats so that tuning the numbers doesn't break them

func newStanceStatsGame(test *testing.T, fixture string) (*testGame, *testClient, *world.Character) {
	test.Helper()

	game := newTestGame(test, fixture, 1)
	player := game.connect("player")
	player.createCharacter("Hero", "human", "warrior")
	player.login("Hero")

	character, exists := game.world.GetCharacterIfExists("Hero")
	if !exists {
		test.Fatalf("Hero is missing")
	}
	for stance := range world.STANCE_COUNT {
		character.LearnStance(stance)
	}

	return game, player, character
}

// Fails unless inStance is outOfStance with the stance's stat changes added
func expectStanceStats(test *testing.T, inStance world.StatBlock, outOfStance world.StatBlock, stance world.Stance) {
	test.Helper()

	expected := outOfStance.Add(stance.GetStats())
	if inStance != expected {
		test.Fatalf("expected %s stats %v, got %v", world.StanceToString(stance), expected.Values, inStance.Values)
	}
}

func TestStanceChangesStats(test *testing.T) {
	_, player, character := newStanceStatsGame(test, "testdata/arena")
	outOfStance := character.Stats

	player.do("stance berzerker")
	expectStanceStats(test, character.Stats, outOfStance, world.STANCE_BERZERK)

	// Switching replaces the old stance's changes instead of stacking them
	player.do("stance guard")
	expectStanceStats(test, character.Stats, outOfStance, world.STANCE_GUARD)
	player.do("stance dueling")
	expectStanceStats(test, character.Stats, outOfStance, world.STANCE_DUEL)

	player.do("stance none")
	if character.Stats != outOfStance {
		test.Fatalf("expected stats %v after leaving the stance, got %v", outOfStance.Values, character.Stats.Values)
	}
}

// Stats are rebuilt from scratch when a condition starts, and the stance's changes must be part of the rebuild
func TestStanceStatsSurviveRecalculation(test *testing.T) {
	game, player, character := newStanceStatsGame(test, "testdata/conditions")

	// Wait for the first update so that the room's loot spawns
	game.tick(1)
	player.do("take all")
	player.expectSaw("You took")

	player.do("stance guard")
	player.do("use moldy apple")
	game.tick(1)
	player.expectSaw("Hero has been poisoned!")

	inGuard := character.Stats
	player.do("stance none")
	expectStanceStats(test, inGuard, character.Stats, world.STANCE_GUARD)
}

func TestBerzerkerAttacksAsIfStronger(test *testing.T) {
	_, player, character := newStanceStatsGame(test, "testdata/arena")
	damage := character.GetWeapons()[0].Damage

	player.do("stance berzerker")
	berzerkerDamage := character.GetWeapons()[0].Damage
	if berzerkerDamage <= damage {
		test.Fatalf("expected Berzerker damage above %d, got %d", damage, berzerkerDamage)
	}

	// Other stances don't change damage
	player.do("stance guard")
	if character.GetWeapons()[0].Damage != damage {
		test.Fatalf("expected Guard damage %d, got %d", damage, character.GetWeapons()[0].Damage)
	}
}

// COUNTERATTACKS

// Hero attacks the arena's Training Dummy, which fights back. Hero attacks first each update, so each update's forced
// checks are Hero's attack, then the Dummy's
func newGuardCounterGame(test *testing.T, stance string) (*testGame, *testClient) {
	test.Helper()

	game, player, _ := newStanceStatsGame(test, "testdata/arena")

	// Wait for the first update so that the dummy is spawned
	game.tick(1)

	if stance != "" {
		player.do("stance " + stance)
		player.expectSaw("You enter")
	}

	// Hero hits, the Dummy misses
	player.do("attack dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	player.expectSawHit("Hero", "Training Dummy")

	return game, player
}

// Forces Hero's next attack to hit, then the Dummy's attack to hit with the given deflect result
func pushDummyAttackChecks(game *testGame, deflect bool) {
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, deflect)
}

func TestGuardCountersDeflectedAttack(test *testing.T) {
	game, player := newGuardCounterGame(test, "guard")

	pushDummyAttackChecks(game, true)
	game.pushCheckResult(world.CHECK_COUNTER, true)
	// The counter is a normal attack that hits
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CRIT, false)
	game.pushCheckResult(world.CHECK_DEFLECT, false)
	game.tick(1)
	player.expectSawStartingWith("Training Dummy's attack glanced off Hero for")
	player.expectSaw("Hero counterattacks!")
	player.expectSawHit("Hero", "Training Dummy")
}

func TestGuardCounterCanFail(test *testing.T) {
	game, player := newGuardCounterGame(test, "guard")

	pushDummyAttackChecks(game, true)
	game.pushCheckResult(world.CHECK_COUNTER, false)
	game.tick(1)
	player.expectSawStartingWith("Training Dummy's attack glanced off Hero for")
	player.expectNotSaw("counterattacks")
}

func TestNoCounterOutsideGuard(test *testing.T) {
	for _, stance := range []string { "", "berzerker", "dueling" } {
		game, player := newGuardCounterGame(test, stance)

		pushDummyAttackChecks(game, true)
		game.tick(1)
		player.expectSawStartingWith("Training Dummy's attack glanced off Hero for")
		game.expectNotChecked(world.CHECK_COUNTER)
		player.expectNotSaw("counterattacks")
	}
}

func TestNoCounterWithoutDeflect(test *testing.T) {
	game, player := newGuardCounterGame(test, "guard")

	pushDummyAttackChecks(game, false)
	game.tick(1)
	player.expectSawHit("Training Dummy", "Hero")
	game.expectNotChecked(world.CHECK_COUNTER)
	player.expectNotSaw("counterattacks")
}
