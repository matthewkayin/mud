local item = {}

item.name = "Leather Armor"
item.description = "A jerkin of boiled leather."
item.kind = world.ItemKind.LIGHT_ARMOR
item.price = 10
item.size = 2
item.max_durability = 100
item.reinforced_prefix = "Reinforced"
item.stats = {
    [world.Stat.DEFLECTION_AMOUNT] = 10,
    [world.Stat.RESISTANCE] = 2,
}

return item
