local room = {}

room.name = "Crypt"
room.description = "A damp crypt for testing condition immunities. It is not a safe zone."

room.npcs = {
    { id = "rat" },
    { id = "skeleton" },
}

room.loot = {
    { item = "Moldy Apple", amount = 2, drop_chance_percent = 100 },
    { item = "Concoction", amount = 1, drop_chance_percent = 100 },
    { item = "Plague Mask", amount = 1, drop_chance_percent = 100 },
    { item = "Scroll of Venom", amount = 2, drop_chance_percent = 100 },
    { item = "Ward Charm", amount = 1, drop_chance_percent = 100 },
}

return room
