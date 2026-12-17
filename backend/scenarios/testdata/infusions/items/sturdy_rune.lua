local item = {}

item.name = "Sturdy Rune"
item.description = "A rune that toughens armor. Use it on armor."
item.kind = world.ItemKind.CONSUMABLE
item.price = 1
item.size = 1
item.target_type = world.TargetType.ITEM

function item.validate_target(self, item_id)
end

function item.on_use(self, item_id)
    world.item_grant_enchantment(self, item_id, "Sturdy")
end

return item
