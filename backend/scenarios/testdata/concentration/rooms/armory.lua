local room = {}

room.name = "Armory"
room.description = "A safe room for gearing up and preparing spells."
room.zone = "safe"

room.loot = {
    { item = "Longbow", amount = 1, drop_chance_percent = 100 },
    { item = "Iron Sword", amount = 1, drop_chance_percent = 100 },
    { item = "The Ruler of Focus", amount = 1, drop_chance_percent = 100 },
    { item = "Spellbook of Firebolt", amount = 1, drop_chance_percent = 100 },
    { item = "Spellbook of Lightning", amount = 1, drop_chance_percent = 100 },
}

return room
