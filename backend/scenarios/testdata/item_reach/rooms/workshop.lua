local room = {}

room.name = "Workshop"
room.description = "A workshop for testing which items a player can reach."

room.loot = {
    { item = "Whetstone", amount = 5, drop_chance_percent = 100 },
    { item = "Iron Sword", amount = 1, drop_chance_percent = 100 },
}

room.chests = {
    {
        name = "Tool Chest",
        description = "A chest of tools.",
        loot = {
            { item = "Iron Axe", amount = 1, drop_chance_percent = 100 },
        },
    },
}

return room
