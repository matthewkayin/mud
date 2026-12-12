local room = {}

room.name = "Study"
room.description = "A safe room holding things a new character isn't ready for."
room.zone = "safe"

room.loot = {
    { item = "Iron Mace", amount = 1, drop_chance_percent = 100 },
    { item = "Healing Draught", amount = 1, drop_chance_percent = 100 },
    { item = "Scroll of Mend", amount = 1, drop_chance_percent = 100 },
    { item = "Spellbook of Mend", amount = 1, drop_chance_percent = 100 },
}

return room
