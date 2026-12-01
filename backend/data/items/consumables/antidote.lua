local item = {}

item.name = "Antidote"
item.description = "A disgusting concotion that cures poisons"
item.kind = world.ItemKind.CONSUMABLE
item.price = 15
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.mob_remove_condition(self, "Poison")
end

return item
