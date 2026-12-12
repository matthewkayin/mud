local npc = {}

npc.name = "Fast Dummy"
npc.description = "A straw dummy that attacks anyone it sees, quickly."

npc.experience_worth = 10

-- Acts before any player each round, and has enough health to survive a long fight
npc.stats = {
    [world.Stat.MAX_HEALTH] = 1000,
    [world.Stat.INITIATIVE] = 100,
    [world.Stat.ACCURACY] = 100,
    [world.Stat.DAMAGE] = 1,
}
npc.starting_disposition = world.NpcDisposition.HOSTILE

return npc
