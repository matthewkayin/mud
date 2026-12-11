local item = {}

item.name = "Health Potion"
item.description = "A small red potion."
item.kind = world.ItemKind.CONSUMABLE
item.price = 10
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
end

return item
