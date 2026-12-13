local item = {}

item.name = "Whetstone"
item.description = "A stone for sharpening blades. Use it on an item."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.ITEM

-- Accepts any item, so the only thing that decides whether the whetstone works is whether its target is in reach
function item.validate_target(self, item_id)
end

function item.on_use(self, item_id)
    world.message_room(world.mob_get_room(self), "The whetstone scrapes along the blade.")
end

return item
