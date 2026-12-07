local room = {}

room.name = "Market"
room.description = "A busy market for testing shopping."

room.npcs = {
    { id = "merchant" },
    { id = "guard" },
}

room.loot = {
    { item = "Gold", amount = 100, drop_chance_percent = 100 },
    { item = "Pebble", amount = 1, drop_chance_percent = 100 },
}

return room
