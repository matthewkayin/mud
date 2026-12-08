local item = {}

item.name = "Plague Mask"
item.description = "A beaked mask stuffed with herbs. Its wearer can't be poisoned."
item.kind = world.ItemKind.ACCESSORY
item.price = 50
item.size = 1
item.max_durability = 100
item.reinforced_prefix = "Reinforced"

item.immunities = { "Poison" }

return item
