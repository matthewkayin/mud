local npc = {}

npc.name = "Goblin"
npc.description = "A small, angry creature that attacks anyone it sees."

-- Enough health that the tests never kill it, and weak enough that it never kills the player
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.HOSTILE

npc.dialog = {
    hail = {
        handler = function(self, instance, player)
            local master = world.npc_get_master(self)
            if master == nil then
                world.npc_say_to_player(self, player, "I serve no one.")
            else
                world.npc_say_to_player(self, player, "I serve " .. world.mob_get_name(master) .. ".")
            end
        end,
    },
    default = {
        handler = function(self, instance, player)
        end,
    },
}

return npc
