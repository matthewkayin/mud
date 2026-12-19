package world

import (
	"fmt"
	"github.com/mmcdole/lunar"
)

var SCRIPT_LIBRARY_PLAYER = map[string]lua.NativeFunc {
	// Returns the player's race
	//
	// @param player MobHandle
	// @return string
	"player_get_race": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		return frame.ReturnString(playerMob.Character.Race.Name)
	},

	// Returns the player's class
	//
	// @param player MobHandle
	// @return string
	"player_get_class": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		return frame.ReturnString(playerMob.Character.Class.Name)
	},

	// Returns the player's job. If the player has no job, this returns nil.
	//
	// @param player MobHandle
	// @return string|nil
	"player_get_job": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		if playerMob.Character.Job == nil {
			return frame.ReturnNil()
		}

		return frame.ReturnString(playerMob.Character.Job.Name)
	},

	// Sets the player's job. You must use the job's lowercase name in order for this function to work.
	//
	// @param player MobHandle
	// @param job string
	"player_set_job": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		jobString, ok := frame.String(1)
		if !ok {
			frame.ThrowArgTypeError(1, lua.StringKind)
		}
		job, ok := __world.JobData[jobString]
		if !ok {
			frame.ThrowArgError(1, fmt.Sprintf("unrecognized job '%s'. remember you must use the lowercase job string.", jobString))
		}

		playerMob.Character.Job = job
		playerMob.Character.calculateAttributes()
		playerMob.Character.calculateStats()
		return frame.Return()
	},

	// Grants the player the specified amount of experience
	//
	// @param handle MobHandle
	// @param amount integer
	"player_grant_experience": func(frame lua.Frame) lua.Outcome {
		mob := frameGetPlayerArg(&frame, 0)
		amount := frameGetIntegerArg(&frame, 1, "amount")
		if amount <= 0 {
			frame.ThrowArgError(1, "amount must be positive")
		}

		mob.Character.grantExperience(__world, int32(amount))
		return frame.Return()
	},

	// Returns true if the player knows the specified spell
	//
	// @param player MobHandle
	// @param spell string
	// @return bool
	"player_knows_spell": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		spell := frameGetSpellArg(&frame, 1)
		return frame.ReturnBool(playerMob.Character.HasKnownSpell(spell))
	},

	// Returns true if the player knows the specified recipe
	//
	// @param player MobHandle
	// @param recipe string
	// @return bool
	"player_knows_recipe": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		recipe := frameGetRecipeArg(&frame, 1)
		return frame.ReturnBool(playerMob.Character.HasKnownRecipe(recipe))
	},

	// Teaches the player the specified spell. Returns true if the teaching was successful
	//
	// @param player MobHandle
	// @param spell string
	// @return bool
	"player_learn_spell": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		spell := frameGetSpellArg(&frame, 1)
		return frame.ReturnBool(playerMob.Character.LearnSpell(__world, spell))
	},

	// Teaches the player the specified recipe. Returns true if the teaching was successful
	//
	// @param player MobHandle
	// @param recipe string
	// @return bool
	"player_learn_recipe": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		recipe := frameGetRecipeArg(&frame, 1)
		return frame.ReturnBool(playerMob.Character.LearnRecipe(__world, recipe))
	},

	// Teaches the player the specified stance. Returns true if the teaching was successful
	//
	// @param player MobHandle
	// @param stance string
	// @return bool
	"player_learn_stance": func(frame lua.Frame) lua.Outcome {
		playerMob := frameGetPlayerArg(&frame, 0)
		stance := frameGetStanceArg(&frame, 1)
		character := playerMob.Character

		if !character.LearnStance(stance) {
			__world.MessagePlayer(character.PlayerKey, fmt.Sprintf("You already know <g>%s</g> stance.", StanceToString(stance)))
			return frame.ReturnBool(false)
		}

		__world.MessagePlayer(character.PlayerKey, fmt.Sprintf("You learned <g>%s</g> stance!", StanceToString(stance)))
		return frame.ReturnBool(true)
	},
}

// HELPERS

// STANCE_NONE can't be learned, so it's refused like an unknown name
func frameGetStanceArg(frame *lua.Frame, index int) Stance {
	stanceName, ok := frame.String(index)
	if !ok {
		frame.ThrowArgTypeError(index, lua.StringKind)
	}
	stance, ok := StanceFromString(stanceName)
	if !ok || stance == STANCE_NONE {
		frame.ThrowArgError(index, fmt.Sprintf("unrecognized stance '%s'", stanceName))
	}

	return stance
}

func frameGetSpellArg(frame *lua.Frame, index int) *Spell {
	spellName, ok := frame.String(index)
	if !ok {
		frame.ThrowArgTypeError(index, lua.StringKind)
	}
	spell, ok := __world.Spells[spellName]
	if !ok {
		frame.ThrowArgError(index, fmt.Sprintf("unrecognized spell '%s'", spellName))
	}

	return spell
}

func frameGetRecipeArg(frame *lua.Frame, index int) *Recipe {
	recipeName, ok := frame.String(index)
	if !ok {
		frame.ThrowArgTypeError(index, lua.StringKind)
	}
	recipe, ok := __world.Recipes[recipeName]
	if !ok {
		frame.ThrowArgError(index, fmt.Sprintf("unrecognized recipe '%s'", recipeName))
	}

	return recipe
}
