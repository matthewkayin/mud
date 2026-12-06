local npc = {}

npc.name = "Goblin"
npc.description = "A small, angry creature that attacks anyone it sees."

-- Enough health that the tests never kill it, and weak enough that it never kills the player
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.HOSTILE

return npc
