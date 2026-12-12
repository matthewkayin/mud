local item = {}

item.name = "Healing Draught"
item.description = "Too strong for beginners."
item.kind = world.ItemKind.CONSUMABLE
item.price = 10
item.size = 1
item.required_level = 2
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.message_player(self, "You drink the draught.")
end

return item
