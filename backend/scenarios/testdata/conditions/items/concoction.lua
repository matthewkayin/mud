local item = {}

item.name = "Concotion"
item.description = "A strange concotion, who knows what it will do!"
item.kind = world.ItemKind.CONSUMABLE
item.price = 15
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.mob_add_condition(self, "Blessing of Might", 10)
    world.mob_add_condition(self, "Debuff", 10)
    world.mob_add_condition(self, "Poison", 10)
end

return item
