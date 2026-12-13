local room = {}

room.name = "Workshop"
room.description = "A safe room stocked with crafting materials."
room.zone = "safe"

room.loot = {
    { item = "Herb", amount = 5, drop_chance_percent = 100 },
    { item = "Water Flask", amount = 2, drop_chance_percent = 100 },
    { item = "Iron Ingot", amount = 4, drop_chance_percent = 100 },
    { item = "Alchemy Manual", amount = 1, drop_chance_percent = 100 },
    { item = "Torn Page", amount = 1, drop_chance_percent = 100 },
    { item = "Advanced Tome", amount = 1, drop_chance_percent = 100 },
}

return room
