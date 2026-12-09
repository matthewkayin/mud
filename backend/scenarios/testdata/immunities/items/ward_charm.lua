local item = {}

item.name = "Ward Charm"
item.description = "A charm that wards whoever uses it against poison for a short time."
item.kind = world.ItemKind.CONSUMABLE
item.price = 20
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.mob_add_condition(self, "Warded", 5)
end

return item
