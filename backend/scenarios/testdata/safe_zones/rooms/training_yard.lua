local room = {}

room.name = "Training Yard"
room.description = "A dusty yard for testing. It is not a safe zone."

room.npcs = {
    { id = "training_dummy" }
}

room.loot = {
    { item = "Spellbook of Bless", amount = 1, drop_chance_percent = 100 },
    { item = "The Ruler of Focus", amount = 1, drop_chance_percent = 100 },
    { item = "Moldy Apple", amount = 1, drop_chance_percent = 100 },
}

return room
