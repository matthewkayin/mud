local item = {}

item.name = "Advanced Tome"
item.description = "Teaches the Greater Salve recipe."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.player_learn_recipe(self, "Greater Salve")
end

return item
