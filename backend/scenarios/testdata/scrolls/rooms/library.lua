local room = {}

room.name = "Library"
room.description = "A dusty library for testing spell scrolls."

room.npcs = {
    { id = "training_dummy" }
}

room.loot = {
    { item = "Scroll of Firebolt", amount = 2, drop_chance_percent = 100 },
}

return room
