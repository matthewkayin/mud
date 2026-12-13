---
name: writing-scenario-tests
description: "Writes scenario tests in backend/scenarios/ that read as plain player actions and expected messages, treat the game as a black box, and pass under any random seed."
when_to_use: "Use when the user asks to write, add, extend or fix a scenario test (e.g. 'add a scenario for trading', 'write a test that reproduces this bug', 'cover this in backend/scenarios'), and whenever you find yourself about to create or edit a *_test.go file or a fixture world under backend/scenarios/ while doing other work, such as building a feature or fixing a bug. Do NOT use for unit tests of unexported code that live next to that code (e.g. game/fuzzy_test.go). Follow all steps in order; do not shortcut based on this description."
paths: "backend/scenarios/**"
---

## Steps

### 1. Read the harness docs and the neighboring tests

Before writing anything, read:

- `docs/backend/testing.md`: the helpers, how steps and expectations work, the fixture worlds, and the Determinism section.
- The scenario file for the feature, if one exists (`backend/scenarios/<feature>_test.go`), plus its fixture world in `backend/scenarios/testdata/<feature>/`. Match its style and reuse its `new<Feature>Game` setup.
- `backend/scenarios/todo.md`, in case the scenario is already listed there.

If you are fixing a bug, write the test first and watch it fail before you change any game code.

### 2. Pick or build the fixture world

- Reuse an existing world if it already has what the scenario needs. If the scenario needs a different layout or different NPCs, add a new folder under `testdata/` with only those files, and don't pile more onto an existing world.
- Keep fixtures minimal, and name their contents for their role in the test: a "Training Dummy" with 1000 HP and 1 damage so the fight never ends, or a "Fast Dummy" with initiative 100 so it always acts first.
- Make the stats do the work wherever you can. If the dummy has huge HP, the test doesn't need to worry about killing it by accident. If its accuracy is 100, the test doesn't need to force its to-hit check.
- Never use Lua `math.random` in anything a test checks.
- Start the test file with a comment that describes the fixture world (rooms, NPCs and their relevant stats, loot) and why those values were picked, as `give_test.go` and `concentration_test.go` do.

### 3. Write each test as a story a player would recognize

Each test should read like a playthrough. Someone who knows the game's rules, but not its code, should be able to read only the commands and the expected messages and understand what rule is being checked. If a code change breaks the test, the failing line should make the reason obvious.

- Name the test after the rule it checks: `TestGiveCancelledWhenReceiverLeavesRoom`, not `TestGive3`.
- Use `client.do("...")` with the exact text a player would type.
- Expect the exact player-facing text (`alice.expectSaw("Bob rejected your gift.")`), checking right after each step and before starting the next one.
- When the scenario depends on something, add a short comment saying why: why a check is forced, or why the test waits one tick (for example, "inventory views update on the next heartbeat").
- One test checks one rule. Write a new test function for a new rule instead of adding more to an existing one.

### 4. Treat the game as a black box

- **Inputs** are commands (`do`), time (`tick`, `tickUntilSaw...`), connecting and disconnecting, and forced check results.
- **Outputs** are messages (`expectSaw` and friends) and what the server sends in heartbeats (`lastStatus`, `lastSheet`, `lastInventory`, `lastRoomMobs`). These are exactly what a real client receives.
- Never read or change `game.world`, `game.gamestate` or any other internal state to set up or check a scenario. To get the game into a state, play there: to hurt the player, let a dummy hit them; to give them an item, put it on the floor of the fixture room and `take` it.
- The exception is `game.pushCheckResult` (forced checks). If a scenario truly needs something the exported API doesn't offer, add an exported method to `GameState` or `World` that a player-facing feature could also use. Ask the user before you add one.

### 5. Prefer repetition over abstraction

Duplicated, plain-English commands are better than helpers that hide them.

- Don't write table-driven scenario tests. Don't loop over cases, and don't wrap the action under test or its assertions in a helper. Write out each test's `do` and `expectSaw` lines in full, even when the next test repeats most of them.
- Allowed helpers:
  - A `new<Feature>Game` function for startup boilerplate: load the world, connect, create a character, log in, and wait one tick for spawns.
  - Setup helpers that get the player ready before the behavior under test, such as `prepareBless` or `equipLongbow`.
  - Small expectation helpers for heartbeat data, such as `expectGold` or `expectInventoryView`, that fail with a clear message.
- A helper must not hide the step that the test is about. If deleting the helper would make the test's purpose clearer, delete it.
- Add a helper to `harness_test.go` only when many feature files need it and it is clearly general (like `expectSawAttack`). Document every helper you add there in the helper table in `docs/backend/testing.md`.

Good, because a reader sees everything:

```go
func TestGiveRejected(test *testing.T) {
	_, alice, bob := newGiveGame(test)

	alice.do("give 10 gold to bob")
	bob.do("no")
	bob.expectSaw("You rejected Alice's gift.")
	alice.expectSaw("Bob rejected your gift.")

	alice.expectGold(100)
	bob.expectGold(0)
}
```

Bad, because the reader has to open `offerAndAnswer` and decode the table to learn what is being tested:

```go
for _, testCase := range giveCases {
	offerAndAnswer(alice, bob, testCase.item, testCase.answer)
	checkGiveOutcome(test, alice, bob, testCase.expected)
}
```

### 6. Make the test seed independent

The seed only makes failures reproducible. A test must not depend on which seed it uses.

- Never assert a result that depends on a random roll unless you have forced that roll. Before the step that should use the roll, call `game.pushCheckResult(world.CHECK_<TYPE>, true|false)`, pushing one result per check, in the order the checks happen. The harness fails the step if a forced result goes unused. That usually means the scenario never reached the check (for example, a crit skips the deflection roll), so fix the scenario. Don't delete the push to make the error go away.
- When the outcome doesn't matter, use the helpers that accept every outcome: `expectSawAttack` / `tickUntilSawAttack` (hit, crit, glance or dodge), or `expectSawHit` / `tickUntilSawHit` (any outcome that dealt damage). Don't match `"X struck Y"` by hand.
- Don't assert exact damage numbers, loot amounts, or anything else drawn from `World.Random` without a forced check. Assert what the player can count on instead: that a message appeared, or that HP went down.
- Give waits generous limits, such as `tickUntilSaw("Hero has slain Training Dummy", 30)`, so that a run of unlucky rolls still passes.

### 7. Run and verify

From `backend/`:

```
go vet ./...
go test ./scenarios -run '<TestName>' -count=1
```

**This step is not optional:** prove that the test doesn't depend on the seed. Temporarily change the seed passed to `newTestGame` in the file's setup function to at least three other values (for example 2, 7 and 12345), run the tests each time, then put the original seed back. If a test passes under one seed and fails under another, it depends on a roll you haven't forced or on a wait that's too tight. Fix the test; don't pick a seed that happens to pass.

Then run the whole backend suite (`go test ./...`).

### 8. Update the docs alongside the test

- Remove the scenario's entry from `backend/scenarios/todo.md` if it had one.
- For a new fixture world, add a row to the fixture table in `docs/backend/testing.md`.
- If `CLAUDE.md`'s "Current state" describes the feature, mention the scenario file that covers it there.

## What to avoid

- Writing the setup and checks in Go instead of in commands and messages, which makes the test unreadable to someone who knows only the game.
- Asserting on whatever the current seed happens to produce, so that adding a single unrelated roll breaks the test.
- Forcing checks "just in case." Every push must be used, and every push says that the outcome matters to the scenario.
- Changing or deleting assertions just so a failing test passes, without understanding why it failed.
