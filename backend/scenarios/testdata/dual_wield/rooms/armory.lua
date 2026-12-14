local room = {}

room.name = "Armory"
room.description = "A room of gear for testing what goes in the off hand."

room.chests = {
    {
        name = "Equipment Rack",
        description = "A rack of weapons and shields.",
        loot = {
            { item = "Dagger", amount = 1, drop_chance_percent = 100 },
            { item = "Wooden Shield", amount = 1, drop_chance_percent = 100 },
        },
    },
}

return room
