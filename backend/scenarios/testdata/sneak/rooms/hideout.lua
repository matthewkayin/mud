local room = {}

room.name = "Hideout"
room.description = "A shadowy safe room for testing stealth."
room.zone = "safe"

room.npcs = {
    { id = "training_dummy" }
}

room.loot = {
    { item = "Spellbook of Bless", amount = 1, drop_chance_percent = 100 },
    { item = "The Ruler of Focus", amount = 1, drop_chance_percent = 100 },
    { item = "Potion", amount = 1, drop_chance_percent = 100 },
}

return room
