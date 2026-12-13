local room = {}

room.name = "Armory"
room.description = "A room of weapons for testing the character sheet."

room.chests = {
    {
        name = "Weapon Rack",
        description = "A rack of weapons.",
        loot = {
            { item = "Iron Sword", amount = 1, drop_chance_percent = 100 },
            { item = "Dagger", amount = 1, drop_chance_percent = 100 },
            { item = "Greatsword", amount = 1, drop_chance_percent = 100 },
            { item = "Apprenticeship Papers", amount = 1, drop_chance_percent = 100 },
        },
    },
}

return room
