local room = {}

room.name = "Room 2"
room.description = "The east end of zone A, next to zone B."
room.zone = "A"

room.npcs = {
    { id = "wolf", movement = world.NpcMovement.WANDER }
}

return room
