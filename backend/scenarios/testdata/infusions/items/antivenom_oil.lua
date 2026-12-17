local item = {}

item.name = "Antivenom Oil"
item.description = "An oil that wards the wielder of a blade against poison. Use it on a sword."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.ITEM

function item.validate_target(self, item_id)
end

function item.on_use(self, item_id)
    world.item_grant_infusion(self, item_id, "Antivenom", 5)
end

return item
