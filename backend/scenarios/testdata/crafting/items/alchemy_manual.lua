local item = {}

item.name = "Alchemy Manual"
item.description = "Teaches the Healing Salve, Iron Sword and Anvil recipes."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.player_learn_recipe(self, "Healing Salve")
    world.player_learn_recipe(self, "Iron Sword")
    world.player_learn_recipe(self, "Anvil")
end

return item
