local item = {}

item.name = "Guard Stance Tome"
item.description = "Teaches Guard Stance."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.player_learn_stance(self, "Guard Stance")
end

return item
