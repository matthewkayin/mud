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
}
