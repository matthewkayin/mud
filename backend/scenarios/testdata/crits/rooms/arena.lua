local room = {}

room.name = "Arena"
room.description = "A sandy pit for testing critical hits."

room.npcs = {
    { id = "training_dummy" }
}

room.loot = {
    { item = "Keen Sword", amount = 1, drop_chance_percent = 100 }
}

return room
