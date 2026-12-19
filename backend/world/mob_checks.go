package world

import (
	"fmt"
	"log"
)

// The kind of pass/fail check a roll is for. Every pass/fail roll goes through rollCheck with its CheckType, so that
// tests can force the result of the next check of a given type with World.PushCheckResult
type CheckType int
const (
	CHECK_TO_HIT CheckType = iota
	CHECK_CRIT
	CHECK_DEFLECT
	CHECK_TAUNT
	CHECK_ESCAPE
	CHECK_STEALTH
	CHECK_CONCENTRATION
	CHECK_LUCKY
	CHECK_APPLY_CONDITION
	CHECK_COUNTER
	CHECK_TYPE_COUNT
)

const CHECK_CHANCE_MIN float32 = 0.05
const CHECK_CHANCE_MAX float32 = 0.95

const CHECK_TO_HIT_WEIGHT float32 = 1.0 / 6.0
const CHECK_STEALTH_WEIGHT float32 = 0.5

func (checkType CheckType) String() string {
	switch checkType {
		case CHECK_TO_HIT:
			return "to_hit"
		case CHECK_CRIT:
			return "crit"
		case CHECK_DEFLECT:
			return "deflect"
		case CHECK_TAUNT:
			return "taunt"
		case CHECK_ESCAPE:
			return "escape"
		case CHECK_STEALTH:
			return "stealth"
		case CHECK_CONCENTRATION:
			return "concentration"
		case CHECK_LUCKY:
			return "lucky"
		case CHECK_APPLY_CONDITION:
			return "apply_condition"
		case CHECK_COUNTER:
			return "counter"
		default:
			return "unknown"
	}
}

// Makes the next check of checkType return result instead of rolling. Forced results for the same type are used in
// the order they were pushed. Only for tests: nothing in the game forces checks
func (world *World) PushCheckResult(checkType CheckType, result bool) {
	world.forcedCheckResults[checkType] = append(world.forcedCheckResults[checkType], result)
}

// How many results pushed with PushCheckResult for checkType haven't been used by a check yet. Only for tests
func (world *World) UnusedCheckResultCount(checkType CheckType) int {
	return len(world.forcedCheckResults[checkType])
}

// How many checks of checkType have been made, forced or not. Only for tests
func (world *World) CheckCount(checkType CheckType) int {
	return world.checkCounts[checkType]
}

func contestedCheckChance(rank int32, difficulty int32, weight float32) float32 {
	if rank == 0 && difficulty == 0 {
		return CHECK_CHANCE_MAX
	}
	chance := float32(rank) / (float32(rank) + (float32(difficulty) * weight))
	return max(min(chance, CHECK_CHANCE_MAX), CHECK_CHANCE_MIN)
}

// Passes with the given chance (0 to 1), unless a test forced the result of the next check of checkType
func rollCheck(world *World, checkType CheckType, chance float32) bool {
	world.checkCounts[checkType]++

	// Always roll, so a forced check doesn't change the numbers later rolls get
	result := world.Random.Float32() < chance

	// If there's no forced results, return the result of the roll
	forcedResults := world.forcedCheckResults[checkType]
	if len(forcedResults) == 0 {
		return result
	}

	// Otherwise, return the forced result
	world.forcedCheckResults[checkType] = forcedResults[1:]
	return forcedResults[0]
}

// Rolls CHECK_LUCKY for mob, which only players can pass. On a pass, the check the mob failed (or, for a defender,
// the check the attacker passed) is rolled again
func (mob *Mob) rollLucky(world *World) bool {
	if !mob.IsPlayer() {
		return false
	}
	luckyChance := float32(mob.Character.Attribute(ATTR_LCK)) / 200.0
	return rollCheck(world, CHECK_LUCKY, luckyChance)
}

// Tells the room that mob got lucky on a check of checkType, or only mob, if it's hidden
func (mob *Mob) narrateLucky(world *World, checkType CheckType) {
	var message string
	switch checkType {
		case CHECK_CONCENTRATION:
			// A passed concentration check has no message of its own, so this one says what the luck was for
			message = fmt.Sprintf("<y>%s</y> got <r>lucky</r> and kept their concentration!", mob.Name)
		default:
			message = fmt.Sprintf("<y>%s</y> got <r>lucky</r>!", mob.Name)
	}

	if mob.CheckFlag(MOB_FLAG_HIDDEN) {
		mob.Message(world, message)
		return
	}
	world.MessageRoom(mob.Room, message)
}

// Rolls a check for mob. If a player fails it and passes CHECK_LUCKY, the check is rolled again, and a pass on the
// reroll is narrated with narrateLucky
func (mob *Mob) rollCheckWithLuck(world *World, checkType CheckType, chance float32) bool {
	if checkType == CHECK_LUCKY {
		log.Printf("warn: called rollCheckWithLuck with checkType LUCKY")
		return false
	}

	if rollCheck(world, checkType, chance) {
		return true
	}

	if mob.rollLucky(world) && rollCheck(world, checkType, chance) {
		mob.narrateLucky(world, checkType)
		return true
	}

	return false
}

// Rolls a check for mob against defender, with luck on both sides. The attacker gets lucky as in rollCheckWithLuck.
// If the check passes and the defender is a player who passes CHECK_LUCKY, the check is rolled again, and a failure on
// the reroll is narrated as the defender's luck
func (mob *Mob) rollContestedCheckWithLuck(world *World, defender *Mob, checkType CheckType, chance float32) bool {
	if checkType == CHECK_LUCKY {
		log.Printf("warn: called rollContestedCheckWithLuck with checkType LUCKY")
		return false
	}

	if !mob.rollCheckWithLuck(world, checkType, chance) {
		return false
	}

	if defender.rollLucky(world) && !rollCheck(world, checkType, chance) {
		defender.narrateLucky(world, checkType)
		return false
	}

	return true
}

func (mob *Mob) rollTaunt(world *World, targetMob *Mob) bool {
	// Redundant check, should be unnecessary, but better safe than to crash the server
	if !mob.IsPlayer() || !targetMob.IsEvil() {
		return false
	}

	chance := contestedCheckChance(mob.Character.Attribute(ATTR_STR), targetMob.Stat(STAT_FOCUS), 1.0)
	chance *= (1.0 - mob.tauntCooldown)

	return mob.rollCheckWithLuck(world, CHECK_TAUNT, chance)
}

func (mob *Mob) RollEscape(world *World) (bool, *Mob) {
	var blocker *Mob = nil
	var highestStickiness int32 = 0

	room := &world.Rooms[mob.Room]
	for _, occupantHandle := range room.Occupants {
		occupant := world.Mobs.Get(occupantHandle)
		if !occupant.isHostileTo(mob) {
			continue
		}

		stickiness := occupant.Npc.data.stickiness
		if blocker == nil || stickiness > highestStickiness {
			blocker = occupant
			highestStickiness = stickiness
			continue
		}
	}

	// Roll
	chance := mob.escapeChance * (1.0 - (float32(highestStickiness) / 100.0))
	escaped := mob.rollCheckWithLuck(world, CHECK_ESCAPE, chance)
	mob.escapeChance = 0.0

	return escaped, blocker
}

func (mob *Mob) rollToHit(world *World, defender *Mob) bool {
	chance := contestedCheckChance(mob.Stat(STAT_ACCURACY), defender.Stat(STAT_EVASION), CHECK_TO_HIT_WEIGHT)
	return mob.rollContestedCheckWithLuck(world, defender, CHECK_TO_HIT, chance)
}

func (mob *Mob) rollCrit(world *World) bool {
	return mob.rollCheckWithLuck(world, CHECK_CRIT, float32(mob.Stat(STAT_CRIT_CHANCE)) / 100.0)
}

// Rolls whether mob deflects attack, which lowers its damage by mob's deflection amount
func (mob *Mob) rollDeflect(world *World, attack MobAttack) bool {
	deflectChance := (mob.Stat(STAT_DEFLECTION) - attack.penetration) * MOB_DEFLECTION_PER_POINT
	deflectChance = max(min(deflectChance, 100), 0)
	return mob.rollCheckWithLuck(world, CHECK_DEFLECT, float32(deflectChance) / 100.0)
}

func (mob *Mob) rollStealth(world *World) bool {
	minChance := CHECK_CHANCE_MAX
	isEnemyInRoom := false

	// Check each enemy in the room to determine the lowest possible stealth chance to roll against
	room := &world.Rooms[mob.Room]
	for index := range len(room.Occupants) {
		enemy := world.Mobs.Get(room.Occupants[index])
		if mob.IsEvil() == enemy.IsEvil() {
			continue
		}

		isEnemyInRoom = true

		checkWeight := CHECK_STEALTH_WEIGHT * mob.escapeChance * (1.0 - enemy.alertness)
		chanceAgainstNpc := contestedCheckChance(mob.Stat(STAT_STEALTH), enemy.Stat(STAT_FOCUS), checkWeight)
		minChance = min(minChance, chanceAgainstNpc)
	}

	if !isEnemyInRoom {
		return true
	}

	return mob.rollCheckWithLuck(world, CHECK_STEALTH, minChance)
}

func (mob *Mob) rollConcentration(world *World, attackDamage int32) bool {
	chance := contestedCheckChance(mob.Stat(STAT_FOCUS), attackDamage / 2, 1.0)
	return mob.rollCheckWithLuck(world, CHECK_CONCENTRATION, chance)
}

func (mob *Mob) rollApplyCondition(world *World, chance float32) bool {
	return mob.rollCheckWithLuck(world, CHECK_APPLY_CONDITION, chance)
}
