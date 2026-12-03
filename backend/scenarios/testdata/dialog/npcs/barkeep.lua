local npc = {}

npc.name = "Barkeep"
npc.description = "A cheerful barkeep polishing a mug."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 15,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.NEUTRAL

npc.dialog = {
    hail = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "Welcome, traveler! Ask me about ale or rumors.")
        end,
    },
    default = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "I don't know anything about that.")
        end,
    },
    ale = {
        aliases = { "beer", "drink" },
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "Our ale is the finest in town.")
        end,
    },
    rumors = {
        handler = function(self, instance, player)
            world.npc_say_to_player(self, player, "They say the guard knows a secret.")
        end,
    },
}

return npc
