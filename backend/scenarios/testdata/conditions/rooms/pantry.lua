local room = {}

room.name = "Pantry"
room.description = "A cramped pantry for testing conditions."
room.zone = "safe"

room.loot = {
    { item = "Moldy Apple", amount = 2, drop_chance_percent = 100 },
    { item = "Antidote", amount = 1, drop_chance_percent = 100 },
    { item = "Concotion", amount = 1, drop_chance_percent = 100 },
    { item = "Spellbook of Purify", amount = 1, drop_chance_percent = 100 },
    { item = "The Ruler of Focus", amount = 1, drop_chance_percent = 100 },
}

return room
