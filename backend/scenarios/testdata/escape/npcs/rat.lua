local npc = {}

npc.name = "Rat"
npc.description = "A hostile rat that doesn't hold on to anything."

-- Enough health that the tests never kill it, and weak enough that it never kills the player
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.HOSTILE

return npc
