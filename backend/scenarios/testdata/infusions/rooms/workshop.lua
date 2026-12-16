local room = {}

room.name = "Workshop"
room.description = "A room for testing infusions and enchantments."

room.npcs = {
    { id = "dummy" },
}

room.chests = {
    {
        name = "Workbench",
        description = "A bench of gear and reagents.",
        loot = {
            { item = "Iron Sword", amount = 1, drop_chance_percent = 100 },
            { item = "Leather Armor", amount = 1, drop_chance_percent = 100 },
            { item = "Antivenom Oil", amount = 1, drop_chance_percent = 100 },
            { item = "Sturdy Rune", amount = 1, drop_chance_percent = 100 },
            { item = "Venom Oil", amount = 2, drop_chance_percent = 100 },
            { item = "Moldy Apple", amount = 2, drop_chance_percent = 100 },
        },
    },
}

return room
