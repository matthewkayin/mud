local room = {}

room.name = "Den"
room.description = "A cramped den west of the hallway."

-- The Bull spawns first, so it's first in the room. The escape tie-break test relies on this order
room.npcs = {
    { id = "bull" },
    { id = "goblin" }
}

return room
