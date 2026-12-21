package world

import (
	"fmt"
	"mud/util"
	"github.com/mmcdole/lunar"
)

var SCRIPT_LIBRARY_NPC = map[string]lua.NativeFunc {
	// Sends a dialog message to the specified player
	//
	// @param npc MobHandle
	// @param player MobHandle
	// @param message string
	"npc_say_to_player": func(frame lua.Frame) lua.Outcome {
		npc := frameGetNpcArg(&frame, 0)
		player := frameGetPlayerArg(&frame, 1)
		message, ok := frame.String(2)
		if !ok {
			frame.ThrowArgTypeError(2, lua.StringKind)
		}

		npc.Npc.sayToPlayer(__world, player.Character.PlayerKey, message)
		return frame.Return()
	},

	// Sends a dialog message to the room
	//
	// @param npc MobHandle
	// @param message string
	"npc_say_to_room": func(frame lua.Frame) lua.Outcome {
		npc := frameGetNpcArg(&frame, 0)
		message, ok := frame.String(1)
		if !ok {
			frame.ThrowArgTypeError(1, lua.StringKind)
		}

		npc.Npc.sayToRoom(__world, message)
		return frame.Return()
	},

	// Sends a narration message to the specified player
	//
	// @param npc MobHandle
	// @param player MobHandle
	// @param message string
	"npc_narrate_to_player": func(frame lua.Frame) lua.Outcome {
		npc := frameGetNpcArg(&frame, 0)
		player := frameGetPlayerArg(&frame, 1)
		message, ok := frame.String(2)
		if !ok {
			frame.ThrowArgTypeError(2, lua.StringKind)
		}

		npc.Npc.narrateToPlayer(__world, player.Character.PlayerKey, message)
		return frame.Return()
	},

	// Sends a narration message to the room
	//
	// @param npc MobHandle
	// @param message string
	"npc_narrate_to_room": func(frame lua.Frame) lua.Outcome {
		npc := frameGetNpcArg(&frame, 0)
		message, ok := frame.String(1)
		if !ok {
			frame.ThrowArgTypeError(1, lua.StringKind)
		}

		npc.Npc.narrateToRoom(__world, message)
		return frame.Return()
	},


	// Returns the NPC's disposition
	//
	// @param handle MobHandle
	// @return string
	"npc_get_disposition": func(frame lua.Frame) lua.Outcome {
		mob := frameGetNpcArg(&frame, 0)
		return frame.ReturnString(mob.Npc.disposition.String())
	},

	// Sets the NPC's disposition
	//
	// @param handle MobHandle
	// @param disposition string
	"npc_set_disposition": func(frame lua.Frame) lua.Outcome {
		mob := frameGetNpcArg(&frame, 0)
		dispositionString, ok := frame.String(1)
		if !ok {
			frame.ThrowArgTypeError(1, lua.StringKind)
		}

		disposition, ok := util.EnumFromString[NpcDisposition](dispositionString, NPC_DISPOSITION_COUNT)
		if !ok {
			frame.ThrowArgError(1, fmt.Sprintf("Unrecognized NPC disposition '%s'.", dispositionString))
		}

		mob.Npc.disposition = disposition

		return frame.ReturnString(mob.Npc.disposition.String())
	},

	// Returns the mob who has pulled the most aggro (has the highest threat level) on this NPC
	// If the mob has no threats, this will return nil instead
	// @param handle MobHandle
	// @return MobHandle|nil
	"npc_get_highest_threat": func(frame lua.Frame) lua.Outcome {
		mob := frameGetNpcArg(&frame, 0)
		threatHandle, threatLevel := mob.Npc.getHighestThreat(__world)
		if threatLevel == 0 {
			return frame.ReturnNil()
		}

		threatLuaHandle, ok := __world.GetMobLuaHandle(threatHandle)
		if !ok {
			frame.ThrowError(fmt.Errorf("Failed to alloc threat lua handle."))
		}

		return frame.ReturnValue(threatLuaHandle)
	},

	// Returns true if the NPC has any threats
	// @param handle MobHandle
	// @return bool
	"npc_has_threats": func(frame lua.Frame) lua.Outcome {
		mob := frameGetNpcArg(&frame, 0)
		return frame.ReturnBool(len(mob.Npc.threats) != 0)
	},

	// Returns the mob who summoned this NPC, or nil if the NPC isn't a summon or its master no longer exists
	// @param handle MobHandle
	// @return MobHandle|nil
	"npc_get_master": func(frame lua.Frame) lua.Outcome {
		mob := frameGetNpcArg(&frame, 0)
		if !mob.Npc.isSummon {
			return frame.ReturnNil()
		}
		_, masterExists := __world.Mobs.GetIfExists(mob.Npc.master)
		if !masterExists {
			return frame.ReturnNil()
		}

		masterLuaHandle, ok := __world.GetMobLuaHandle(mob.Npc.master)
		if !ok {
			frame.ThrowError(fmt.Errorf("Failed to alloc master lua handle."))
		}

		return frame.ReturnValue(masterLuaHandle)
	},
}
