local room = {}

room.name = "Plaza"
room.description = "An open plaza for testing trades between players."

room.npcs = {
    { id = "training_dummy" },
}

room.loot = {
    { item = "Gold", amount = 100, drop_chance_percent = 100 },
    { item = "Iron Sword", amount = 1, drop_chance_percent = 100 },
    { item = "Anvil", amount = 1, drop_chance_percent = 100 },
    { item = "Anvil", amount = 1, drop_chance_percent = 100 },
    { item = "Health Potion", amount = 50, drop_chance_percent = 100 },
}

return room
