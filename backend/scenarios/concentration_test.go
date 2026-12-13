package scenarios

import (
	"mud/world"
	"testing"
)

// testdata/concentration has four rooms. The Armory (the start room) is a safe zone holding a Longbow, an Iron Sword
// and the Spellbooks of Firebolt (instant) and Lightning (cast time 2). The Range, to its east, has a neutral
// Training Dummy. The Gauntlet, to its north, has a hostile Fast Dummy with initiative 100, so it attacks the player
// first in every round. The Pen, to its west, has a hostile Slow Dummy with initiative 0, so it attacks the player
// last in every round. All dummies have 1000 HP and deal 1 damage.
//
// Each tick is one round. In the Gauntlet and the Pen, the tests force the dummy's to-hit check every round. A miss
// deals no damage and rolls no concentration. A mob only rolls concentration once its action has started charging, on
// its first turn after queueing it, so a hit before that turn rolls nothing.

type concentrationCharacter struct {
	name string
	class string
}

// Creates and logs in each character, then waits for the first update so that the dummies and the Armory's loot spawn
func newConcentrationGame(test *testing.T, characters ...concentrationCharacter) (*testGame, []*testClient) {
	test.Helper()

	concentrationGame := newTestGame(test, "testdata/concentration", 1)
	clients := make([]*testClient, 0, len(characters))
	for _, character := range characters {
		client := concentrationGame.connect(character.name)
		client.createCharacter(character.name, "human", character.class)
		client.login(character.name)
		clients = append(clients, client)
	}

	concentrationGame.tick(1)
	return concentrationGame, clients
}

// The client must be in the Armory
func equipLongbow(client *testClient) {
	client.testgame.t.Helper()

	client.do("take longbow")
	client.do("equip longbow")
	client.expectSaw("You equipped Longbow")
}

// Has the mage learn and prepare the spell from its spellbook. The mage must be in the Armory, which is a safe zone
func prepareSpell(mage *testClient, spellbook string, spell string) {
	mage.testgame.t.Helper()

	mage.do("take " + spellbook)
	mage.do("use " + spellbook)
	mage.do("prepare " + spell)
	mage.expectSaw("You prepared " + spell)
}

// Scenario 1
func TestConcentrationMeleeAttackIsImmediate(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Brute", "warrior" })
	brute := clients[0]

	brute.do("take sword")
	brute.do("equip sword in main hand")
	brute.expectSaw("You equipped Iron Sword")
	brute.do("north")

	// The dummy hits Brute before Brute's first turn, and Brute's melee attack still lands in the same round
	brute.do("attack fast dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.tick(1)
	brute.expectSawHit("Fast Dummy", "Brute")
	brute.expectSawAttack("Brute", "Fast Dummy")
	brute.expectNotSawAll("taking aim", "lost their concentration")
}

// Scenario 2
func TestConcentrationBowChargesBeforeFiring(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Ranger", "ranger" })
	ranger := clients[0]

	equipLongbow(ranger)
	ranger.do("east")

	ranger.do("attack dummy")
	game.tick(1)
	ranger.expectSaw("Ranger is taking aim...")
	ranger.expectNotSaw("loosed an arrow")
	ranger.expectNotSawAttack("Ranger", "Training Dummy")

	game.tick(1)
	ranger.expectSaw("Ranger loosed an arrow!")
	ranger.expectSawAttack("Ranger", "Training Dummy")
	ranger.expectNotSaw("taking aim")
}

// Starts the ranger's bow attack on the Fast Dummy and plays the first round, in which the ranger takes aim. The ranger
// must be in the Armory with a Longbow equipped
func startAimingAtFastDummy(game *testGame, ranger *testClient) {
	game.t.Helper()

	ranger.do("north")
	ranger.do("attack fast dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	ranger.expectSaw("Ranger is taking aim...")
	ranger.expectNotSaw("loosed an arrow")
	ranger.expectNotSawAttack("Ranger", "Fast Dummy")
}

// Scenario 3
func TestConcentrationBowFiresAfterPassedCheck(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Ranger", "ranger" })
	ranger := clients[0]

	equipLongbow(ranger)
	startAimingAtFastDummy(game, ranger)

	// The dummy hits the ranger before the shot, and the ranger keeps their aim
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, true)
	game.tick(1)
	ranger.expectSawHit("Fast Dummy", "Ranger")
	ranger.expectSaw("Ranger loosed an arrow!")
	ranger.expectSawAttack("Ranger", "Fast Dummy")
	ranger.expectNotSaw("lost their concentration")
}

// Scenario 4
func TestConcentrationBowRestartsAimAfterFailedCheck(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Ranger", "ranger" })
	ranger := clients[0]

	equipLongbow(ranger)
	startAimingAtFastDummy(game, ranger)

	// The dummy hits the ranger before the shot and breaks their aim. The ranger is still attacking, so they take aim
	// again on their turn, later in the same round
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, false)
	game.tick(1)
	ranger.expectSawHit("Fast Dummy", "Ranger")
	ranger.expectSaw("Ranger lost their concentration!")
	ranger.expectSaw("Ranger is taking aim...")
	ranger.expectNotSawAll("stopped attacking", "loosed an arrow")
	ranger.expectNotSawAttack("Ranger", "Fast Dummy")

	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	ranger.expectSaw("Ranger loosed an arrow!")
	ranger.expectSawAttack("Ranger", "Fast Dummy")
	ranger.expectNotSaw("stopped attacking")
}

// Scenario 4b. A hit before the ranger's first turn comes before the bow starts charging, so it rolls no concentration
func TestConcentrationBowIsNotInterruptedBeforeTakingAim(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Ranger", "ranger" })
	ranger := clients[0]

	equipLongbow(ranger)
	ranger.do("north")
	ranger.do("attack fast dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.tick(1)
	game.expectNotChecked(world.CHECK_CONCENTRATION)
	ranger.expectSawHit("Fast Dummy", "Ranger")
	ranger.expectSaw("Ranger is taking aim...")
	ranger.expectNotSawAll("lost their concentration", "loosed an arrow")
}

// Scenario 5
func TestConcentrationHiddenArcherStaysHiddenWhileAiming(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Ranger", "ranger" }, concentrationCharacter{ "Brute", "warrior" })
	ranger, brute := clients[0], clients[1]

	equipLongbow(ranger)
	ranger.do("east")
	brute.do("east")

	game.pushCheckResult(world.CHECK_STEALTH, true)
	ranger.do("hide")
	brute.expectSaw("Ranger disappeared into the shadows.")
	ranger.do("attack dummy")

	// Only the ranger knows they are aiming, and they stay hidden
	game.tick(1)
	ranger.expectSaw("You are taking aim...")
	brute.expectNotSawAll("taking aim", "Ranger is no longer hidden", "loosed an arrow")
	brute.expectNotSawAttack("Ranger", "Training Dummy")
	expectHidden(ranger, true)

	brute.do("look at ranger")
	brute.expectNotSaw("Ranger is unharmed.")

	// Firing reveals the ranger. The arrow hits and the Dummy's attack back misses, so the ranger is unharmed
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	brute.expectSaw("Ranger is no longer hidden.")
	brute.expectSaw("Ranger loosed an arrow!")
	brute.expectSawAttack("Ranger", "Training Dummy")
	expectHidden(ranger, false)

	brute.do("look at ranger")
	brute.expectSaw("Ranger is unharmed.")
}

// Scenario 6. An instant spell goes off on the caster's first turn, so a hit before that turn can't interrupt it
func TestConcentrationInstantSpellIsNeverInterrupted(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Mage", "mage" })
	mage := clients[0]

	prepareSpell(mage, "spellbook of firebolt", "Firebolt")
	mage.do("north")

	mage.do("cast firebolt on fast dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.tick(1)
	game.expectNotChecked(world.CHECK_CONCENTRATION)
	mage.expectSawHit("Fast Dummy", "Mage")
	mage.expectSaw("Mage cast Firebolt!")
	mage.expectNotSawAll("lost their concentration", "is casting a spell")
}

// Starts the mage's Lightning cast on the Fast Dummy and plays the first round. The dummy hits the mage before the
// mage's first turn, which rolls no concentration since the spell hasn't started charging, and the mage then charges
// the spell. The mage must be in the Armory with Lightning prepared
func startChargingLightning(game *testGame, mage *testClient) {
	game.t.Helper()

	mage.do("north")
	mage.do("cast lightning on fast dummy")
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.tick(1)
	game.expectNotChecked(world.CHECK_CONCENTRATION)
	mage.expectSawHit("Fast Dummy", "Mage")
	mage.expectSaw("Mage is casting a spell...")
	mage.expectNotSawAll("lost their concentration", "cast Lightning")
}

// Scenario 7
func TestConcentrationChargedSpellCastAfterPassedCheck(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Mage", "mage" })
	mage := clients[0]

	prepareSpell(mage, "spellbook of lightning", "Lightning")
	startChargingLightning(game, mage)

	// The dummy hits the charging mage before the mage's turn, and the mage keeps their concentration
	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, true)
	game.tick(1)
	mage.expectSawHit("Fast Dummy", "Mage")
	mage.expectSaw("Mage cast Lightning!")
	mage.expectSaw("Lightning struck Fast Dummy")
	mage.expectNotSaw("lost their concentration")
}

// Scenario 8
func TestConcentrationChargedSpellStopsAfterFailedCheck(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Mage", "mage" })
	mage := clients[0]

	prepareSpell(mage, "spellbook of lightning", "Lightning")
	startChargingLightning(game, mage)

	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, false)
	game.tick(1)
	mage.expectSawHit("Fast Dummy", "Mage")
	mage.expectSaw("Mage lost their concentration!")
	mage.expectNotSawAll("is casting a spell", "cancelled their spell", "cast Lightning")

	// The mage is idle now, so the spell never goes off
	game.tick(3)
	mage.expectNotSawAll("is casting a spell", "cancelled their spell", "cast Lightning")
	if mage.lastStatus == nil || mage.lastStatus.PendingAction {
		test.Fatalf("Expected Mage to have no pending action, got status %+v.\n%s", mage.lastStatus, mage.transcript())
	}
}

// Scenario 9. The mage acts first, so the spell is already charging when the dummy hits later in the same round
func TestConcentrationChargedSpellChecksInFirstRoundWhenCasterActsFirst(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Mage", "mage" })
	mage := clients[0]

	prepareSpell(mage, "spellbook of lightning", "Lightning")
	mage.do("west")
	mage.do("cast lightning on slow dummy")

	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, true)
	game.tick(1)
	mage.expectSaw("Mage is casting a spell...")
	mage.expectSawHit("Slow Dummy", "Mage")
	mage.expectNotSawAll("lost their concentration", "cast Lightning")

	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	mage.expectSaw("Mage cast Lightning!")
	mage.expectSaw("Lightning struck Slow Dummy")
}

// Scenario 10
func TestConcentrationChargedSpellStopsInFirstRoundWhenCasterActsFirst(test *testing.T) {
	game, clients := newConcentrationGame(test, concentrationCharacter{ "Mage", "mage" })
	mage := clients[0]

	prepareSpell(mage, "spellbook of lightning", "Lightning")
	mage.do("west")
	mage.do("cast lightning on slow dummy")

	game.pushCheckResult(world.CHECK_TO_HIT, true)
	game.pushCheckResult(world.CHECK_CONCENTRATION, false)
	game.tick(1)
	mage.expectSaw("Mage is casting a spell...")
	mage.expectSawHit("Slow Dummy", "Mage")
	mage.expectSaw("Mage lost their concentration!")

	game.pushCheckResult(world.CHECK_TO_HIT, false)
	game.tick(1)
	mage.expectNotSawAll("is casting a spell", "cast Lightning")
}
