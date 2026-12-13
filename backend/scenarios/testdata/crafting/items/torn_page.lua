local item = {}

item.name = "Torn Page"
item.description = "Teaches the Healing Salve recipe."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.player_learn_recipe(self, "Healing Salve")
end

return item
