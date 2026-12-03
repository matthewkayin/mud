local npc = {}

npc.name = "Guard"
npc.description = "A stern guard watching the door."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 15,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

npc.dialog = {
    hail = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "Move along, citizen.")
        end,
    },
    default = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "I have nothing to say about that.")
        end,
    },
    secret = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "The password is swordfish.")
        end,
    },
}

return npc
