package world

import (
	"fmt"
	"slices"
	"github.com/mmcdole/lunar"
)

var SCRIPT_LIBRARY_ITEM = map[string]lua.NativeFunc {
	// Grants the specified temporary infusion to the item
	//
	// @param holder MobHandle
	// @param item ItemId
	// @param infusion string
	// @param duration int
	"item_grant_infusion": func(frame lua.Frame) lua.Outcome {
		mob := frameGetPlayerArg(&frame, 0)

		// Find item
		itemIdFloat, ok := frame.Number(1)
		if !ok {
			frame.ThrowArgTypeError(1, lua.NumberKind)
		}

		index, found := mob.Character.Inventory.FindItemById(ItemId(itemIdFloat))
		if !found {
			frame.ThrowArgError(1, fmt.Sprintf("item with ID %d not found in %s's inventory.", ItemId(itemIdFloat), mob.Name))
		}

		// Find infusion
		infusionString, ok := frame.String(2)
		if !ok {
			frame.ThrowArgTypeError(2, lua.StringKind)
		}
		infusion, ok := __world.Infusions[infusionString]
		if !ok {
			frame.ThrowArgError(2, fmt.Sprintf("unrecognized infusion '%s'.", infusionString))
		}

		// Check item-infusion compatibility
		item := &mob.Character.Inventory.Items[index]
		if !slices.Contains(infusion.CompatibleItemKinds, item.Kind) {
			frame.ThrowArgError(2, fmt.Sprintf("infusion %s cannot be used on item %s.", infusion.Name, item.Name))
		}

		// Get duration
		duration := frameGetIntegerArg(&frame, 3, "duration")
		if duration <= 0 {
			frame.ThrowArgError(3, "duration must be positive")
		}

		// Name the item as it was before this infusion
		itemName := item.NameWithCondition()
		item.Infusions[INFUSION_SLOT_TEMPORARY] = infusion
		item.InfusionTemporaryUsesRemaining = int32(duration)
		__world.MessagePlayer(mob.Character.PlayerKey, fmt.Sprintf("Your <g>%s</g> was infused with <r>%s</r>.", itemName, infusion.Name))

		return frame.Return()
	},

	// Grants the specified enchantment to the item
	//
	// @param holder MobHandle
	// @param item ItemId
	// @param infusion string
	"item_grant_enchantment": func(frame lua.Frame) lua.Outcome {
		mob := frameGetPlayerArg(&frame, 0)

		// Find item
		itemIdFloat, ok := frame.Number(1)
		if !ok {
			frame.ThrowArgTypeError(1, lua.NumberKind)
		}

		index, found := mob.Character.Inventory.FindItemById(ItemId(itemIdFloat))
		if !found {
			frame.ThrowArgError(1, fmt.Sprintf("item with ID %d not found in %s's inventory.", ItemId(itemIdFloat), mob.Name))
		}

		// Find infusion
		infusionString, ok := frame.String(2)
		if !ok {
			frame.ThrowArgTypeError(2, lua.StringKind)
		}
		infusion, ok := __world.Infusions[infusionString]
		if !ok {
			frame.ThrowArgError(2, fmt.Sprintf("unrecognized infusion '%s'.", infusionString))
		}

		// Check item-infusion compatibility
		item := &mob.Character.Inventory.Items[index]
		if !slices.Contains(infusion.CompatibleItemKinds, item.Kind) {
			frame.ThrowArgError(2, fmt.Sprintf("infusion %s cannot be used on item %s.", infusion.Name, item.Name))
		}

		// Name the item as it was before this enchantment
		itemName := item.NameWithCondition()
		item.Infusions[INFUSION_SLOT_ENCHANTMENT] = infusion
		__world.MessagePlayer(mob.Character.PlayerKey, fmt.Sprintf("Your <g>%s</g> was enchanted with <r>%s</r>.", itemName, infusion.Name))

		return frame.Return()
	},
}
