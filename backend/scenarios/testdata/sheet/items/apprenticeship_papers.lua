local item = {}

item.name = "Apprenticeship Papers"
item.description = "Papers that make the reader a blacksmith."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.NONE

function item.on_use(self)
    world.player_set_job(self, "blacksmith")
end

return item
