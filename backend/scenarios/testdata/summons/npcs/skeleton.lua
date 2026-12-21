local npc = {}

npc.name = "Skeleton"
npc.description = "A rattling skeleton."

npc.experience_worth = 10

npc.stats = {
    [world.Stat.MAX_HEALTH] = 30,
    [world.Stat.ACCURACY] = 100,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.FRIENDLY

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
